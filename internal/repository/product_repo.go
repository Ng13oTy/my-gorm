package repository

import (
	"ecommerce/internal/model"
	"ecommerce/pkg/dbutil"

	"gorm.io/gorm"
)

type ProductRepo struct {
	db *gorm.DB
}

func NewProductRepo(db *gorm.DB) *ProductRepo {
	return &ProductRepo{db: db}
}

func (r *ProductRepo) FindByID(id uint) (*model.Product, error) {
	var product model.Product
	if err := r.db.First(&product, id).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

// FindByIDsForUpdate 加锁批量查询，用于事务中防止并发超卖
func (r *ProductRepo) FindByIDsForUpdate(tx *gorm.DB, ids []uint) ([]model.Product, error) {
	var products []model.Product
	if err := dbutil.WithUpdateLock(tx).Where("id IN ?", ids).Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

func (r *ProductRepo) DeductStock(tx *gorm.DB, productID uint, quantity int) error {
	return tx.Model(&model.Product{}).
		Where("id = ?", productID).
		UpdateColumn("stock", gorm.Expr("stock - ?", quantity)).Error
}

func (r *ProductRepo) FindAll() ([]model.Product, error) {
	var products []model.Product
	if err := r.db.Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

func (r *ProductRepo) Create(product *model.Product) error {
	return r.db.Create(product).Error
}

func (r *ProductRepo) Update(product *model.Product) error {
	return r.db.Save(product).Error
}

func (r *ProductRepo) Delete(id uint) error {
	return r.db.Delete(&model.Product{}, id).Error
}
