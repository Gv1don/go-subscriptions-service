package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gv1don/subscriptions-service/internal/model"
)

type mockRepo struct {
	createFn    func(ctx context.Context, req model.CreateSubscriptionRequest) (*model.Subscription, error)
	getByIDFn   func(ctx context.Context, id uuid.UUID) (*model.Subscription, error)
	updateFn    func(ctx context.Context, id uuid.UUID, req model.UpdateSubscriptionRequest) (*model.Subscription, error)
	deleteFn    func(ctx context.Context, id uuid.UUID) error
	listFn      func(ctx context.Context, req model.ListSubscriptionsRequest) ([]model.Subscription, error)
	totalCostFn func(ctx context.Context, req model.TotalCostRequest) (*model.TotalCostResponse, error)
}

func (m *mockRepo) Create(ctx context.Context, req model.CreateSubscriptionRequest) (*model.Subscription, error) {
	return m.createFn(ctx, req)
}
func (m *mockRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockRepo) Update(ctx context.Context, id uuid.UUID, req model.UpdateSubscriptionRequest) (*model.Subscription, error) {
	return m.updateFn(ctx, id, req)
}
func (m *mockRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockRepo) List(ctx context.Context, req model.ListSubscriptionsRequest) ([]model.Subscription, error) {
	return m.listFn(ctx, req)
}
func (m *mockRepo) TotalCost(ctx context.Context, req model.TotalCostRequest) (*model.TotalCostResponse, error) {
	return m.totalCostFn(ctx, req)
}

func newTestHandler(repo SubscriptionRepository) *Subscription {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	return NewSubscription(repo, log)
}

func TestCreateSubscription_Success(t *testing.T) {
	userID := uuid.New()
	now := time.Now()

	repo := &mockRepo{
		createFn: func(ctx context.Context, req model.CreateSubscriptionRequest) (*model.Subscription, error) {
			return &model.Subscription{
				ID:          uuid.New(),
				ServiceName: req.ServiceName,
				Price:       req.Price,
				UserID:      req.UserID,
				StartDate:   now,
				CreatedAt:   now,
				UpdatedAt:   now,
			}, nil
		},
	}

	h := newTestHandler(repo)

	body := map[string]any{
		"service_name": "Yandex Plus",
		"price":        400,
		"user_id":      userID.String(),
		"start_date":   1751328000,
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/subscriptions", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Create(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var resp model.Subscription
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "Yandex Plus", resp.ServiceName)
	assert.Equal(t, 400, resp.Price)
	assert.Equal(t, userID, resp.UserID)
}

func TestCreateSubscription_InvalidBody(t *testing.T) {
	h := newTestHandler(&mockRepo{})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/subscriptions", bytes.NewReader([]byte(`invalid`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateSubscription_MissingFields(t *testing.T) {
	h := newTestHandler(&mockRepo{})

	body := map[string]any{
		"service_name": "",
		"price":        -1,
		"user_id":      "",
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/subscriptions", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetSubscription_Success(t *testing.T) {
	subID := uuid.New()
	userID := uuid.New()
	now := time.Now()

	repo := &mockRepo{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
			return &model.Subscription{
				ID:          subID,
				ServiceName: "Yandex Plus",
				Price:       400,
				UserID:      userID,
				StartDate:   now,
				CreatedAt:   now,
				UpdatedAt:   now,
			}, nil
		},
	}

	h := newTestHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions/"+subID.String(), nil)
	w := httptest.NewRecorder()

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", subID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	h.GetByID(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp model.Subscription
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, subID, resp.ID)
}

func TestGetSubscription_NotFound(t *testing.T) {
	repo := &mockRepo{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
			return nil, nil
		},
	}

	h := newTestHandler(repo)
	subID := uuid.New()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions/"+subID.String(), nil)
	w := httptest.NewRecorder()

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", subID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	h.GetByID(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestGetSubscription_InvalidID(t *testing.T) {
	h := newTestHandler(&mockRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions/invalid", nil)
	w := httptest.NewRecorder()

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "invalid")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	h.GetByID(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDeleteSubscription_Success(t *testing.T) {
	repo := &mockRepo{
		deleteFn: func(ctx context.Context, id uuid.UUID) error {
			return nil
		},
	}

	h := newTestHandler(repo)
	subID := uuid.New()

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/subscriptions/"+subID.String(), nil)
	w := httptest.NewRecorder()

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", subID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	h.Delete(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestDeleteSubscription_NotFound(t *testing.T) {
	repo := &mockRepo{
		deleteFn: func(ctx context.Context, id uuid.UUID) error {
			return pgx.ErrNoRows
		},
	}

	h := newTestHandler(repo)
	subID := uuid.New()

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/subscriptions/"+subID.String(), nil)
	w := httptest.NewRecorder()

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", subID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	h.Delete(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestListSubscriptions_Success(t *testing.T) {
	now := time.Now()
	repo := &mockRepo{
		listFn: func(ctx context.Context, req model.ListSubscriptionsRequest) ([]model.Subscription, error) {
			return []model.Subscription{
				{ID: uuid.New(), ServiceName: "Netflix", Price: 500, UserID: uuid.New(), StartDate: now, CreatedAt: now, UpdatedAt: now},
			}, nil
		},
	}

	h := newTestHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions", nil)
	w := httptest.NewRecorder()

	h.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var subs []model.Subscription
	err := json.Unmarshal(w.Body.Bytes(), &subs)
	require.NoError(t, err)
	assert.Len(t, subs, 1)
}

func TestTotalCost_Success(t *testing.T) {
	repo := &mockRepo{
		totalCostFn: func(ctx context.Context, req model.TotalCostRequest) (*model.TotalCostResponse, error) {
			return &model.TotalCostResponse{TotalCost: 1200}, nil
		},
	}

	h := newTestHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions/total-cost?start_date=1735689600&end_date=1767225599", nil)
	w := httptest.NewRecorder()

	h.GetTotalCost(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp model.TotalCostResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, 1200, resp.TotalCost)
}

func TestTotalCost_MissingDates(t *testing.T) {
	h := newTestHandler(&mockRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions/total-cost", nil)
	w := httptest.NewRecorder()

	h.GetTotalCost(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestTotalCost_InvalidDate(t *testing.T) {
	h := newTestHandler(&mockRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions/total-cost?start_date=invalid&end_date=1767225599", nil)
	w := httptest.NewRecorder()

	h.GetTotalCost(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUpdateSubscription_Success(t *testing.T) {
	subID := uuid.New()
	now := time.Now()

	repo := &mockRepo{
		updateFn: func(ctx context.Context, id uuid.UUID, req model.UpdateSubscriptionRequest) (*model.Subscription, error) {
			return &model.Subscription{
				ID:          subID,
				ServiceName: *req.ServiceName,
				Price:       400,
				UserID:      uuid.New(),
				StartDate:   now,
				EndDate:     nil,
				CreatedAt:   now,
				UpdatedAt:   now,
			}, nil
		},
	}

	h := newTestHandler(repo)

	body := map[string]any{
		"service_name": "Yandex Plus Updated",
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/subscriptions/"+subID.String(), bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", subID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	h.Update(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp model.Subscription
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "Yandex Plus Updated", resp.ServiceName)
}

func TestUpdateSubscription_NotFound(t *testing.T) {
	repo := &mockRepo{
		updateFn: func(ctx context.Context, id uuid.UUID, req model.UpdateSubscriptionRequest) (*model.Subscription, error) {
			return nil, nil
		},
	}

	h := newTestHandler(repo)
	subID := uuid.New()

	body := map[string]any{"price": 500}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/subscriptions/"+subID.String(), bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", subID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	h.Update(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestUpdateSubscription_InvalidID(t *testing.T) {
	h := newTestHandler(&mockRepo{})

	body := map[string]any{"price": 500}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/subscriptions/invalid", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "invalid")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	h.Update(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestListSubscriptions_Empty(t *testing.T) {
	repo := &mockRepo{
		listFn: func(ctx context.Context, req model.ListSubscriptionsRequest) ([]model.Subscription, error) {
			return []model.Subscription{}, nil
		},
	}

	h := newTestHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions", nil)
	w := httptest.NewRecorder()

	h.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var subs []model.Subscription
	err := json.Unmarshal(w.Body.Bytes(), &subs)
	require.NoError(t, err)
	assert.Len(t, subs, 0)
}

func TestListSubscriptions_WithFilters(t *testing.T) {
	now := time.Now()
	userID := uuid.New()

	repo := &mockRepo{
		listFn: func(ctx context.Context, req model.ListSubscriptionsRequest) ([]model.Subscription, error) {
			assert.Equal(t, userID, *req.UserID)
			assert.Equal(t, "Netflix", *req.ServiceName)
			return []model.Subscription{
				{ID: uuid.New(), ServiceName: "Netflix", Price: 500, UserID: userID, StartDate: now, CreatedAt: now, UpdatedAt: now},
			}, nil
		},
	}

	h := newTestHandler(repo)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/subscriptions?user_id=%s&service_name=Netflix", userID.String()), nil)
	w := httptest.NewRecorder()

	h.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestListSubscriptions_InvalidLimit(t *testing.T) {
	h := newTestHandler(&mockRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions?limit=-1", nil)
	w := httptest.NewRecorder()

	h.List(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestListSubscriptions_InvalidUserID(t *testing.T) {
	h := newTestHandler(&mockRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions?user_id=invalid", nil)
	w := httptest.NewRecorder()

	h.List(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateSubscription_ServerError(t *testing.T) {
	repo := &mockRepo{
		createFn: func(ctx context.Context, req model.CreateSubscriptionRequest) (*model.Subscription, error) {
			return nil, assert.AnError
		},
	}

	h := newTestHandler(repo)

	body := map[string]any{
		"service_name": "Test",
		"price":        100,
		"user_id":      uuid.New().String(),
		"start_date":   1735689600,
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/subscriptions", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Create(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestGetSubscription_ServerError(t *testing.T) {
	repo := &mockRepo{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
			return nil, assert.AnError
		},
	}

	h := newTestHandler(repo)
	subID := uuid.New()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions/"+subID.String(), nil)
	w := httptest.NewRecorder()

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", subID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	h.GetByID(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestTotalCost_WithFilters(t *testing.T) {
	userID := uuid.New()

	repo := &mockRepo{
		totalCostFn: func(ctx context.Context, req model.TotalCostRequest) (*model.TotalCostResponse, error) {
			assert.Equal(t, userID, *req.UserID)
			sn := "Netflix"
			assert.Equal(t, &sn, req.ServiceName)
			return &model.TotalCostResponse{TotalCost: 500}, nil
		},
	}

	h := newTestHandler(repo)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/subscriptions/total-cost?start_date=1735689600&end_date=1767225599&user_id=%s&service_name=Netflix", userID.String()), nil)
	w := httptest.NewRecorder()

	h.GetTotalCost(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp model.TotalCostResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, 500, resp.TotalCost)
}

func TestTotalCost_InvalidUserID(t *testing.T) {
	h := newTestHandler(&mockRepo{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions/total-cost?start_date=1735689600&end_date=1767225599&user_id=invalid", nil)
	w := httptest.NewRecorder()

	h.GetTotalCost(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDeleteSubscription_InvalidID(t *testing.T) {
	h := newTestHandler(&mockRepo{})

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/subscriptions/invalid", nil)
	w := httptest.NewRecorder()

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "invalid")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	h.Delete(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
