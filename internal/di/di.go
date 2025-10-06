package di

import (
	"log"

	"github.com/JanArsMAI/SubscribeService/internal/application"
	"github.com/JanArsMAI/SubscribeService/internal/config"
	"github.com/JanArsMAI/SubscribeService/internal/infrastructure/db/postgres"
	postgresrepo "github.com/JanArsMAI/SubscribeService/internal/infrastructure/repos/postgresRepo"
	rest "github.com/JanArsMAI/SubscribeService/internal/presentation"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func ConfigureApp(r *gin.Engine, logger *zap.Logger, path string) {
	logger.Info("configuring app...")
	cfg, err := config.InitConfig(path)
	if err != nil {
		log.Fatal("error while opening configs", zap.Error(err))
	}
	postgresConn, err := postgres.NewPostgresConnection(&cfg.DBConfig)
	if err != nil {
		log.Fatal("error while creating connection to db", zap.Error(err))
	}
	repo := postgresrepo.NewPostgresRepo(postgresConn)
	service := application.NewSubscribeService(repo)
	rest.InitRoutes(r, service, logger)
	logger.Info("app is configured!")
}
