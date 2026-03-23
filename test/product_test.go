package test

import (
	"testing"

	"ecommerce/internal/model"
	"ecommerce/pkg/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestCreateProducts(t *testing.T) {
	cfg, err := config.Load("../config.yaml")
	if err != nil {
		t.Fatalf("load config failed: %v", err)
	}

	db, err := gorm.Open(mysql.Open(cfg.DB.DSN), &gorm.Config{})
	if err != nil {
		t.Fatalf("connect db failed: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get sql.DB failed: %v", err)
	}
	defer sqlDB.Close()

	if err := db.AutoMigrate(&model.Product{}); err != nil {
		t.Fatalf("auto migrate failed: %v", err)
	}

	products := []model.Product{
		{Name: "iPhone 15", SKU: "APPLE-IP15-001", Price: 599900, Stock: 100},
		{Name: "MacBook Pro", SKU: "APPLE-MBP-001", Price: 1299900, Stock: 50},
		{Name: "AirPods Pro", SKU: "APPLE-APP-001", Price: 24900, Stock: 200},
		{Name: "iPad Air", SKU: "APPLE-IPA-001", Price: 59900, Stock: 80},
		{Name: "Apple Watch", SKU: "APPLE-AW-001", Price: 39900, Stock: 120},
	}

	result := db.Create(&products)
	if result.Error != nil {
		t.Fatalf("create products failed: %v", result.Error)
	}

	t.Logf("created %d products:", result.RowsAffected)
	for _, p := range products {
		t.Logf("  [%d] %s (SKU: %s, Price: %d, Stock: %d)", p.ID, p.Name, p.SKU, p.Price, p.Stock)
	}

	// 验证：从数据库查回
	var count int64
	db.Model(&model.Product{}).Count(&count)
	t.Logf("total products in db: %d", count)

}
