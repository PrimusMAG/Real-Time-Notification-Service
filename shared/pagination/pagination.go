package pagination

import "strconv"

func Parse(pageStr, limitStr string) (page, limit, offset int) {
	page = atoiDefault(pageStr, 1)
	limit = atoiDefault(limitStr, 20)
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset = (page - 1) * limit
	return
}

func atoiDefault(s string, fallback int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return n
}
