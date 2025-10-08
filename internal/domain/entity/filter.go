package entity

import (
	"time"

	"github.com/google/uuid"
)

type SubscriptionFilter struct {
	UserIDs      []uuid.UUID
	ServiceNames []string
	StartDate    *time.Time
	EndDate      *time.Time
}
