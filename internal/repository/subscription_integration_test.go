package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/gv1don/subscriptions-service/internal/model"
)

func setupTestDB(t *testing.T) (*pgxpool.Pool, func()) {
	t.Helper()

	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		"postgres:17-alpine",
		postgres.WithDatabase("test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	require.NoError(t, err)

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)

	// Run migration
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS subscriptions (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			service_name VARCHAR(255) NOT NULL,
			price INTEGER NOT NULL CHECK (price >= 0),
			user_id UUID NOT NULL,
			start_date TIMESTAMPTZ NOT NULL,
			end_date TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_subscriptions_user_id ON subscriptions(user_id);
		CREATE INDEX IF NOT EXISTS idx_subscriptions_service_name ON subscriptions(service_name);
		CREATE INDEX IF NOT EXISTS idx_subscriptions_start_date ON subscriptions(start_date);
		CREATE INDEX IF NOT EXISTS idx_subscriptions_end_date ON subscriptions(end_date);
	`)
	require.NoError(t, err)

	cleanup := func() {
		pool.Close()
		pgContainer.Terminate(ctx)
	}

	return pool, cleanup
}

func seedSubscription(t *testing.T, pool *pgxpool.Pool, sub model.Subscription) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		`INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		sub.ID, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate, sub.CreatedAt, sub.UpdatedAt,
	)
	require.NoError(t, err)
}

func TestRepository_Create(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSubscription(pool)

	userID := uuid.New()
	sub, err := repo.Create(context.Background(), model.CreateSubscriptionRequest{
		ServiceName: "Yandex Plus",
		Price:       400,
		UserID:      userID,
		StartDate: 1751328000,
	})
	require.NoError(t, err)
	assert.NotNil(t, sub)
	assert.Equal(t, "Yandex Plus", sub.ServiceName)
	assert.Equal(t, 400, sub.Price)
	assert.Equal(t, userID, sub.UserID)
	assert.False(t, sub.ID == uuid.Nil)
}

func TestRepository_GetByID(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSubscription(pool)
	id := uuid.New()
	userID := uuid.New()
	now := time.Now()

	seedSubscription(t, pool, model.Subscription{
		ID:          id,
		ServiceName: "Netflix",
		Price:       1200,
		UserID:      userID,
		StartDate:   now,
		CreatedAt:   now,
		UpdatedAt:   now,
	})

	sub, err := repo.GetByID(context.Background(), id)
	require.NoError(t, err)
	require.NotNil(t, sub)
	assert.Equal(t, "Netflix", sub.ServiceName)
	assert.Equal(t, 1200, sub.Price)
}

func TestRepository_GetByID_NotFound(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSubscription(pool)
	sub, err := repo.GetByID(context.Background(), uuid.New())
	require.NoError(t, err)
	assert.Nil(t, sub)
}

func TestRepository_Update(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSubscription(pool)
	id := uuid.New()
	userID := uuid.New()
	now := time.Now()

	seedSubscription(t, pool, model.Subscription{
		ID:          id,
		ServiceName: "Old Name",
		Price:       100,
		UserID:      userID,
		StartDate:   now,
		CreatedAt:   now,
		UpdatedAt:   now,
	})

	newName := "New Name"
	sub, err := repo.Update(context.Background(), id, model.UpdateSubscriptionRequest{
		ServiceName: &newName,
	})
	require.NoError(t, err)
	require.NotNil(t, sub)
	assert.Equal(t, "New Name", sub.ServiceName)
	assert.Equal(t, 100, sub.Price)
}

func TestRepository_Update_NotFound(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSubscription(pool)
	newName := "Test"
	sub, err := repo.Update(context.Background(), uuid.New(), model.UpdateSubscriptionRequest{
		ServiceName: &newName,
	})
	require.NoError(t, err)
	assert.Nil(t, sub)
}

func TestRepository_Delete(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSubscription(pool)
	id := uuid.New()
	userID := uuid.New()
	now := time.Now()

	seedSubscription(t, pool, model.Subscription{
		ID:          id,
		ServiceName: "To Delete",
		Price:       200,
		UserID:      userID,
		StartDate:   now,
		CreatedAt:   now,
		UpdatedAt:   now,
	})

	err := repo.Delete(context.Background(), id)
	require.NoError(t, err)

	sub, err := repo.GetByID(context.Background(), id)
	require.NoError(t, err)
	assert.Nil(t, sub)
}

func TestRepository_Delete_NotFound(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSubscription(pool)
	err := repo.Delete(context.Background(), uuid.New())
	assert.Error(t, err)
}

func TestRepository_List(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSubscription(pool)
	userID := uuid.New()
	now := time.Now()

	for i := 0; i < 5; i++ {
		seedSubscription(t, pool, model.Subscription{
			ID:          uuid.New(),
			ServiceName: fmt.Sprintf("Service %d", i),
			Price:       100 * (i + 1),
			UserID:      userID,
			StartDate:   now,
			CreatedAt:   now,
			UpdatedAt:   now,
		})
	}

	subs, err := repo.List(context.Background(), model.ListSubscriptionsRequest{
		Limit:  10,
		Offset: 0,
	})
	require.NoError(t, err)
	assert.Len(t, subs, 5)
}

func TestRepository_List_WithFilter(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSubscription(pool)
	userID := uuid.New()
	otherUserID := uuid.New()
	now := time.Now()

	seedSubscription(t, pool, model.Subscription{
		ID:          uuid.New(),
		ServiceName: "Netflix",
		Price:       500,
		UserID:      userID,
		StartDate:   now,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	seedSubscription(t, pool, model.Subscription{
		ID:          uuid.New(),
		ServiceName: "Spotify",
		Price:       300,
		UserID:      userID,
		StartDate:   now,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	seedSubscription(t, pool, model.Subscription{
		ID:          uuid.New(),
		ServiceName: "Netflix",
		Price:       500,
		UserID:      otherUserID,
		StartDate:   now,
		CreatedAt:   now,
		UpdatedAt:   now,
	})

	subs, err := repo.List(context.Background(), model.ListSubscriptionsRequest{
		UserID:      &userID,
		ServiceName: strPtr("Netflix"),
		Limit:       10,
	})
	require.NoError(t, err)
	assert.Len(t, subs, 1)
	assert.Equal(t, "Netflix", subs[0].ServiceName)
	assert.Equal(t, userID, subs[0].UserID)
}

func TestRepository_List_Empty(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSubscription(pool)
	subs, err := repo.List(context.Background(), model.ListSubscriptionsRequest{Limit: 10})
	require.NoError(t, err)
	assert.Empty(t, subs)
}

func TestRepository_TotalCost(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSubscription(pool)
	userID := uuid.New()
	now := time.Now()

	// Active subscriptions (no end_date)
	seedSubscription(t, pool, model.Subscription{
		ID:          uuid.New(),
		ServiceName: "Netflix",
		Price:       500,
		UserID:      userID,
		StartDate:   time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	seedSubscription(t, pool, model.Subscription{
		ID:          uuid.New(),
		ServiceName: "Spotify",
		Price:       300,
		UserID:      userID,
		StartDate:   time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC),
		CreatedAt:   now,
		UpdatedAt:   now,
	})

	resp, err := repo.TotalCost(context.Background(), model.TotalCostRequest{
		StartDate:   1735689600,
		EndDate:     1767225599,
		ServiceName: strPtr("Netflix"),
	})
	require.NoError(t, err)
	assert.Equal(t, 500, resp.TotalCost)
}

func TestRepository_TotalCost_NoOverlap(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewSubscription(pool)
	userID := uuid.New()
	now := time.Now()

	seedSubscription(t, pool, model.Subscription{
		ID:          uuid.New(),
		ServiceName: "Netflix",
		Price:       500,
		UserID:      userID,
		StartDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:     timePtr(time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)),
		CreatedAt:   now,
		UpdatedAt:   now,
	})

	resp, err := repo.TotalCost(context.Background(), model.TotalCostRequest{
		StartDate: 1672531200,
		EndDate:   1685577600,
	})
	require.NoError(t, err)
	assert.Equal(t, 0, resp.TotalCost)
}

func strPtr(s string) *string { return &s }

func timePtr(t time.Time) *time.Time { return &t }
