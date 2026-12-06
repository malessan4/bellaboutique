package handlers

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"

	"bellaboutique/config"
	"bellaboutique/models"
	"bellaboutique/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PaymentHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewPaymentHandler(db *gorm.DB, cfg *config.Config) *PaymentHandler {
	return &PaymentHandler{db: db, cfg: cfg}
}

func (h *PaymentHandler) Create(c *gin.Context) {
	var req struct {
		OrderID     uint   `json:"order_id" binding:"required"`
		PublicToken string `json:"public_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var order models.Order
	if h.db.Preload("Items").First(&order, req.OrderID).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Orden no encontrada"})
		return
	}
	if order.PublicToken == "" || subtle.ConstantTimeCompare([]byte(req.PublicToken), []byte(order.PublicToken)) != 1 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Orden no encontrada"})
		return
	}
	if order.Status != "pending" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "La orden ya no está pendiente de pago"})
		return
	}

	pref, err := services.CreateMPPreference(&order, order.Items, h.cfg.MPAccessToken, h.cfg.FrontendURL, h.cfg.BackendURL)
	if err != nil {
		log.Println("ERROR MercadoPago CreateMPPreference:", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo iniciar el pago con MercadoPago"})
		return
	}
	if err := h.db.Model(&order).Update("mp_preference_id", pref.ID).Error; err != nil {
		log.Println("ERROR al guardar mp_preference_id:", err.Error())
	}

	c.JSON(http.StatusOK, gin.H{
		"preference_id":      pref.ID,
		"init_point":         pref.InitPoint,
		"sandbox_init_point": pref.SandboxInitPoint,
	})
}

func (h *PaymentHandler) Webhook(c *gin.Context) {
	var payload struct {
		Action string `json:"action"`
		Data   struct {
			ID string `json:"id"`
		} `json:"data"`
		Type string `json:"type"`
	}
	_ = c.ShouldBindJSON(&payload)

	dataID := payload.Data.ID
	if dataID == "" {
		dataID = c.Query("data.id")
	}
	eventType := payload.Type
	if eventType == "" {
		eventType = c.Query("type")
	}
	if eventType == "" {
		eventType = c.Query("topic")
	}

	if h.cfg.MPWebhookSecret != "" {
		if !services.VerifyMPWebhookSignature(
			c.GetHeader("x-signature"),
			c.GetHeader("x-request-id"),
			dataID,
			h.cfg.MPWebhookSecret,
		) {
			log.Println("ALERTA: firma de webhook MercadoPago invalida")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Firma invalida"})
			return
		}
	} else if h.cfg.Env == "production" && !h.cfg.DemoMode {
		log.Println("ERROR: MP_WEBHOOK_SECRET no configurado en produccion")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Webhook no configurado"})
		return
	} else if h.cfg.DemoMode {
		log.Println("AVISO DEMO: MP_WEBHOOK_SECRET no configurado; aceptando webhook en modo demo")
	}

	if eventType != "payment" {
		c.JSON(http.StatusOK, gin.H{"status": "ignored"})
		return
	}

	if dataID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "data.id requerido"})
		return
	}
	if _, err := strconv.ParseInt(dataID, 10, 64); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "data.id invalido"})
		return
	}

	mpPayment, err := services.GetMPPayment(dataID, h.cfg.MPAccessToken)
	if err != nil {
		log.Println("ERROR al consultar pago en MercadoPago:", err.Error())
		c.JSON(http.StatusBadGateway, gin.H{"error": "Error al validar pago"})
		return
	}

	orderID, err := strconv.Atoi(mpPayment.ExternalReference)
	if err != nil || orderID <= 0 {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
		return
	}

	err = h.db.Transaction(func(tx *gorm.DB) error {
		var order models.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, orderID).Error; err != nil {
			return err
		}

		status := map[string]string{
			"approved":  "paid",
			"rejected":  "cancelled",
			"cancelled": "cancelled",
		}[mpPayment.Status]
		if status == "" {
			status = "pending"
		}

		if status == "paid" {
			if mpPayment.CurrencyID != "ARS" || math.Abs(mpPayment.TransactionAmount-order.Total) > 0.01 {
				log.Printf("ALERTA SEGURIDAD: monto/moneda MP no coincide para orden %d (esperado %.2f ARS, recibido %.2f %s)",
					order.ID, order.Total, mpPayment.TransactionAmount, mpPayment.CurrencyID)
				return nil
			}
		}

		// No degradar una orden ya pagada o enviada de vuelta a pendiente
		if (order.Status == "paid" || order.Status == "shipped") && status == "pending" {
			return nil
		}

		updates := map[string]interface{}{
			"status":        status,
			"mp_payment_id": dataID,
		}

		if status == "paid" && !order.StockDeducted {
			var orderItems []models.OrderItem
			if err := tx.Where("order_id = ?", order.ID).Find(&orderItems).Error; err != nil {
				return err
			}
			for _, item := range orderItems {
				if err := tx.Exec(
					"UPDATE products SET stock = stock - ? WHERE id = ? AND stock >= ?",
					item.Quantity, item.ProductID, item.Quantity,
				).Error; err != nil {
					return err
				}
			}
			updates["stock_deducted"] = true
		}

		return tx.Model(&order).Updates(updates).Error
	})

	if err != nil {
		log.Println("ERROR procesando webhook de orden:", err.Error())
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

var errDemoOrderNotFound = errors.New("demo order not found")
var errDemoOrderAlreadyProcessed = errors.New("demo order already processed")

// DemoSimulate processes a simulated checkout outcome when DEMO_MODE is enabled.
func (h *PaymentHandler) DemoSimulate(c *gin.Context) {
	if !h.cfg.DemoMode {
		c.JSON(http.StatusNotFound, gin.H{"error": "Modo demo no habilitado"})
		return
	}

	var req struct {
		OrderID     uint   `json:"order_id" binding:"required"`
		PublicToken string `json:"public_token" binding:"required"`
		Outcome     string `json:"outcome" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	statusMap := map[string]string{
		"approved": "paid",
		"pending":  "pending",
		"rejected": "cancelled",
	}
	newStatus, ok := statusMap[req.Outcome]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Resultado de simulacion invalido"})
		return
	}

	err := h.db.Transaction(func(tx *gorm.DB) error {
		var order models.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, req.OrderID).Error; err != nil {
			return errDemoOrderNotFound
		}
		if order.PublicToken == "" || subtle.ConstantTimeCompare([]byte(req.PublicToken), []byte(order.PublicToken)) != 1 {
			return errDemoOrderNotFound
		}
		if order.Status != "pending" {
			return errDemoOrderAlreadyProcessed
		}

		updates := map[string]interface{}{
			"status":        newStatus,
			"mp_payment_id": fmt.Sprintf("DEMO-%d", order.ID),
		}

		if newStatus == "paid" && !order.StockDeducted {
			var orderItems []models.OrderItem
			if err := tx.Where("order_id = ?", order.ID).Find(&orderItems).Error; err != nil {
				return err
			}
			for _, item := range orderItems {
				if err := tx.Exec(
					"UPDATE products SET stock = stock - ? WHERE id = ? AND stock >= ?",
					item.Quantity, item.ProductID, item.Quantity,
				).Error; err != nil {
					return err
				}
			}
			updates["stock_deducted"] = true
		}

		return tx.Model(&order).Updates(updates).Error
	})

	if errors.Is(err, errDemoOrderNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Orden no encontrada"})
		return
	}
	if errors.Is(err, errDemoOrderAlreadyProcessed) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "La orden ya fue procesada"})
		return
	}
	if err != nil {
		log.Println("ERROR en DemoSimulate:", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al simular el pago"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   newStatus,
		"order_id": req.OrderID,
		"outcome":  req.Outcome,
	})
}
