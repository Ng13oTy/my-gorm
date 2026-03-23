package test

import (
	"testing"

	"ecommerce/pkg/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestDBConnection(t *testing.T) {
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

	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("ping db failed: %v", err)
	}

	t.Log("database connection OK")
}
