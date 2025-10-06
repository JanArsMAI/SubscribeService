package rest

import (
	"github.com/JanArsMAI/SubscribeService/internal/domain/interfaces"
	"go.uber.org/zap"
)

type SubscribeHandlers struct {
	service interfaces.SubscribeService
	logger  *zap.Logger
}

func NewSubscribeHandlers(svc interfaces.SubscribeService, logger *zap.Logger) *SubscribeHandlers {
	return &SubscribeHandlers{
		service: svc,
		logger:  logger,
	}
}
