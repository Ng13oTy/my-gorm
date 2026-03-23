package handler

import (
	"net/http"
	"strconv"

	"ecommerce/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProductHandler struct {
	db *gorm.DB
}

func NewProductHandler(db *gorm.DB) *ProductHandler {
	return &ProductHandler{db: db}
}

type productReq struct {
	Name  string `json:"name" binding:"required"`
	SKU   string `json:"sku" binding:"required"`
	Price int64  `json:"price" binding:"required,min=1"`
	Stock int    `json:"stock" binding:"min=0"`
}

// List 获取所有产品列表
//
//	@Summary		产品列表
//	@Tags			产品
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{array}		model.Product
//	@Failure		500	{object}	map[string]string
//	@Router			/api/products [get]
func (h *ProductHandler) List(c *gin.Context) {
	var products []model.Product
	if err := h.db.Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, products)
}

// Get 获取单个产品详情
//
//	@Summary		产品详情
//	@Tags			产品
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"产品ID"
//	@Success		200	{object}	model.Product
//	@Failure		404	{object}	map[string]string
//	@Router			/api/products/{id} [get]
func (h *ProductHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var product model.Product
	if err := h.db.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}
	c.JSON(http.StatusOK, product)
}

// Create 创建新产品
//
//	@Summary		创建产品
//	@Tags			产品
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		productReq		true	"产品信息（price单位为分）"
//	@Success		201		{object}	model.Product
//	@Failure		400		{object}	map[string]string
//	@Router			/api/products [post]
func (h *ProductHandler) Create(c *gin.Context) {
	var req productReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product := model.Product{
		Name:  req.Name,
		SKU:   req.SKU,
		Price: req.Price,
		Stock: req.Stock,
	}
	if err := h.db.Create(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, product)
}

// Update 更新产品信息
//
//	@Summary		更新产品
//	@Tags			产品
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int			true	"产品ID"
//	@Param			body	body		productReq	true	"产品信息"
//	@Success		200		{object}	model.Product
//	@Failure		404		{object}	map[string]string
//	@Router			/api/products/{id} [put]
func (h *ProductHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var product model.Product
	if err := h.db.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	var req productReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.db.Model(&product).Updates(model.Product{
		Name:  req.Name,
		SKU:   req.SKU,
		Price: req.Price,
		Stock: req.Stock,
	})
	c.JSON(http.StatusOK, product)
}

// Delete 删除产品
//
//	@Summary		删除产品
//	@Tags			产品
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"产品ID"
//	@Success		200	{object}	map[string]string
//	@Failure		500	{object}	map[string]string
//	@Router			/api/products/{id} [delete]
func (h *ProductHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.db.Delete(&model.Product{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
