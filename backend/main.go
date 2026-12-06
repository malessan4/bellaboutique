package main

import (
	"log"

	"bellaboutique/config"
	"bellaboutique/database"
	"bellaboutique/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	db := database.Connect(cfg.DatabaseURL)
	database.AutoMigrate(db)
	database.Seed(db, cfg)
	if cfg.DemoMode {
		database.SeedDemoOrders(db)
	}

	r := routes.Setup(db, cfg)
	log.Printf("Bella Boutique API iniciado en puerto %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal("Error al iniciar servidor:", err)
	}
}
