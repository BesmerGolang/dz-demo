package repository

import (
	"context"
	"dz7/OrderService/models"
	"errors"

	"gorm.io/gorm"
)

type OrderRepo struct {
	db *gorm.DB
}

func NewOrderRepo(database *gorm.DB) *OrderRepo {
	return &OrderRepo{db: database}
}

func (r *OrderRepo) Create(ctx context.Context, order *models.Order) error {
	return r.db.WithContext(ctx).Create(order).Error
}

func (r *OrderRepo) byOwner(ctx context.Context, phone string) *gorm.DB {
	return r.db.WithContext(ctx).Where("phone_number = ?", phone)
}

func (r *OrderRepo) GetByID(ctx context.Context, phone string, id int64) (*models.Order, error) {
	var order models.Order
	err := r.byOwner(ctx, phone).First(&order, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *OrderRepo) History(ctx context.Context, phone string) ([]models.Order, error) {
	var orders []models.Order
	err := r.byOwner(ctx, phone).Order("created_at DESC, id DESC").Find(&orders).Error
	return orders, err
}
