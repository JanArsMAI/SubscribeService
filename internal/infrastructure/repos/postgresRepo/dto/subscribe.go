package dto

import (
	"time"

	"github.com/JanArsMAI/SubscribeService/internal/domain/entity"
	"github.com/google/uuid"
)

type Subscription struct {
	Id        int64      `db:"id"`
	Name      string     `db:"service_name"`
	Cost      int        `db:"monthly_cost"`
	UserId    string     `db:"user_id"`
	StartDate time.Time  `db:"start_date"`
	EndDate   *time.Time `db:"end_date"`
}

func (d *Subscription) ToEntity() (*entity.Subscription, error) {
	uid, err := uuid.Parse(d.UserId)
	if err != nil {
		return nil, err
	}

	return &entity.Subscription{
		Id:        d.Id,
		Name:      d.Name,
		Cost:      d.Cost,
		UserId:    uid,
		StartDate: d.StartDate,
		EndDate:   d.EndDate,
	}, nil
}

func FromEntity(e *entity.Subscription) *Subscription {
	return &Subscription{
		Id:        e.Id,
		Name:      e.Name,
		Cost:      e.Cost,
		UserId:    e.UserId.String(),
		StartDate: e.StartDate,
		EndDate:   e.EndDate,
	}
}
