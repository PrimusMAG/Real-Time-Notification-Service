import http from "k6/http";
import ws from "k6/ws";
import { check, sleep } from "k6";
import { Trend, Counter } from "k6/metrics";

const deliveryLatency = new Trend("delivery_latency_ms");
const reconnects = new Counter("reconnect_attempts");

export const options = {
  scenarios: {
    steady_ws: {
      executor: "ramping-vus",
      startVUs: 100,
      stages: [
        { duration: "1m", target: 1000 },
        { duration: "3m", target: 1000 },
        { duration: "1m", target: 0 }
      ]
    },
    reconnect_storm: {
      executor: "constant-vus",
      vus: 300,
      duration: "2m",
      startTime: "30s"
    }
  },
  thresholds: {
    http_req_failed: ["rate<0.01"],
    delivery_latency_ms: ["p(95)<150"],
    ws_connecting: ["p(95)<500"]
  }
};

const baseURL = __ENV.BASE_URL || "http://localhost:8080";
const wsURL = (__ENV.WS_URL || "ws://localhost:8080/ws") + "?token=" + (__ENV.JWT_TOKEN || "");

export default function () {
  const res = ws.connect(wsURL, {}, function (socket) {
    const start = Date.now();
    socket.on("open", () => {
      socket.send(JSON.stringify({ type: "subscribe", channel: "orders" }));
    });
    socket.on("message", (data) => {
      const msg = JSON.parse(data);
      if (msg.type === "notification") {
        deliveryLatency.add(Date.now() - start);
        socket.send(JSON.stringify({ type: "ack", message_id: msg.message_id }));
      }
    });
    socket.on("close", () => {
      reconnects.add(1);
    });
    socket.setTimeout(() => {
      socket.close();
    }, 3000);
  });
  check(res, { "ws connected": (r) => r && r.status === 101 });

  const publishPayload = JSON.stringify({
    user_id: "loaduser1",
    channel: "orders",
    title: "Order update",
    body: "Order is on the way"
  });
  const publishRes = http.post(`${baseURL}/api/v1/notifications/publish`, publishPayload, {
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${__ENV.JWT_TOKEN || ""}`
    }
  });
  check(publishRes, { "publish accepted": (r) => r.status === 202 });
  sleep(1);
}
