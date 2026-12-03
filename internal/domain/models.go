package domain

import (
	"context"
	"time"
)

type Client struct {
	ID        int64     `db:"id"`
	TgID      int64     `db:"tg_id"`
	Phone     string    `db:"phone"`
	Name      string    `db:"name"`
	CreatedAt time.Time `db:"created_at"`
}

type Product struct {
	ID          int64     `db:"id"`
	Title       string    `db:"title"`
	Price       int64     `db:"price"`
	Description string    `db:"description"`
	PhotoURL    string    `db:"photo_url"`
	IsActive    bool      `db:"is_active"`
	CreatedAt   time.Time `db:"created_at"`
}

type PromoCode struct {
	ID              int64      `db:"id"`
	Code            string     `db:"code"`
	DiscountPercent int        `db:"discount_percent"`
	Source          string     `db:"source"`
	UsageLimit      *int       `db:"usage_limit"` // NULL = без лимита
	UsageCount      int        `db:"usage_count"`
	MinOrderAmount  int64      `db:"min_order_amount"`
	ValidUntil      *time.Time `db:"valid_until"` // NULL = бессрочно
	IsActive        bool       `db:"is_active"`
	CreatedAt       time.Time  `db:"created_at"`
}

type Order struct {
	ID           int64     `db:"id"`
	ClientTgID   int64     `db:"client_tg_id"`
	Phone        string    `db:"phone"`
	ProductID    *int64    `db:"product_id"`
	Budget       *int64    `db:"budget"`
	PromoCodeID  *int64    `db:"promo_code_id"` // только один промокод на заказ
	TotalAmount  int64     `db:"total_amount"`
	DeliveryTime time.Time `db:"delivery_time"`
	Status       string    `db:"status"`
	CreatedAt    time.Time `db:"created_at"`
}

type Review struct {
	ID          int64     `db:"id"`
	ClientTgID  int64     `db:"client_tg_id"`
	ClientName  string    `db:"client_name"`
	MessageText string    `db:"message_text"`
	CreatedAt   time.Time `db:"created_at"`
}

type ClientRepository interface {
	GetByTgID(ctx context.Context, tgID int64) (*Client, error)
	GetByPhone(ctx context.Context, phone string) (*Client, error)
	Create(ctx context.Context, client *Client) error
}

type OrderRepository interface {
	CreateOrder(ctx context.Context, order *Order) error
	GetProductByID(ctx context.Context, id int64) (*Product, error)
	GetPromoCodeByCode(ctx context.Context, code string) (*PromoCode, error)
	IsPromoUsedByPhone(ctx context.Context, phone string, promoID int64) (bool, error) // ← защита от мультиаккаунтов
	IncrementPromoUsage(ctx context.Context, id int64) error
	SaveReview(ctx context.Context, review *Review) error
}

type OrderUseCase interface {
	PlaceOrder(ctx context.Context, order *Order, promoCodeStr string) error
	ProcessReview(ctx context.Context, review *Review) error
}
