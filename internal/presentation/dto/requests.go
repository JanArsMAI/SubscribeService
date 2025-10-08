package dto

type AddSubscriptionRequest struct {
	Name      string `json:"service_name"`
	Cost      int    `json:"monthly_cost"`
	UserId    string `json:"user_id"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date,omitempty"`
}

type DeleteSubscriptionRequest struct {
	Id int64 `json:"id"`
}

type UpdateSubscriptionRequest struct {
	Id        int64   `json:"id"`
	Name      *string `json:"service_name,omitempty"`
	Cost      *int    `json:"monthly_cost,omitempty"`
	StartDate *string `json:"start_date,omitempty"`
	EndDate   *string `json:"end_date,omitempty"`
}

type CostFilterRequest struct {
	UserIDs      []string `form:"user_id"`
	ServiceNames []string `form:"service_name"`
	StartDate    string   `form:"start_date"`
	EndDate      string   `form:"end_date"`
}
