package repository

import (
	"context"
	"database/sql"
	"errors"

	"flower-bot/internal/domain"

	"github.com/jmoiron/sqlx"
)

type PostgresRepo struct {
	db *sqlx.DB
}

func NewPostgresRepo(db *sqlx.DB) *PostgresRepo {
	return &PostgresRepo{db: db}
}

var _ domain.OrderRepository = (*PostgresRepo)(nil)
var _ domain.ClientRepository = (*PostgresRepo)(nil)

// МЕТОД (нужно добавить)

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

func (r *PostgresRepo) CreateOrder(ctx context.Context, order *domain.Order) error {
	query, args, err := sqlx.Named(`
		INSERT INTO orders (client_tg_id, phone, product_id, budget, promo_code_id, total_amount, delivery_time, status)
		VALUES (:client_tg_id, :phone, :product_id, :budget, :promo_code_id, :total_amount, :delivery_time, :status)
		RETURNING id
	`, order)
	if err != nil {
		return err
	}

	query = r.db.Rebind(query)

	return r.db.QueryRowxContext(ctx, query, args...).Scan(&order.ID)
}

func (r *PostgresRepo) GetByTgID(ctx context.Context, tgID int64) (*domain.Client, error) {
	var client domain.Client

	err := r.db.GetContext(ctx, &client, `
		SELECT id, tg_id, phone, name, created_at
		FROM clients
		WHERE tg_id = $1
	`, tgID)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &client, nil
}

//Добавить остальные методы
// GetByPhone, Create, GetPromoCodeByCode,
// IsPromoUsedByPhone, IncrementPromoUsage, SaveReview
