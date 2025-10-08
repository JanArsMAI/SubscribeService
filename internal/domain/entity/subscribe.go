package entity

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	Id        int64
	Name      string
	Cost      int
	UserId    uuid.UUID
	StartDate time.Time
	EndDate   *time.Time
}
