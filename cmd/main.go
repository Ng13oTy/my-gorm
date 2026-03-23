// @title			Ecommerce API
// @version		1.0
// @description	电商系统接口文档
// @host			localhost:8080
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				格式: Bearer <token>
package main

import (
	"log"

	_ "ecommerce/docs"
	"ecommerce/internal/handler"
	"ecommerce/internal/middleware"
	"ecommerce/internal/model"
	"ecommerce/internal/repository"
	"ecommerce/internal/service"
	"ecommerce/pkg/config"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	db  *gorm.DB
	cfg *config.Config
)

func init() {
	var err error

	// 1. 加载配置
	cfg, err = config.Load("config.yaml")
	if err != nil {
		log.Fatalf("load config error: %v", err)
	}

	// 2. 连接数据库
	db, err = gorm.Open(mysql.Open(cfg.DB.DSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("connect db error: %v", err)
	}

	// 3. 自动建表
	if err = db.AutoMigrate(
		&model.User{},
		&model.Product{},
		&model.Order{},
		&model.OrderItem{},
	); err != nil {
		log.Fatalf("auto migrate error: %v", err)
	}

	log.Println("database connected and migrated")
}

func main() {
	// 依赖组装
	userRepo := repository.NewUserRepo(db)
	orderRepo := repository.NewOrderRepo(db)
	productRepo := repository.NewProductRepo(db)
	authSvc := service.NewAuthService(userRepo, cfg.JWT.Secret, cfg.JWT.Expire)
	orderSvc := service.NewOrderService(orderRepo, productRepo)
	authHandler := handler.NewAuthHandler(authSvc)
	productHandler := handler.NewProductHandler(db)
	orderHandler := handler.NewOrderHandler(orderSvc)

	// 路由注册
	r := gin.Default()

	// Swagger 文档
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 公开路由（无需 JWT）
	r.POST("/api/register", authHandler.Register)
	r.POST("/api/login", authHandler.Login)

	// 需要 JWT 的路由
	auth := r.Group("/api", middleware.JWTAuth(cfg.JWT.Secret))
	{
		auth.GET("/products", productHandler.List)
		auth.GET("/products/:id", productHandler.Get)
		auth.POST("/products", productHandler.Create)
		auth.PUT("/products/:id", productHandler.Update)
		auth.DELETE("/products/:id", productHandler.Delete)
		auth.POST("/orders", orderHandler.CreateOrder)
		auth.POST("/orders/pay", orderHandler.PayOrder)
	}

	// 启动服务
	log.Println("server running on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("run server error: %v", err)
	}
}
