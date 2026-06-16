package model

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID          uuid.UUID  `json:"id" example:"a0000000-0000-0000-0000-000000000001"`
	ServiceName string     `json:"service_name" example:"Yandex Plus"`
	Price       int        `json:"price" example:"400"`
	UserID      uuid.UUID  `json:"user_id" example:"b0000000-0000-0000-0000-000000000001"`
	StartDate   time.Time  `json:"start_date" example:"2025-01-01T00:00:00Z"`
	EndDate     *time.Time `json:"end_date,omitempty" example:"2025-12-01T23:59:59Z"`
	CreatedAt   time.Time  `json:"created_at" example:"2025-01-01T12:00:00Z"`
	UpdatedAt   time.Time  `json:"updated_at" example:"2025-01-01T12:00:00Z"`
}

type CreateSubscriptionRequest struct {
	ServiceName string    `json:"service_name" validate:"required" example:"Yandex Plus"`
	Price       int       `json:"price" validate:"required,min=0" example:"400"`
	UserID      uuid.UUID `json:"user_id" validate:"required" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   int64     `json:"start_date" validate:"required" example:"1751328000"`
	EndDate     *int64    `json:"end_date,omitempty" example:"1764633599"`
}

type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name,omitempty" example:"Yandex Plus"`
	Price       *int    `json:"price,omitempty" example:"500"`
	StartDate   *int64  `json:"start_date,omitempty" example:"1751328000"`
	EndDate     *int64  `json:"end_date,omitempty" example:"1764633599"`
}

type ListSubscriptionsRequest struct {
	UserID      *uuid.UUID
	ServiceName *string
	Limit       int
	Offset      int
}

type TotalCostRequest struct {
	UserID      *uuid.UUID
	ServiceName *string
	StartDate   int64
	EndDate     int64
}

type TotalCostResponse struct {
	TotalCost int `json:"total_cost" example:"3900"`
}
