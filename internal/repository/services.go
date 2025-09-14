package repository

import (
	"context"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pararti/effective-mobile/internal/models"
)

type ServicesRepo struct{ pool *pgxpool.Pool }

func NewServicesRepo(pool *pgxpool.Pool) *ServicesRepo {
	return &ServicesRepo{pool: pool}
}

func (r *ServicesRepo) Create(ctx context.Context, name string) (*models.Service, error) {
	q := `INSERT INTO services(name) VALUES ($1) RETURNING id, name, created_at, updated_at`
	var s models.Service
	if err := r.pool.QueryRow(ctx, q, name).Scan(&s.ID, &s.Name, &s.CreatedAt, &s.UpdatedAt); err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *ServicesRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Service, error) {
	q := `SELECT id, name, created_at, updated_at FROM services WHERE id=$1`
	var s models.Service
	if err := r.pool.QueryRow(ctx, q, id).Scan(&s.ID, &s.Name, &s.CreatedAt, &s.UpdatedAt); err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *ServicesRepo) GetByName(ctx context.Context, name string) (*models.Service, error) {
	q := `SELECT id, name, created_at, updated_at FROM services WHERE name=$1`
	var s models.Service
	if err := r.pool.QueryRow(ctx, q, name).Scan(&s.ID, &s.Name, &s.CreatedAt, &s.UpdatedAt); err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *ServicesRepo) List(ctx context.Context, qstr string, limit, offset int) ([]models.Service, error) {
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	holderCount := 1
	q := `SELECT id, name, created_at, updated_at FROM services`
	args := []any{}
	if qstr != "" {
		q += ` WHERE name ILIKE $` + strconv.Itoa(holderCount)
		args = append(args, qstr)
		holderCount++
	}
	q += ` ORDER BY name LIMIT $` + strconv.Itoa(holderCount) + ` OFFSET $` + strconv.Itoa(holderCount+1)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []models.Service
	for rows.Next() {
		var s models.Service
		if err := rows.Scan(&s.ID, &s.Name, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		res = append(res, s)
	}
	return res, rows.Err()
}

func (r *ServicesRepo) Update(ctx context.Context, id uuid.UUID, name string) (*models.Service, error) {
	q := `UPDATE services SET name=$1, updated_at=now() WHERE id=$2 RETURNING id, name, created_at, updated_at`
	var s models.Service
	if err := r.pool.QueryRow(ctx, q, name, id).Scan(&s.ID, &s.Name, &s.CreatedAt, &s.UpdatedAt); err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *ServicesRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM services WHERE id=$1`, id)
	return err
}
