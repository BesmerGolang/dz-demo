package service

import (
	"context"
	"dz7/OrderService/models"
	"dz7/OrderService/repository"
)

type OrderService struct {
	repo *repository.OrderRepo
}

func NewOrderService(repo *repository.OrderRepo) *OrderService {
	return &OrderService{repo: repo}
}

func (s *OrderService) Create(ctx context.Context, phone string, productID int64, quantity int) (*models.Order, error) {
	order := &models.Order{
		PhoneNumber: phone,
		ProductID:   productID,
		Quantity:    quantity,
		Status:      "created",
	}
	if err := s.repo.Create(ctx, order); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *OrderService) GetByID(ctx context.Context, phone string, id int64) (*models.Order, error) {
	return s.repo.GetByID(ctx, phone, id)
}

func (s *OrderService) History(ctx context.Context, phone string) ([]models.Order, error) {
	return s.repo.History(ctx, phone)
}
