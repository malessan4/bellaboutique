package handlers

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"bellaboutique/config"
	"bellaboutique/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type OrderHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewOrderHandler(db *gorm.DB, cfg *config.Config) *OrderHandler {
	return &OrderHandler{db: db, cfg: cfg}
}

type clientOrderError struct {
	msg string
}

func (e clientOrderError) Error() string { return e.msg }

func generatePublicToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

var allowedOrderStatuses = map[string]bool{
	"pending":   true,
	"paid":      true,
	"shipped":   true,
	"cancelled": true,
}

func (h *OrderHandler) Create(c *gin.Context) {
	var req struct {
		CustomerName    string `json:"customer_name" binding:"required"`
		CustomerEmail   string `json:"customer_email" binding:"required,email"`
		CustomerPhone   string `json:"customer_phone"`
		ShippingAddress string `json:"shipping_address" binding:"required"`
		City            string `json:"city" binding:"required"`
		Province        string `json:"province" binding:"required"`
		PostalCode      string `json:"postal_code"`
		Notes           string `json:"notes"`
		Items           []struct {
			ProductID uint   `json:"product_id" binding:"required"`
			Size      string `json:"size"`
			Color     string `json:"color"`
			Quantity  int    `json:"quantity" binding:"required,min=1,max=50"`
		} `json:"items" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := generatePublicToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar token de orden"})
		return
	}

	var createdOrder models.Order
	err = h.db.Transaction(func(tx *gorm.DB) error {
		var orderItems []models.OrderItem
		var subtotal float64

		for _, ir := range req.Items {
			var product models.Product
			if err := tx.First(&product, ir.ProductID).Error; err != nil {
				return clientOrderError{msg: fmt.Sprintf("Producto %d no encontrado", ir.ProductID)}
			}
			if product.Stock < ir.Quantity {
				return clientOrderError{msg: fmt.Sprintf("Stock insuficiente para %s (disponible: %d)", product.Name, product.Stock)}
			}

			price := product.Price
			if product.SalePrice != nil && *product.SalePrice > 0 && *product.SalePrice < product.Price {
				price = *product.SalePrice
			}
			sub := price * float64(ir.Quantity)
			subtotal += sub
			orderItems = append(orderItems, models.OrderItem{
				ProductID:   ir.ProductID,
				ProductName: product.Name,
				Size:        ir.Size,
				Color:       ir.Color,
				Price:       price,
				Quantity:    ir.Quantity,
				Subtotal:    sub,
			})
		}

		shipping := 2500.0
		if subtotal >= 30000 {
			shipping = 0
		}

		createdOrder = models.Order{
			CustomerName:    req.CustomerName,
			CustomerEmail:   req.CustomerEmail,
			CustomerPhone:   req.CustomerPhone,
			ShippingAddress: req.ShippingAddress,
			City:            req.City,
			Province:        req.Province,
			PostalCode:      req.PostalCode,
			Subtotal:        subtotal,
			ShippingCost:    shipping,
			Total:           subtotal + shipping,
			Notes:           req.Notes,
			Status:          "pending",
			PublicToken:     token,
		}
		if err := tx.Create(&createdOrder).Error; err != nil {
			return err
		}
		for i := range orderItems {
			orderItems[i].OrderID = createdOrder.ID
		}
		if err := tx.CreateInBatches(&orderItems, 20).Error; err != nil {
			return err
		}
		createdOrder.Items = orderItems
		return nil
	})

	if err != nil {
		var clientErr clientOrderError
		if errors.As(err, &clientErr) {
			c.JSON(http.StatusBadRequest, gin.H{"error": clientErr.msg})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear la orden"})
		return
	}

	c.JSON(http.StatusCreated, createdOrder)
}

type orderItemPublicResponse struct {
	ID          uint    `json:"ID"`
	ProductID   uint    `json:"product_id"`
	ProductName string  `json:"product_name"`
	Size        string  `json:"size"`
	Color       string  `json:"color"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
	Subtotal    float64 `json:"subtotal"`
}

type orderPublicResponse struct {
	ID           uint                      `json:"ID"`
	Status       string                    `json:"status"`
	Subtotal     float64                   `json:"subtotal"`
	ShippingCost float64                   `json:"shipping_cost"`
	Total        float64                   `json:"total"`
	CreatedAt    time.Time                 `json:"created_at"`
	Items        []orderItemPublicResponse `json:"items"`
}

func (h *OrderHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Orden no encontrada"})
		return
	}
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "Orden no encontrada"})
		return
	}

	var order models.Order
	if h.db.Preload("Items").First(&order, id).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Orden no encontrada"})
		return
	}
	if order.PublicToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(order.PublicToken)) != 1 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Orden no encontrada"})
		return
	}

	items := make([]orderItemPublicResponse, 0, len(order.Items))
	for _, it := range order.Items {
		items = append(items, orderItemPublicResponse{
			ID:          it.ID,
			ProductID:   it.ProductID,
			ProductName: it.ProductName,
			Size:        it.Size,
			Color:       it.Color,
			Price:       it.Price,
			Quantity:    it.Quantity,
			Subtotal:    it.Subtotal,
		})
	}

	c.JSON(http.StatusOK, orderPublicResponse{
		ID:           order.ID,
		Status:       order.Status,
		Subtotal:     order.Subtotal,
		ShippingCost: order.ShippingCost,
		Total:        order.Total,
		CreatedAt:    order.CreatedAt,
		Items:        items,
	})
}

func (h *OrderHandler) GetAll(c *gin.Context) {
	var orders []models.Order
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	query := h.db.Model(&models.Order{})
	if status := c.Query("status"); status != "" {
		if !allowedOrderStatuses[status] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Estado de orden invalido"})
			return
		}
		query = query.Where("status = ?", status)
	}

	offset := (page - 1) * limit
	var total int64
	query.Count(&total)
	query.Preload("Items").Order("created_at DESC").Limit(limit).Offset(offset).Find(&orders)

	pages := (total + int64(limit) - 1) / int64(limit)
	c.JSON(http.StatusOK, gin.H{
		"orders": orders,
		"total":  total,
		"page":   page,
		"limit":  limit,
		"pages":  pages,
	})
}

func (h *OrderHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Orden no encontrada"})
		return
	}
	var order models.Order
	if h.db.First(&order, id).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Orden no encontrada"})
		return
	}

	var upd struct {
		Status string  `json:"status"`
		Notes  *string `json:"notes"`
	}
	if err := c.ShouldBindJSON(&upd); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if upd.Status != "" && !allowedOrderStatuses[upd.Status] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Estado de orden invalido"})
		return
	}

	updates := map[string]interface{}{}
	if upd.Status != "" {
		updates["status"] = upd.Status
	}
	if upd.Notes != nil {
		updates["notes"] = *upd.Notes
	}

	if len(updates) > 0 {
		if err := h.db.Model(&order).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar la orden"})
			return
		}
		h.db.Preload("Items").First(&order, id)
	}

	c.JSON(http.StatusOK, order)
}

func (h *OrderHandler) GetStats(c *gin.Context) {
	var totalOrders, pendingOrders int64
	var totalRevenue float64
	h.db.Model(&models.Order{}).Count(&totalOrders)
	h.db.Model(&models.Order{}).Where("status = ?", "paid").Select("COALESCE(SUM(total),0)").Scan(&totalRevenue)
	h.db.Model(&models.Order{}).Where("status = ?", "pending").Count(&pendingOrders)
	var recent []models.Order
	h.db.Preload("Items").Order("created_at DESC").Limit(5).Find(&recent)
	c.JSON(http.StatusOK, gin.H{
		"total_orders":   totalOrders,
		"total_revenue":  totalRevenue,
		"pending_orders": pendingOrders,
		"recent_orders":  recent,
	})
}
