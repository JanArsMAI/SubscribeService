package entity

import (
	"time"

	"github.com/google/uuid"
)

type SubscriptionFilter struct {
	StartDate   *time.Time
	EndDate     *time.Time
	UserID      *uuid.UUID
	ServiceName *string
}
