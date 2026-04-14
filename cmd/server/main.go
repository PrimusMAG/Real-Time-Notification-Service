package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"

	"notification-service/core/config"
	"notification-service/core/database"
	"notification-service/core/metrics"
	appmw "notification-service/core/middleware"
	"notification-service/domains/auth"
	notifcontroller "notification-service/domains/notification/controllers"
	notifrepos "notification-service/domains/notification/repositories"
	notifroutes "notification-service/domains/notification/routes"
	notifservice "notification-service/domains/notification/services"
	webhookcontroller "notification-service/domains/webhook/controllers"
	webhookrepos "notification-service/domains/webhook/repositories"
	webhookservice "notification-service/domains/webhook/services"
	"notification-service/shared/response"
	ws "notification-service/websocket"
	"notification-service/worker"
)

func main() {
	cfg := config.Load()
	log, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	metrics.Register()

	conns, err := database.New(cfg.PostgresURL, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Fatal("database_init_failed", zap.Error(err))
	}
	defer conns.DB.Close()
	defer conns.Redis.Close()

	authSvc := auth.NewService(cfg.JWTSecret)
	notifRepo := notifrepos.New(conns.DB, conns.Redis)
	notifSvc := notifservice.New(notifRepo)
	webhookRepo := webhookrepos.New(conns.DB, conns.Redis)
	webhookSvc := webhookservice.New(webhookRepo, cfg.WebhookTimeoutSec, os.Getenv("WEBHOOK_INBOUND_SECRET"))

	manager := ws.NewManager(cfg.MaxWSPerUser, log)
	manager.SetCallbacks(
		func(notificationID, messageID, userID, channel string) error {
			return notifSvc.SaveSent(context.Background(), notificationID, messageID, userID, channel)
		},
		func(messageID, userID string) error {
			return notifSvc.MarkDelivered(context.Background(), messageID, userID)
		},
	)
	hub := ws.NewHub(manager)

	wsHandler := ws.NewHandler(authSvc, manager, cfg.MaxWSPayloadBytes, log)
	notifController := notifcontroller.New(notifSvc)
	webhookController := webhookcontroller.New(webhookSvc, notifSvc, cfg.MaxWSPayloadBytes)

	consumer := worker.NewConsumer(conns.Redis, hub, notifSvc, log)
	dlqWorker := worker.NewDLQWorker(conns.Redis, hub, notifSvc, log)

	workerCtx, workerCancel := context.WithCancel(context.Background())
	go consumer.Start(workerCtx)
	go dlqWorker.Start(workerCtx)

	startedAt := time.Now()
	router := chi.NewRouter()
	router.Use(appmw.Trace)
	router.Use(appmw.SecurityHeaders)
	router.Use(appmw.CORSWhitelist(cfg.CORSAllowedOrigin))
	router.Use(appmw.IPRateLimit(cfg.IPRateLimitPerMin))

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		dbStatus := "ok"
		redisStatus := "ok"
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := conns.DB.PingContext(ctx); err != nil {
			dbStatus = "down"
		}
		if err := conns.Redis.Ping(ctx).Err(); err != nil {
			redisStatus = "down"
		}
		response.JSON(w, http.StatusOK, response.Envelope{
			Success: true,
			Data: map[string]interface{}{
				"status": "ok",
				"db":     dbStatus,
				"redis":  redisStatus,
				"uptime": int(time.Since(startedAt).Seconds()),
			},
			TraceID: appmw.TraceID(r.Context()),
		})
	})
	router.Handle("/metrics", promhttp.Handler())
	router.Get("/ws", wsHandler.ServeWS)

	router.Route("/api/v1", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(appmw.JWTAuth(authSvc))
			r.Route("/notifications", func(r chi.Router) {
				notifroutes.Register(r, notifController)
			})
		})
		r.Route("/webhooks", func(r chi.Router) {
			r.With(appmw.JWTAuth(authSvc)).Post("/register", webhookController.Register)
			r.With(appmw.JWTAuth(authSvc)).Delete("/{id}", webhookController.Unregister)
			r.Post("/inbound", webhookController.Inbound)
		})
	})

	srv := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	go func() {
		log.Info("server_started", zap.String("addr", cfg.HTTPAddr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("server_failed", zap.Error(err))
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	log.Info("shutdown_start")

	manager.ShutdownBroadcast()
	workerCancel()

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("shutdown_http_failed", zap.Error(err))
	}
	log.Info("shutdown_done")
}
