package usecase

import (
	"context"
	"errors"
	"time"

	"flower-bot/internal/domain"
)

type OrderUsecase struct {
	orderRepo domain.OrderRepository
}

func NewOrderUsecase(orderRepo domain.OrderRepository) *OrderUsecase {
	return &OrderUsecase{orderRepo: orderRepo}
}

var _ domain.OrderUseCase = (*OrderUsecase)(nil)

func (uc *OrderUsecase) PlaceOrder(ctx context.Context, order *domain.Order, promoCodeStr string) error {
	if promoCodeStr != "" {
		promo, err := uc.orderRepo.GetPromoCodeByCode(ctx, promoCodeStr)
		if err != nil {
			return err
		}
		if promo == nil {
			return errors.New("промокод не найден")
		}

		if !promo.IsActive {
			return errors.New("промокод неактивен")
		}

		if promo.ValidUntil != nil && time.Now().After(*promo.ValidUntil) {
			return errors.New("срок действия промокода истек")
		}

		if promo.UsageLimit != nil && promo.UsageCount >= *promo.UsageLimit {
			return errors.New("лимит использований промокода исчерпан")
		}

		if order.TotalAmount < promo.MinOrderAmount {
			return errors.New("сумма заказа меньше минимальной для этого промокода")
		}

		used, err := uc.orderRepo.IsPromoUsedByPhone(ctx, order.Phone, promo.ID)
		if err != nil {
			return err
		}
		if used {
			return errors.New("этот промокод уже использовался с вашего номера телефона")
		}

		discount := order.TotalAmount * int64(promo.DiscountPercent) / 100
		order.TotalAmount = order.TotalAmount - discount

		order.PromoCodeID = &promo.ID
	}

	order.Status = "new"
	order.CreatedAt = time.Now()

	if err := uc.orderRepo.CreateOrder(ctx, order); err != nil {
		return err
	}

	if order.PromoCodeID != nil {
		if err := uc.orderRepo.IncrementPromoUsage(ctx, *order.PromoCodeID); err != nil {
			return err
		}
	}

	return nil
}

func (uc *OrderUsecase) ProcessReview(ctx context.Context, review *domain.Review) error {
	return uc.orderRepo.SaveReview(ctx, review)
}
