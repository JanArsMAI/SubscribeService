package interfaces

import (
	"context"
	"errors"

	"github.com/JanArsMAI/SubscribeService/internal/domain/entity"
	"github.com/google/uuid"
)

var (
	ErrNoSubscriptionWithId = errors.New("error. No subscription with this id")
)

type PostgresRepo interface {
	AddSubscribe(ctx context.Context, obj *entity.Subscription) (int64, error)
	DeleteById(ctx context.Context, id int64) error
	GetCostWithFilters(ctx context.Context, filters *entity.SubscriptionFilter) (int64, error)
	GetAll(ctx context.Context) ([]*entity.Subscription, error)
	GetById(ctx context.Context, id int64) (*entity.Subscription, error)
	GetAllSubscribesById(ctx context.Context, id uuid.UUID) ([]*entity.Subscription, error)
	UpdateById(ctx context.Context, sb *entity.Subscription) error
}
