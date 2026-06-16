package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/gv1don/subscriptions-service/internal/model"
)

type Subscription struct {
	repo SubscriptionRepository
	log  *slog.Logger
}

func NewSubscription(repo SubscriptionRepository, log *slog.Logger) *Subscription {
	return &Subscription{repo: repo, log: log}
}

// CreateSubscription creates a new subscription
// @Summary Create a subscription
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param body body model.CreateSubscriptionRequest true "Subscription data"
// @Success 201 {object} model.Subscription
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/subscriptions [post]
func (h *Subscription) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.log.Warn("invalid request body", "error", err)
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if req.ServiceName == "" || req.Price < 0 || req.UserID == uuid.Nil || req.StartDate <= 0 {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "missing or invalid required fields"})
		return
	}

	sub, err := h.repo.Create(r.Context(), req)
	if err != nil {
		h.log.Error("create subscription", "error", err)
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create subscription"})
		return
	}

	h.log.Info("subscription created", "id", sub.ID, "user_id", sub.UserID)
	respondJSON(w, http.StatusCreated, sub)
}

// GetSubscription returns a subscription by ID
// @Summary Get a subscription
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID (UUID)" example(a0000000-0000-0000-0000-000000000001)
// @Success 200 {object} model.Subscription
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/subscriptions/{id} [get]
func (h *Subscription) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	sub, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		h.log.Error("get subscription", "error", err, "id", id)
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to get subscription"})
		return
	}
	if sub == nil {
		respondJSON(w, http.StatusNotFound, map[string]string{"error": "subscription not found"})
		return
	}

	respondJSON(w, http.StatusOK, sub)
}

// UpdateSubscription updates a subscription
// @Summary Update a subscription
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID (UUID)" example(a0000000-0000-0000-0000-000000000001)
// @Param body body model.UpdateSubscriptionRequest true "Subscription data"
// @Success 200 {object} model.Subscription
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/subscriptions/{id} [patch]
func (h *Subscription) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	var req model.UpdateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.log.Warn("invalid request body", "error", err)
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	sub, err := h.repo.Update(r.Context(), id, req)
	if err != nil {
		h.log.Error("update subscription", "error", err, "id", id)
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update subscription"})
		return
	}
	if sub == nil {
		respondJSON(w, http.StatusNotFound, map[string]string{"error": "subscription not found"})
		return
	}

	h.log.Info("subscription updated", "id", sub.ID)
	respondJSON(w, http.StatusOK, sub)
}

// DeleteSubscription deletes a subscription
// @Summary Delete a subscription
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID (UUID)" example(a0000000-0000-0000-0000-000000000001)
// @Success 204
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/subscriptions/{id} [delete]
func (h *Subscription) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			respondJSON(w, http.StatusNotFound, map[string]string{"error": "subscription not found"})
			return
		}
		h.log.Error("delete subscription", "error", err, "id", id)
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to delete subscription"})
		return
	}

	h.log.Info("subscription deleted", "id", id)
	w.WriteHeader(http.StatusNoContent)
}

// ListSubscriptions lists subscriptions
// @Summary List subscriptions
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "Filter by user ID (UUID)" example(b0000000-0000-0000-0000-000000000001)
// @Param service_name query string false "Filter by service name" example(Netflix)
// @Param limit query int false "Limit (default 100)" example(10)
// @Param offset query int false "Offset (default 0)" example(0)
// @Success 200 {array} model.Subscription
// @Failure 500 {object} map[string]string
// @Router /api/v1/subscriptions [get]
func (h *Subscription) List(w http.ResponseWriter, r *http.Request) {
	var req model.ListSubscriptionsRequest

	if uid := r.URL.Query().Get("user_id"); uid != "" {
		parsed, err := uuid.Parse(uid)
		if err != nil {
			respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user_id"})
			return
		}
		req.UserID = &parsed
	}

	if sn := r.URL.Query().Get("service_name"); sn != "" {
		req.ServiceName = &sn
	}

	if limit := r.URL.Query().Get("limit"); limit != "" {
		v, err := strconv.Atoi(limit)
		if err != nil || v < 0 {
			respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid limit"})
			return
		}
		req.Limit = v
	}

	if offset := r.URL.Query().Get("offset"); offset != "" {
		v, err := strconv.Atoi(offset)
		if err != nil || v < 0 {
			respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid offset"})
			return
		}
		req.Offset = v
	}

	subs, err := h.repo.List(r.Context(), req)
	if err != nil {
		h.log.Error("list subscriptions", "error", err)
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list subscriptions"})
		return
	}

	respondJSON(w, http.StatusOK, subs)
}

// GetTotalCost returns total cost of subscriptions for a period
// @Summary Get total cost
// @Tags subscriptions
// @Produce json
// @Param start_date query int true "Start date (Unix timestamp)" example(1751328000)
// @Param end_date query int true "End date (Unix timestamp)" example(1764633599)
// @Param user_id query string false "Filter by user ID (UUID)" example(b0000000-0000-0000-0000-000000000001)
// @Param service_name query string false "Filter by service name" example(Netflix)
// @Success 200 {object} model.TotalCostResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/subscriptions/total-cost [get]
func (h *Subscription) GetTotalCost(w http.ResponseWriter, r *http.Request) {
	var req model.TotalCostRequest

	sd, err := strconv.ParseInt(r.URL.Query().Get("start_date"), 10, 64)
	if err != nil || sd <= 0 {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid start_date, expected Unix timestamp"})
		return
	}
	req.StartDate = sd

	ed, err := strconv.ParseInt(r.URL.Query().Get("end_date"), 10, 64)
	if err != nil || ed <= 0 {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid end_date, expected Unix timestamp"})
		return
	}
	req.EndDate = ed

	if uid := r.URL.Query().Get("user_id"); uid != "" {
		parsed, err := uuid.Parse(uid)
		if err != nil {
			respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user_id"})
			return
		}
		req.UserID = &parsed
	}

	if sn := r.URL.Query().Get("service_name"); sn != "" {
		req.ServiceName = &sn
	}

	resp, err := h.repo.TotalCost(r.Context(), req)
	if err != nil {
		h.log.Error("total cost", "error", err)
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to calculate total cost"})
		return
	}

	respondJSON(w, http.StatusOK, resp)
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

