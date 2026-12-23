package repository

import (
	"cmp"
	"context"
	"dz7/OrderService/models"
	"errors"
	"slices"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OrderRepo struct {
	db *gorm.DB
}

func NewOrderRepo(database *gorm.DB) *OrderRepo {
	return &OrderRepo{db: database}
}

func (r *OrderRepo) Create(ctx context.Context, order *models.Order) error {
	products := make([]models.Product, len(order.Items))
	for i, item := range order.Items {
		products[i].ID = item.ProductID
	}
	// Пересекающиеся заказы регистрируют новые товары в одном порядке.
	slices.SortFunc(products, func(a, b models.Product) int { return cmp.Compare(a.ID, b.ID) })

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		insert := clause.OnConflict{DoNothing: true}
		result := tx.Clauses(insert).Create(&order.User)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			if err := tx.Where("phone_number = ?", order.User.PhoneNumber).Take(&order.User).Error; err != nil {
				return err
			}
		}
		order.UserID = order.User.ID
		if err := tx.Clauses(insert).Create(&products).Error; err != nil {
			return err
		}
		return tx.Omit("User", "Items.Product").Create(order).Error
	})
}

func (r *OrderRepo) byOwner(ctx context.Context, phone string) *gorm.DB {
	db := r.db.WithContext(ctx)
	owner := db.Model(&models.User{}).Select("id").Where("phone_number = ?", phone)
	return db.Where("user_id = (?)", owner).Preload("Items", func(items *gorm.DB) *gorm.DB {
		return items.Order("id")
	})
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
