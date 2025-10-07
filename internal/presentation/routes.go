package rest

import (
	"github.com/JanArsMAI/SubscribeService/internal/domain/interfaces"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func InitRoutes(r *gin.Engine, service interfaces.SubscribeService, logger *zap.Logger) {

	h := NewSubscribeHandlers(service, logger)
	api := r.Group("subscribe")
	{
		api.POST("/add", h.AddSubscribe)
		api.DELETE("/delete", h.DeleteSubscribe)
	}
	r.Use(CORSMiddleware())
}
