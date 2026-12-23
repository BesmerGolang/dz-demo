package repository

import (
	"dz7/OrderService/models"

	"gorm.io/gorm"
)

// Migrate сохраняет ID, статус и даты заказов из прежней схемы с одним товаром.
func Migrate(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		legacy := tx.Migrator().HasColumn(&models.Order{}, "phone_number")
		if legacy {
			if err := tx.AutoMigrate(&models.User{}); err != nil {
				return err
			}
			// Заполняем владельцев до того, как GORM потребует NOT NULL и внешний ключ.
			if err := tx.Exec(`ALTER TABLE orders ADD COLUMN user_id bigint`).Error; err != nil {
				return err
			}
			if err := tx.Exec(`INSERT INTO users (phone_number)
				SELECT DISTINCT phone_number FROM orders ON CONFLICT (phone_number) DO NOTHING`).Error; err != nil {
				return err
			}
			if err := tx.Exec(`UPDATE orders SET user_id = users.id FROM users
				WHERE orders.phone_number = users.phone_number`).Error; err != nil {
				return err
			}
		}
		if err := tx.AutoMigrate(&models.User{}, &models.Product{}, &models.Order{}, &models.OrderItem{}); err != nil {
			return err
		}
		if !legacy {
			return nil
		}
		if err := tx.Exec(`INSERT INTO products (id)
			SELECT DISTINCT product_id FROM orders ON CONFLICT (id) DO NOTHING`).Error; err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO order_items (order_id, product_id, quantity)
			SELECT id, product_id, quantity FROM orders`).Error; err != nil {
			return err
		}
		return tx.Exec(`ALTER TABLE orders DROP COLUMN phone_number,
			DROP COLUMN product_id, DROP COLUMN quantity`).Error
	})
}
