package application

import (
	"context"
	"errors"
	"time"

	"github.com/JanArsMAI/SubscribeService/internal/domain/entity"
	"github.com/JanArsMAI/SubscribeService/internal/domain/interfaces"
	"github.com/JanArsMAI/SubscribeService/internal/presentation/dto"
	"github.com/google/uuid"
)

type SubscribeService struct {
	repo interfaces.PostgresRepo
}

func NewSubscribeService(repo interfaces.PostgresRepo) interfaces.SubscribeService {
	return &SubscribeService{
		repo: repo,
	}
}

func (s *SubscribeService) AddSubscribe(ctx context.Context, obj dto.AddSubscriptionRequest) (int64, error) {
	if obj.Cost <= 0 || obj.Name == "" || obj.StartDate == "" || obj.UserId == "" {
		return -1, interfaces.ErrEmptyFields
	}
	layout := "01-2006"
	startTime, err := time.Parse(layout, obj.StartDate)
	if err != nil {
		return -1, interfaces.ErrCanNotParseTime
	}
	var endTime *time.Time
	if obj.EndDate != "" {
		en, err := time.Parse(layout, obj.EndDate)
		if err != nil {
			return -1, interfaces.ErrCanNotParseTime
		}
		if endTime.Before(startTime) {
			return -1, interfaces.ErrInvalidDate
		}
		endTime = &en
	}
	userId, err := uuid.Parse(obj.UserId)
	if err != nil {
		return -1, interfaces.ErrInvalidUId
	}

	subscription := entity.Subscription{
		Name:      obj.Name,
		Cost:      obj.Cost,
		UserId:    userId,
		StartDate: startTime,
		EndDate:   endTime,
	}
	return s.repo.AddSubscribe(ctx, &subscription)
}

func (s *SubscribeService) DeleteSubscribe(ctx context.Context, obj dto.DeleteSubscriptionRequest) error {
	if obj.Id <= 0 {
		return interfaces.ErrEmptyFields
	}
	err := s.repo.DeleteById(ctx, int64(obj.Id))
	if err != nil {
		if errors.Is(err, interfaces.ErrNoSubscriptionWithId) {
			return interfaces.ErrSubscriptionNotFound
		} else {
			return err
		}
	}
	return nil
}

func (s *SubscribeService) UpdateById(ctx context.Context, obj dto.UpdateSubscriptionRequest) error {
	cur, err := s.repo.GetById(ctx, obj.Id)
	if err != nil {
		return err
	}
	if obj.Name != nil {
		cur.Name = *obj.Name
	}
	if obj.Cost != nil {
		cur.Cost = *obj.Cost
	}
	if obj.StartDate != nil {
		if *obj.StartDate != "" {
			start, err := time.Parse("01-2006", *obj.StartDate)
			if err != nil {
				return interfaces.ErrCanNotParseTime
			}
			cur.StartDate = start
		}
	}
	if obj.EndDate != nil {
		if *obj.EndDate != "" {
			end, err := time.Parse("01-2006", *obj.EndDate)
			if err != nil {
				return interfaces.ErrCanNotParseTime
			}
			if end.Before(cur.StartDate) {
				return interfaces.ErrInvalidDate
			}
			cur.EndDate = &end
		} else {
			cur.EndDate = nil
		}
	}

	return s.repo.UpdateById(ctx, cur)
}

func (s *SubscribeService) GetAllSubscribesById(ctx context.Context, id string) ([]*entity.Subscription, error) {
	uuId, err := uuid.Parse(id)
	if err != nil {
		return nil, interfaces.ErrInvalidUId
	}
	return s.repo.GetAllSubscribesById(ctx, uuId)
}

func (s *SubscribeService) GetAll(ctx context.Context) ([]*entity.Subscription, error) {
	return s.repo.GetAll(ctx)
}

func (s *SubscribeService) GetById(ctx context.Context, id int64) (*entity.Subscription, error) {
	return s.repo.GetById(ctx, id)
}

func (s *SubscribeService) GetCostWithFilters(ctx context.Context, obj *dto.CostFilterRequest) (int64, error) {
	ids := make([]uuid.UUID, 0, len(obj.UserIDs))
	for _, id := range obj.UserIDs {
		uid, err := uuid.Parse(id)
		if err != nil {
			return -1, interfaces.ErrInvalidUId
		}
		ids = append(ids, uid)
	}
	var stTime *time.Time
	var endTime *time.Time
	layout := "01-2006"
	if obj.StartDate != "" {
		t, err := time.Parse(layout, obj.StartDate)
		if err != nil {
			return -1, interfaces.ErrCanNotParseTime
		}
		stTime = &t
	}
	if obj.EndDate != "" {
		t, err := time.Parse(layout, obj.EndDate)
		if err != nil {
			return -1, interfaces.ErrCanNotParseTime
		}
		endTime = &t
	}

	if stTime != nil && endTime != nil && endTime.Before(*stTime) {
		return -1, interfaces.ErrInvalidDate
	}
	filters := entity.SubscriptionFilter{
		UserIDs:      ids,
		ServiceNames: obj.ServiceNames,
		StartDate:    stTime,
		EndDate:      endTime,
	}
	return s.repo.GetCostWithFilters(ctx, &filters)
}
