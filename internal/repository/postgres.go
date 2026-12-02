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


func (r *PostgresRepo) GetByPhone(ctx context.Context, phone string) (*domain.Client, error) {
	var client domain.Client

	err := r.db.GetContext(ctx, &client, `
		SELECT id, tg_id, phone, name, created_at
		FROM clients
		WHERE phone = $1
	`, phone)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &client, nil
}

func (r *PostgresRepo) Create(ctx context.Context, client *domain.Client) error {
	query, args, err := sqlx.Named(`
		INSERT INTO clients (tg_id, phone, name)
		VALUES (:tg_id, :phone, :name)
		RETURNING id
	`, client)
	if err != nil {
		return err
	}
	
	query = r.db.Rebind(query)

	return r.db.QueryRowxContext(ctx, query, args...).Scan(&client.ID)
} 

// ИСПРАВЛЕННЫЙ GetPromoCodeByCode (добавлены все поля)
func (r *PostgresRepo) GetPromoCodeByCode(ctx context.Context, code string) (*domain.PromoCode, error) {
	var promoCode domain.PromoCode

	err := r.db.GetContext(ctx, &promoCode, `
		SELECT id, code, discount_percent, source, usage_limit, usage_count, min_order_amount, valid_until, is_active, created_at
		FROM promo_codes
		WHERE code = $1
	`, code)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &promoCode, nil
}

// ИСПРАВЛЕННЫЙ IsPromoUsedByPhone (добавлен promoID, ищем в orders)
func (r *PostgresRepo) IsPromoUsedByPhone(ctx context.Context, phone string, promoID int64) (bool, error) {
	var used bool

	// Проверяем, есть ли заказ с этим телефоном и этим промокодом
	err := r.db.GetContext(ctx, &used, `
		SELECT EXISTS(
			SELECT 1 FROM orders 
			WHERE phone = $1 AND promo_code_id = $2
		)
	`, phone, promoID)
	
	if err != nil {
		return false, err
	}

	return used, nil
}

func (r *PostgresRepo) IncrementPromoUsage(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE promo_codes 
		SET usage_count = usage_count + 1 
		WHERE id = $1
	`, id)
	
	return err
}

func (r *PostgresRepo) SaveReview(ctx context.Context, review *domain.Review) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO reviews (client_tg_id, client_name, message_text)
		VALUES ($1, $2, $3)
	`, review.ClientTgID, review.ClientName, review.MessageText)
	return err
}

func (r *PostgresRepo) GetReviewsByProductID(ctx context.Context, productID int64) ([]domain.Review, error) {
	var reviews []domain.Review

	err := r.db.SelectContext(ctx, &reviews, `
		SELECT id, client_tg_id, product_id, rating, comment
		FROM reviews
		WHERE product_id = $1
	`, productID)
	
	if err != nil {
		return nil, err
	}

	return reviews, nil
}

