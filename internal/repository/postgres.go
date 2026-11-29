package repository

import (
	"context"
	"database/sql"
	"errors"

	"flower-bot/internal/domain"

	"github.com/jmoiron/sqlx"
)

// ========== КАРКАС (вы уже вставили) ==========

type PostgresRepo struct {
	db *sqlx.DB
}

func NewPostgresRepo(db *sqlx.DB) *PostgresRepo {
	return &PostgresRepo{db: db}
}

var _ domain.OrderRepository = (*PostgresRepo)(nil)
var _ domain.ClientRepository = (*PostgresRepo)(nil)

// ========== МЕТОД (нужно добавить) ==========

func (r *PostgresRepo) GetProductByID(ctx context.Context, id int64) (*domain.Product, error) {
	var product domain.Product

	err := r.db.GetContext(ctx, &product, `
        SELECT id, title, price, description, photo_url, is_active, created_at
        FROM products
        WHERE id = $1
    `, id)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &product, nil
}

// ========== ОСТАЛЬНЫЕ МЕТОДЫ (ваша задача) ==========
// GetByTgID, GetByPhone, Create, GetPromoCodeByCode,
// IsPromoUsedByPhone, CreateOrder, IncrementPromoUsage, SaveReview
