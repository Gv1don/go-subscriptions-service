package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gv1don/subscriptions-service/internal/model"
)

type Subscription struct {
	pool *pgxpool.Pool
}

func NewSubscription(pool *pgxpool.Pool) *Subscription {
	return &Subscription{pool: pool}
}

func (r *Subscription) Create(ctx context.Context, req model.CreateSubscriptionRequest) (*model.Subscription, error) {
	startDate := timeFromUnix(req.StartDate)

	var endDate *time.Time
	if req.EndDate != nil {
		t := timeFromUnix(*req.EndDate)
		endDate = &t
	}

	sub := &model.Subscription{}
	err := r.pool.QueryRow(ctx,
		`INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at`,
		req.ServiceName, req.Price, req.UserID, startDate, endDate,
	).Scan(
		&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID,
		&sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert subscription: %w", err)
	}

	return sub, nil
}

func (r *Subscription) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	sub := &model.Subscription{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		 FROM subscriptions WHERE id = $1`, id,
	).Scan(
		&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID,
		&sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get subscription by id: %w", err)
	}

	return sub, nil
}

func (r *Subscription) Update(ctx context.Context, id uuid.UUID, req model.UpdateSubscriptionRequest) (*model.Subscription, error) {
	setClauses := []string{}
	args := []any{}
	argIdx := 1

	if req.ServiceName != nil {
		setClauses = append(setClauses, fmt.Sprintf("service_name = $%d", argIdx))
		args = append(args, *req.ServiceName)
		argIdx++
	}
	if req.Price != nil {
		setClauses = append(setClauses, fmt.Sprintf("price = $%d", argIdx))
		args = append(args, *req.Price)
		argIdx++
	}
	if req.StartDate != nil {
		t := timeFromUnix(*req.StartDate)
		setClauses = append(setClauses, fmt.Sprintf("start_date = $%d", argIdx))
		args = append(args, t)
		argIdx++
	}
	if req.EndDate != nil {
		t := timeFromUnix(*req.EndDate)
		setClauses = append(setClauses, fmt.Sprintf("end_date = $%d", argIdx))
		args = append(args, t)
		argIdx++
	}

	if len(setClauses) == 0 {
		return r.GetByID(ctx, id)
	}

	setClauses = append(setClauses, fmt.Sprintf("updated_at = NOW()"))
	args = append(args, id)

	query := fmt.Sprintf(
		`UPDATE subscriptions SET %s WHERE id = $%d
		 RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at`,
		joinClauses(setClauses, ", "), argIdx,
	)

	sub := &model.Subscription{}
	err := r.pool.QueryRow(ctx, query, args...).Scan(
		&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID,
		&sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("update subscription: %w", err)
	}

	return sub, nil
}

func (r *Subscription) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM subscriptions WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete subscription: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *Subscription) List(ctx context.Context, req model.ListSubscriptionsRequest) ([]model.Subscription, error) {
	whereClauses := []string{}
	args := []any{}
	argIdx := 1

	if req.UserID != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("user_id = $%d", argIdx))
		args = append(args, *req.UserID)
		argIdx++
	}
	if req.ServiceName != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("service_name = $%d", argIdx))
		args = append(args, *req.ServiceName)
		argIdx++
	}

	where := ""
	if len(whereClauses) > 0 {
		where = "WHERE " + joinClauses(whereClauses, " AND ")
	}

	if req.Limit <= 0 {
		req.Limit = 100
	}

	query := fmt.Sprintf(
		`SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		 FROM subscriptions %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		where, argIdx, argIdx+1,
	)
	args = append(args, req.Limit, req.Offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}
	defer rows.Close()

	var subs []model.Subscription
	for rows.Next() {
		var sub model.Subscription
		if err := rows.Scan(
			&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID,
			&sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan subscription: %w", err)
		}
		subs = append(subs, sub)
	}

	if subs == nil {
		subs = []model.Subscription{}
	}

	return subs, nil
}

func (r *Subscription) TotalCost(ctx context.Context, req model.TotalCostRequest) (*model.TotalCostResponse, error) {
	whereClauses := []string{}
	args := []any{}
	argIdx := 1

	// sub.date ranges overlap with the requested period
	// Period: [startDate, endDate)
	// Subscription overlaps if start_date < endDate AND (end_date IS NULL OR end_date >= startDate)
	startDate := timeFromUnix(req.StartDate)
	endDate := timeFromUnix(req.EndDate)

	whereClauses = append(whereClauses, fmt.Sprintf("start_date < $%d", argIdx))
	args = append(args, endDate)
	argIdx++

	whereClauses = append(whereClauses, fmt.Sprintf("(end_date IS NULL OR end_date >= $%d)", argIdx))
	args = append(args, startDate)
	argIdx++

	if req.UserID != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("user_id = $%d", argIdx))
		args = append(args, *req.UserID)
		argIdx++
	}
	if req.ServiceName != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("service_name = $%d", argIdx))
		args = append(args, *req.ServiceName)
		argIdx++
	}

	where := "WHERE " + joinClauses(whereClauses, " AND ")

	var total int
	err := r.pool.QueryRow(ctx,
		fmt.Sprintf(`SELECT COALESCE(SUM(price), 0) FROM subscriptions %s`, where),
		args...,
	).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("total cost: %w", err)
	}

	return &model.TotalCostResponse{TotalCost: total}, nil
}

func timeFromUnix(ts int64) time.Time {
	return time.Unix(ts, 0)
}

func joinClauses(clauses []string, sep string) string {
	result := ""
	for i, c := range clauses {
		if i > 0 {
			result += sep
		}
		result += c
	}
	return result
}
