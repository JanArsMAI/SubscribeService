package rest

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/JanArsMAI/SubscribeService/internal/domain/interfaces"
	"github.com/JanArsMAI/SubscribeService/internal/presentation/dto"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// @title Subscribe Service API
// @version 1.0
// @description API для управления подписками
// @host localhost:8080
// @BasePath /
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

// AddSubscribe godoc
// @Summary Добавление новой подписки
// @Description Добавляет новую подписку в систему
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param input body dto.AddSubscriptionRequest true "Данные подписки"
// @Success 201 {object} map[string]int "ID созданной подписки"
// @Failure 400 {object} error "Некорректный запрос"
// @Failure 500 {object} error "Ошибка сервера"
// @Router /subscriptions/add [post]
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

// DeleteSubscribe godoc
// @Summary Удаление подписки
// @Description удаляет подписку из системы
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param input body dto.DeleteSubscriptionRequest true "Id подписки"
// @Success 200 {object} map[string]int "ID удалённой подписки"
// @Failure 400 {object} error "Некорректный запрос"
// @Failure 404 {object} error "Не найдена подписка с таким id"
// @Failure 500 {object} error "Ошибка сервера"
// @Router /subscriptions/delete [delete]
func (h *SubscribeHandlers) DeleteSubscribe(ctx *gin.Context) {
	reqCtx, cancel := context.WithTimeout(ctx.Request.Context(), time.Duration(time.Second*10))
	defer cancel()
	var req dto.DeleteSubscriptionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("unable type of request, can`t bind JSON", zap.Error(err))
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("error while parsing JSON: %s", err.Error())})
		return
	}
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
	h.logger.Info("Deleted subscription", zap.Int("id", int(req.Id)))
}

// UpdateSubscribe godoc
// @Summary Обновление данных подписки
// @Description редактирует подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param input body dto.UpdateSubscriptionRequest true "Id подписки"
// @Success 200 {object} map[string]int "ID отредактированной подписки"
// @Failure 400 {object} error "Некорректный запрос"
// @Failure 404 {object} error "Не найдена подписка с таким id"
// @Failure 500 {object} error "Ошибка сервера"
// @Router /subscriptions/update [put]
func (h *SubscribeHandlers) UpdateSubscribe(ctx *gin.Context) {
	reqCtx, cancel := context.WithTimeout(ctx.Request.Context(), time.Duration(time.Second*10))
	defer cancel()
	var req dto.UpdateSubscriptionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("unable type of request, can`t bind JSON", zap.Error(err))
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("error while parsing JSON: %s", err.Error())})
		return
	}
	err := h.service.UpdateById(reqCtx, req)
	if err != nil {
		if errors.Is(err, interfaces.ErrEmptyFields) || errors.Is(err, interfaces.ErrCanNotParseTime) ||
			errors.Is(err, interfaces.ErrInvalidDate) || errors.Is(err, interfaces.ErrInvalidUId) {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			h.logger.Warn("invalid request to add subscription", zap.Error(err))
			return
		} else if errors.Is(err, interfaces.ErrNoSubscriptionWithId) {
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

// GetUsersSubscribptions godoc
// @Summary Получение списка подписок пользователя
// @Description Возвращает все подписки конкретного пользователя по его UUID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "uuid пользователя"
// @Success 200 {object} dto.SubscribesResponse "подписки пользователя"
// @Failure 400 {object} error "ошибка запроса, некоректный uuid"
// @Failure 500 {object} error "Ошибка сервера"
// @Router /subscriptions/get_all_by_user/{id} [get]
func (h *SubscribeHandlers) GetUsersSubscribptions(ctx *gin.Context) {
	reqCtx, cancel := context.WithTimeout(ctx.Request.Context(), time.Duration(time.Second*10))
	defer cancel()
	id := ctx.Param("id")
	if id == "" {
		h.logger.Warn("unable type of id, can`t bind empty")
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "error empty id"})
		return
	}
	results, err := h.service.GetAllSubscribesById(reqCtx, id)
	if err != nil {
		if errors.Is(err, interfaces.ErrInvalidUId) {
			h.logger.Warn("invalid type of id, can`t bind")
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "error invalid id"})
			return
		} else {
			ctx.AbortWithStatus(http.StatusInternalServerError)
			h.logger.Error("error while getting subscriptions.", zap.Error(err))
			return
		}
	}
	ans := make([]dto.OneSubscribeResponse, 0, len(results))
	for _, res := range results {
		ans = append(ans, dto.FromEntity(res))
	}
	resp := dto.SubscribesResponse{
		Subscribes: ans,
	}
	ctx.JSON(http.StatusOK, resp)
	h.logger.Info("successfully fetched subscriptions", zap.Int("count", len(results)), zap.String("user_id", id))
}

// GetAll godoc
// @Summary Получить все подписки всех пользователей
// @Description Возвращает список всех существующих подписок
// @Tags subscriptions
// @Accept json
// @Produce json
// @Success 200 {object} dto.SubscribesResponse "Список подписок"
// @Failure 500 {object} error "Ошибка при получении подписок"
// @Router /subscriptions/get_all [get]
func (h *SubscribeHandlers) GetAll(ctx *gin.Context) {
	reqCtx, cancel := context.WithTimeout(ctx.Request.Context(), time.Duration(time.Second*10))
	defer cancel()
	results, err := h.service.GetAll(reqCtx)
	if err != nil {
		ctx.AbortWithStatus(http.StatusInternalServerError)
		h.logger.Error("error while getting subscriptions.", zap.Error(err))
		return
	}
	ans := make([]dto.OneSubscribeResponse, 0, len(results))
	for _, res := range results {
		ans = append(ans, dto.FromEntity(res))
	}
	resp := dto.SubscribesResponse{
		Subscribes: ans,
	}
	ctx.JSON(http.StatusOK, resp)
	h.logger.Info("successfully fetched all subscriptions", zap.Int("count", len(results)))
}

// GetById godoc
// @Summary Получение инфо о конкретной подписке
// @Description Возвращает данные конкретной подписки по её ID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "id подписки"
// @Success 200 {object} dto.OneSubscribeResponse "подписки пользователя"
// @Failure 400 {object} error "ошибка запроса, некоректный id"
// @Failure 404 {object} error "подписка не найдена"
// @Failure 500 {object} error "Ошибка сервера"
// @Router /subscriptions/{id} [get]
func (h *SubscribeHandlers) GetById(ctx *gin.Context) {
	reqCtx, cancel := context.WithTimeout(ctx.Request.Context(), time.Duration(time.Second*10))
	defer cancel()
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.logger.Warn("invalid id in context, error while converting to int", zap.Error(err))
	}
	ans, err := h.service.GetById(reqCtx, int64(id))
	if err != nil {
		if errors.Is(err, interfaces.ErrNoSubscriptionWithId) {
			h.logger.Warn("have not found subscription", zap.Int("id", id))
			ctx.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": err})
			return
		} else {
			h.logger.Error("error to fetch subscription", zap.Int("id", id), zap.Error(err))
			ctx.AbortWithStatus(http.StatusInternalServerError)
			return
		}
	}
	resp := dto.FromEntity(ans)
	ctx.JSON(http.StatusOK, resp)
	h.logger.Info("successfully fetched subscription ", zap.Int("id", id))
}

// GetCostFiltered godoc
// @Summary Посчитать суммарную стоимость подписок по фильтрам
// @Description Возвращает общую сумму подписок, отфильтрованных по пользователям, сервисам и диапазону дат
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param user_id query []string false "ID пользователей для фильтрации (можно указать несколько)"
// @Param service_name query []string false "Названия сервисов для фильтрации (можно указать несколько)"
// @Param start_date query string false "Начальная дата диапазона (формат: mm-yyyy)"
// @Param end_date query string false "Конечная дата диапазона (формат: mm-yyyy)"
// @Success 200 {object} map[string]float64 "Суммарная стоимость"
// @Failure 400 {object} error "Некорректные параметры фильтрации"
// @Failure 500 {object} error "Ошибка при подсчёте стоимости"
// @Router /subscriptions/count_sum [get]
func (h *SubscribeHandlers) GetCostFiltered(ctx *gin.Context) {
	var req dto.CostFilterRequest
	reqctx, cancel := context.WithTimeout(ctx.Request.Context(), time.Duration(time.Second*10))
	defer cancel()
	if err := ctx.ShouldBindQuery(&req); err != nil {
		h.logger.Warn("error while parsing params to count cost", zap.Error(err))
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := h.service.GetCostWithFilters(reqctx, &req)
	if err != nil {
		if errors.Is(err, interfaces.ErrCanNotParseTime) || errors.Is(err, interfaces.ErrInvalidDate) {
			h.logger.Warn("error while parsing params to count cost", zap.Error(err))
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		h.logger.Error("error while to count cost", zap.Error(err))
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"cost": result})
	h.logger.Info("successfully conted cost")
}
