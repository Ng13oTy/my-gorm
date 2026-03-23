package service

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"ecommerce/internal/model"
	"ecommerce/internal/repository"

	"gorm.io/gorm"
)

var (
	ErrNoItems          = errors.New("order must contain at least one item")
	ErrOutOfStock       = errors.New("product stock is insufficient")
	ErrOrderAlreadyPaid = errors.New("order already paid")
)

type OrderItemInput struct {
	ProductID uint
	Quantity  int
}

type OrderService struct {
	orderRepo   *repository.OrderRepo
	productRepo *repository.ProductRepo
}

func NewOrderService(orderRepo *repository.OrderRepo, productRepo *repository.ProductRepo) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
	}
}

func generateOrderNo() string {
	return fmt.Sprintf("ORD-%s-%04d", time.Now().Format("20060102"), rand.Intn(10000))
}

func (s *OrderService) CreateOrder(userID uint, inputs []OrderItemInput) (*model.Order, error) {
	if len(inputs) == 0 {
		return nil, ErrNoItems
	}

	productIDs := make([]uint, len(inputs))
	for i, input := range inputs {
		productIDs[i] = input.ProductID
	}

	var order model.Order

	err := s.orderRepo.DB().Transaction(func(tx *gorm.DB) error {
		// 1. 加锁批量查商品，防止并发超卖
		products, err := s.productRepo.FindByIDsForUpdate(tx, productIDs)
		if err != nil {
			return fmt.Errorf("load products: %w", err)
		}

		// 2. 建立 id -> product 映射
		productMap := make(map[uint]*model.Product, len(products))
		for i := range products {
			productMap[products[i].ID] = &products[i]
		}

		// 3. 校验库存 + 扣减 + 构建订单明细
		var totalAmount int64
		orderItems := make([]model.OrderItem, 0, len(inputs))

		for _, input := range inputs {
			p, ok := productMap[input.ProductID]
			if !ok {
				return fmt.Errorf("product %d not found", input.ProductID)
			}
			if p.Stock < input.Quantity {
				return fmt.Errorf("%w: %s", ErrOutOfStock, p.Name)
			}

			if err := s.productRepo.DeductStock(tx, p.ID, input.Quantity); err != nil {
				return fmt.Errorf("deduct stock: %w", err)
			}

			orderItems = append(orderItems, model.OrderItem{
				ProductID: p.ID,
				Quantity:  input.Quantity,
				UnitPrice: p.Price,
			})
			totalAmount += p.Price * int64(input.Quantity)
		}

		// 4. 写入订单
		order = model.Order{
			UserID:      userID,
			OrderNo:     generateOrderNo(),
			TotalAmount: totalAmount,
			Status:      "PENDING",
			Items:       orderItems,
		}
		return s.orderRepo.Create(tx, &order)
	})

	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (s *OrderService) PayOrder(orderID uint) error {
	return s.orderRepo.DB().Transaction(func(tx *gorm.DB) error {
		// 1. 加锁查订单，防止重复支付
		order, err := s.orderRepo.FindByIDForUpdate(tx, orderID)
		if err != nil {
			return fmt.Errorf("load order: %w", err)
		}

		// 2. 业务校验
		if order.Status == "PAID" {
			return ErrOrderAlreadyPaid
		}

		// 3. 更新状态
		now := time.Now()
		return s.orderRepo.UpdateStatus(tx, order, "PAID", &now)
	})
}
