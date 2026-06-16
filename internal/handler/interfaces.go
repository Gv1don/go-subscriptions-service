package handler

import (
	"context"

	"github.com/google/uuid"

	"github.com/gv1don/subscriptions-service/internal/model"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, req model.CreateSubscriptionRequest) (*model.Subscription, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error)
	Update(ctx context.Context, id uuid.UUID, req model.UpdateSubscriptionRequest) (*model.Subscription, error)
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, req model.ListSubscriptionsRequest) ([]model.Subscription, error)
	TotalCost(ctx context.Context, req model.TotalCostRequest) (*model.TotalCostResponse, error)
}
