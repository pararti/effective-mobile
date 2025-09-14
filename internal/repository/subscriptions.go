package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pararti/effective-mobile/internal/models"
)

type SubscriptionsRepo struct {
	pool *pgxpool.Pool
}

func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	return pgxpool.NewWithConfig(ctx, cfg)
}

func NewSubscriptionsRepo(pool *pgxpool.Pool) *SubscriptionsRepo {
	return &SubscriptionsRepo{pool: pool}
}

func (r *SubscriptionsRepo) Create(ctx context.Context, s *models.Subscription) error {
	q := `
INSERT INTO subscriptions (service_id, price, user_id, start_date, end_date)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, created_at, updated_at`

	return r.pool.QueryRow(ctx, q, s.ServiceID, s.Price, s.UserID, s.StartDate, s.EndDate).
		Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
}

func (r *SubscriptionsRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error) {
	q := `
SELECT sub.id, sub.service_id, svc.name, sub.price, sub.user_id, sub.start_date, sub.end_date, sub.created_at, sub.updated_at
FROM subscriptions sub
JOIN services svc ON svc.id=sub.service_id
WHERE sub.id=$1`
	var s models.Subscription
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&s.ID, &s.ServiceID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &s.EndDate, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SubscriptionsRepo) Update(ctx context.Context, id uuid.UUID, s *models.Subscription) (*models.Subscription, error) {
	q := `
UPDATE subscriptions
SET service_id=$1, price=$2, user_id=$3, start_date=$4, end_date=$5, updated_at=now()
WHERE id=$6
RETURNING id, service_id, price, user_id, start_date, end_date, created_at, updated_at`
	var out models.Subscription
	err := r.pool.QueryRow(ctx, q, s.ServiceID, s.Price, s.UserID, s.StartDate, s.EndDate, id).Scan(
		&out.ID, &out.ServiceID, &out.Price, &out.UserID, &out.StartDate, &out.EndDate, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if err := r.pool.QueryRow(ctx, `SELECT name FROM services WHERE id=$1`, out.ServiceID).Scan(&out.ServiceName); err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *SubscriptionsRepo) Delete(ctx context.Context, id uuid.UUID) error {
	ct, err := r.pool.Exec(ctx, `DELETE FROM subscriptions WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errors.New("not found")
	}
	return nil
}

type ListFilter struct {
	UserID      *uuid.UUID
	ServiceName *string
	Limit       int
	Offset      int
}

func (r *SubscriptionsRepo) List(ctx context.Context, f ListFilter) ([]models.Subscription, error) {
	where := []string{"1 = 1"}
	args := []any{}
	if f.UserID != nil {
		args = append(args, *f.UserID)
		where = append(where, fmt.Sprintf("sub.user_id=$%d", len(args)))
	}
	if f.ServiceName != nil && *f.ServiceName != "" {
		args = append(args, *f.ServiceName)
		where = append(where, fmt.Sprintf("svc.name ILIKE $%d", len(args)))
	}
	if f.Limit <= 0 || f.Limit > 1000 {
		f.Limit = 100
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	args = append(args, f.Limit, f.Offset)
	q := fmt.Sprintf(`
SELECT sub.id, sub.service_id, svc.name, sub.price, sub.user_id, sub.start_date, sub.end_date, sub.created_at, sub.updated_at
FROM subscriptions sub
JOIN services svc ON svc.id=sub.service_id
WHERE %s
ORDER BY sub.created_at DESC
LIMIT $%d OFFSET $%d`, strings.Join(where, " AND "), len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []models.Subscription
	for rows.Next() {
		var s models.Subscription
		if err := rows.Scan(&s.ID, &s.ServiceID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &s.EndDate, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		res = append(res, s)
	}
	return res, rows.Err()
}

func (r *SubscriptionsRepo) Total(ctx context.Context, from, to time.Time, userID *uuid.UUID, serviceName *string) (int64, error) {
	where := make([]string, 0, 2)
	args := []any{from, to}
	where = append(where, "sub.start_date <= $2")
	where = append(where, "(sub.end_date IS NULL OR sub.end_date >= $1)")
	if userID != nil {
		args = append(args, *userID)
		where = append(where, fmt.Sprintf("sub.user_id=$%d", len(args)))
	}
	if serviceName != nil && *serviceName != "" {
		args = append(args, *serviceName)
		where = append(where, fmt.Sprintf("svc.name ILIKE $%d", len(args)))
	}
	q := fmt.Sprintf(`
WITH filt AS (
  SELECT sub.price,
         GREATEST(sub.start_date, $1::date) AS eff_start,
         LEAST(COALESCE(sub.end_date, $2::date), $2::date) AS eff_end
  FROM subscriptions sub
  JOIN services svc ON svc.id=sub.service_id
  WHERE %s
),
norm AS (
  SELECT price, eff_start, eff_end,
         CASE WHEN eff_start > eff_end THEN 0
              ELSE (
                (DATE_PART('year', AGE(eff_end, eff_start))::int * 12)
              + (DATE_PART('month', AGE(eff_end, eff_start))::int)
              + 1
              )
         END AS months
  FROM filt
)
SELECT COALESCE(SUM(price * months),0) FROM norm`, strings.Join(where, " AND "))
	var total int64
	if err := r.pool.QueryRow(ctx, q, args...).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}
