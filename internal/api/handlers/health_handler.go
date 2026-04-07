package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type pinger interface {
	Ping(ctx context.Context) error
}

type HealthHandler struct {
	db    pinger
	cache pinger
}

func NewHealthHandler(db pinger, cache pinger) *HealthHandler {
	return &HealthHandler{db: db, cache: cache}
}

func (h *HealthHandler) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	dbErr := h.db.Ping(ctx)
	redisErr := h.cache.Ping(ctx)

	status := "ok"
	if dbErr != nil || redisErr != nil {
		status = "degraded"
	}

	c.JSON(http.StatusOK, gin.H{
		"status": status,
		"db":     errToStatus(dbErr),
		"redis":  errToStatus(redisErr),
	})
}

func errToStatus(err error) string {
	if err != nil {
		return "down"
	}
	return "up"
}
