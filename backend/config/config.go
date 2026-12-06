package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL     string
	JWTSecret       string
	MPAccessToken   string
	MPPublicKey     string
	MPWebhookSecret string
	FrontendURL     string
	BackendURL      string
	Port            string
	AdminEmail      string
	AdminPassword   string
	Env             string
	DemoMode        bool
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("Archivo .env no encontrado, usando variables de sistema")
	}

	env := getEnv("APP_ENV", "development")
	port := getEnv("PORT", "8080")
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL es obligatorio")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET es obligatorio")
	}

	adminPwd := os.Getenv("ADMIN_PASSWORD")
	if env == "production" {
		if len(jwtSecret) < 32 || jwtSecret == "bella-boutique-secret-jwt-2024" {
			log.Fatal("En produccion JWT_SECRET debe tener al menos 32 caracteres y no usar el valor por defecto")
		}
		if adminPwd == "" || adminPwd == "Bella2024!" {
			log.Fatal("En produccion ADMIN_PASSWORD es obligatorio y no puede ser el valor por defecto")
		}
	} else {
		if len(jwtSecret) < 32 {
			log.Println("ADVERTENCIA: JWT_SECRET tiene menos de 32 caracteres; usá una clave larga en produccion")
		}
		if adminPwd == "" {
			adminPwd = "Bella2024!"
			log.Println("ADVERTENCIA: ADMIN_PASSWORD no configurado, usando password por defecto solo para desarrollo")
		}
	}

	return &Config{
		DatabaseURL:     dbURL,
		JWTSecret:       jwtSecret,
		MPAccessToken:   getEnv("MP_ACCESS_TOKEN", "TEST-placeholder"),
		MPPublicKey:     getEnv("MP_PUBLIC_KEY", "TEST-placeholder"),
		MPWebhookSecret: os.Getenv("MP_WEBHOOK_SECRET"),
		FrontendURL:     getEnv("FRONTEND_URL", "http://localhost:5173"),
		BackendURL:      getEnv("BACKEND_URL", "http://localhost:"+port),
		Port:            port,
		AdminEmail:      getEnv("ADMIN_EMAIL", "admin@bellaboutique.com"),
		AdminPassword:   adminPwd,
		Env:             env,
		DemoMode:        strings.EqualFold(os.Getenv("DEMO_MODE"), "true"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
