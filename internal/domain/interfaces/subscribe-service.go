package interfaces

import (
	"context"
	"errors"

	"github.com/JanArsMAI/SubscribeService/internal/presentation/dto"
)

var (
	ErrEmptyFields          = errors.New("error. Empty fields are in request")
	ErrCanNotParseTime      = errors.New("error. invalid format of time, try to do like here: 21-07-2025")
	ErrInvalidUId           = errors.New("error. can not parse user id, invalid format")
	ErrInvalidDate          = errors.New("error. end date is earlier than start date")
	ErrSubscriptionNotFound = errors.New("error. no subscription with this id")
)

type SubscribeService interface {
	AddSubscribe(ctx context.Context, obj dto.AddSubscriptionRequest) (int64, error)
	DeleteSubscribe(ctx context.Context, obj dto.DeleteSubscriptionRequest) error
	UpdateById(ctx context.Context, obj dto.UpdateSubscriptionRequest) error
}
