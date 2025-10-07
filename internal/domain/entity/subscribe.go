package entity

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	Id        int64     `db:"id"`
	Name      string    `db:"service_name"`
	Cost      int       `db:"monthly_cost"`
	UserId    uuid.UUID `db:"user_id"`
	StartDate time.Time `db:"start_date"`
	EndDate   time.Time `db:"end_date"`
}
