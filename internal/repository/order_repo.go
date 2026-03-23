package repository

import (
	"ecommerce/internal/model"
	"ecommerce/pkg/dbutil"
	"time"

	"gorm.io/gorm"
)

type OrderRepo struct {
	db *gorm.DB
}

func NewOrderRepo(db *gorm.DB) *OrderRepo {
	return &OrderRepo{db: db}
}

func (r *OrderRepo) FindByID(orderID uint) (*model.Order, error) {
	var order model.Order
	if err := r.db.First(&order, orderID).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByIDForUpdate 加锁查询，用于事务中防止并发
func (r *OrderRepo) FindByIDForUpdate(tx *gorm.DB, orderID uint) (*model.Order, error) {
	var order model.Order
	if err := dbutil.WithUpdateLock(tx).First(&order, orderID).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *OrderRepo) Create(tx *gorm.DB, order *model.Order) error {
	return tx.Create(order).Error
}

func (r *OrderRepo) UpdateStatus(tx *gorm.DB, order *model.Order, status string, paidAt *time.Time) error {
	updates := map[string]any{"status": status}
	if paidAt != nil {
		updates["paid_at"] = paidAt
	}
	return tx.Model(order).Updates(updates).Error
}

func (r *OrderRepo) DB() *gorm.DB {
	return r.db
}
