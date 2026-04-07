package api

import (
	"time"

	"did-service/internal/api/handlers"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter(log zerolog.Logger, didHandler *handlers.DIDHandler, healthHandler *handlers.HealthHandler) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(RequestID(), RequestLogger(log), ErrorHandler(), RateLimiter(100, time.Minute))

	r.GET("/health", healthHandler.Health)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler, ginSwagger.URL("/docs/swagger.yaml")))
	r.StaticFile("/docs/swagger.yaml", "docs/swagger.yaml")

	v1 := r.Group("/api/v1")
	{
		v1.POST("/did", didHandler.CreateDID)
		v1.GET("/did/:did_id", didHandler.ResolveDID)
		v1.POST("/did/verify", didHandler.VerifyDID)
		v1.DELETE("/did/:did_id/revoke", didHandler.RevokeDID)
		v1.GET("/did/:did_id/status", didHandler.Status)
	}
	return r
}
