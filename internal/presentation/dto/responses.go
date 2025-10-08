package dto

import "github.com/JanArsMAI/SubscribeService/internal/domain/entity"

type SubscribesResponse struct {
	Subscribes []OneSubscribeResponse `json:"subscribes"`
}

type OneSubscribeResponse struct {
	Id        int64  `json:"id"`
	Name      string `json:"service_name"`
	Cost      int    `json:"monthly_cost"`
	UserId    string `json:"user_id"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date,omitempty"`
}

func FromEntity(sub *entity.Subscription) OneSubscribeResponse {
	var endDate string
	if sub.EndDate != nil {
		endDate = sub.EndDate.Format("02-01-2006")
	}
	return OneSubscribeResponse{
		Id:        sub.Id,
		Name:      sub.Name,
		Cost:      sub.Cost,
		UserId:    sub.UserId.String(),
		StartDate: sub.StartDate.Format("02-01-2006"),
		EndDate:   endDate,
	}
}
