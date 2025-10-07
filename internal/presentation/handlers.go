package rest

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/JanArsMAI/SubscribeService/internal/domain/interfaces"
	"github.com/JanArsMAI/SubscribeService/internal/presentation/dto"
	"github.com/gin-gonic/gin"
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

func (h *SubscribeHandlers) AddSubscribe(ctx *gin.Context) {
	var req dto.AddSubscriptionRequest
	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		h.logger.Warn("unable type of request, can`t bind JSON", zap.Error(err))
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("error while parsing JSON: %s", err.Error())})
		return
	}
	reqCtx, cancel := context.WithTimeout(ctx.Request.Context(), 10*time.Second)
	defer cancel()
	id, err := h.service.AddSubscribe(reqCtx, req)
	if err != nil {
		if errors.Is(err, interfaces.ErrEmptyFields) || errors.Is(err, interfaces.ErrCanNotParseTime) ||
			errors.Is(err, interfaces.ErrInvalidDate) || errors.Is(err, interfaces.ErrInvalidUId) {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			h.logger.Warn("invalid request to add subscription", zap.Error(err))
			return
		} else {
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			h.logger.Error("error while adding subscription", zap.Error(err))
			return
		}
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"id": id,
	})
	h.logger.Info("successfully added subscription", zap.Int("id", int(id)))
}

func (h *SubscribeHandlers) DeleteSubscribe(ctx *gin.Context) {
	var req dto.DeleteSubscriptionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("unable type of request, can`t bind JSON", zap.Error(err))
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("error while parsing JSON: %s", err.Error())})
		return
	}
	reqCtx, cancel := context.WithTimeout(ctx.Request.Context(), time.Duration(time.Second*10))
	defer cancel()
	err := h.service.DeleteSubscribe(reqCtx, req)
	if err != nil {
		if errors.Is(err, interfaces.ErrSubscriptionNotFound) {
			ctx.AbortWithStatus(http.StatusNotFound)
			h.logger.Warn("error while deleting subscription. Not found", zap.Int("id", int(req.Id)))
			return
		} else {
			ctx.AbortWithStatus(http.StatusInternalServerError)
			h.logger.Error("error while deleting subscription.", zap.Error(err))
			return
		}
	}
	ctx.JSON(http.StatusOK, gin.H{
		"deleted subscription": req.Id,
	})
}

func (h *SubscribeHandlers) UpdateSubscribe(ctx *gin.Context) {
	var req dto.UpdateSubscriptionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("unable type of request, can`t bind JSON", zap.Error(err))
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("error while parsing JSON: %s", err.Error())})
		return
	}
	reqCtx, cancel := context.WithTimeout(ctx.Request.Context(), time.Duration(time.Second*10))
	defer cancel()
	err := h.service.UpdateById(reqCtx, req)
	if err != nil {
		if errors.Is(err, interfaces.ErrEmptyFields) || errors.Is(err, interfaces.ErrCanNotParseTime) ||
			errors.Is(err, interfaces.ErrInvalidDate) || errors.Is(err, interfaces.ErrInvalidUId) {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			h.logger.Warn("invalid request to add subscription", zap.Error(err))
			return
		} else if errors.Is(err, interfaces.ErrSubscriptionNotFound) {
			ctx.AbortWithStatus(http.StatusNotFound)
			h.logger.Warn("error while updating subscription. Not found", zap.Int("id", int(req.Id)))
			return
		} else {
			ctx.AbortWithStatus(http.StatusInternalServerError)
			h.logger.Error("error while updating subscription.", zap.Error(err))
			return
		}
	}
	ctx.JSON(http.StatusOK, gin.H{
		"updated subscription": req.Id,
	})
}
