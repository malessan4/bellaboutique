package routes

import (
	"time"

	"bellaboutique/config"
	"bellaboutique/handlers"
	"bellaboutique/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Setup(db *gorm.DB, cfg *config.Config) *gin.Engine {
	r := gin.Default()
	r.MaxMultipartMemory = 8 << 20

	isProd := cfg.Env == "production"
	r.Use(middleware.SecurityHeaders(isProd))

	allowedOrigins := []string{cfg.FrontendURL, "http://localhost:5173", "http://localhost:3000"}
	if isProd {
		allowedOrigins = []string{cfg.FrontendURL}
	}

	r.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	productH := handlers.NewProductHandler(db, cfg)
	categoryH := handlers.NewCategoryHandler(db)
	orderH := handlers.NewOrderHandler(db, cfg)
	authH := handlers.NewAuthHandler(db, cfg)
	paymentH := handlers.NewPaymentHandler(db, cfg)

	// Servir imagenes de forma estatica
	r.Static("/uploads", "./uploads")

	api := r.Group("/api")
	api.Use(middleware.RateLimiter(120, time.Minute))
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok", "shop": "Bella Boutique", "demo_mode": cfg.DemoMode})
		})

		api.GET("/config/public", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"demo_mode":         cfg.DemoMode,
				"free_shipping_min": 30000,
				"shipping_cost":     2500,
			})
		})

		api.GET("/categories", categoryH.GetAll)
		api.GET("/categories/:slug", categoryH.GetBySlug)

		api.GET("/products", productH.GetAll)
		api.GET("/products/featured", productH.GetFeatured)
		api.GET("/products/:slug", productH.GetBySlug)

		api.POST("/orders", middleware.RateLimiter(20, time.Minute), orderH.Create)
		api.GET("/orders/:id", orderH.GetByID)

		api.POST("/payments/create", middleware.RateLimiter(20, time.Minute), paymentH.Create)
		api.POST("/payments/webhook", paymentH.Webhook)
		if cfg.DemoMode {
			api.POST("/payments/demo-simulate", middleware.RateLimiter(20, time.Minute), paymentH.DemoSimulate)
		}

		api.POST("/auth/login", middleware.RateLimiter(10, 5*time.Minute), authH.Login)

		admin := api.Group("/admin")
		admin.Use(middleware.AuthRequired(cfg.JWTSecret, db))
		{
			admin.GET("/me", authH.Me)
			admin.POST("/logout", authH.Logout)
			admin.POST("/change-password", authH.ChangePassword)
			admin.GET("/login-logs", authH.GetLoginLogs)

			admin.POST("/upload", productH.UploadImage)
			admin.POST("/products", productH.Create)
			admin.PUT("/products/:id", productH.Update)
			admin.DELETE("/products/:id", productH.Delete)
			admin.GET("/orders", orderH.GetAll)
			admin.PUT("/orders/:id", orderH.Update)
			admin.GET("/stats", orderH.GetStats)
		}
	}
	return r
}
