package rest

import (
	"github.com/JanArsMAI/SubscribeService/internal/domain/interfaces"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

func InitRoutes(r *gin.Engine, service interfaces.SubscribeService, logger *zap.Logger) {
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	h := NewSubscribeHandlers(service, logger)
	api := r.Group("subscriptions")
	{
		api.POST("/add", h.AddSubscribe)
		api.DELETE("/delete", h.DeleteSubscribe)
		api.PUT("/update", h.UpdateSubscribe)
		api.GET("/get_all_by_user/:id", h.GetUsersSubscribptions)
		api.GET("/get_all", h.GetAll)
		api.GET("/:id", h.GetById)
		api.GET("/count_sum", h.GetCostFiltered)
	}
	r.Use(CORSMiddleware())
}
