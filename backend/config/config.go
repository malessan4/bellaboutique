package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL         string
	JWTSecret           string
	MPAccessToken       string
	MPPublicKey         string
	MPWebhookSecret     string
	FrontendURL         string
	BackendURL          string
	Port                string
	AdminEmail          string
	AdminPassword       string
	Env                 string
	DemoMode            bool
	CloudinaryCloudName string
	CloudinaryAPIKey    string
	CloudinaryAPISecret string
	CloudinaryFolder    string
}

func (c *Config) HasCloudinary() bool {
	return c.CloudinaryCloudName != "" && c.CloudinaryAPIKey != "" && c.CloudinaryAPISecret != ""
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
	if adminPwd == "" {
		log.Fatal("ADMIN_PASSWORD es obligatorio")
	}

	if env == "production" {
		if len(jwtSecret) < 32 {
			log.Fatal("En produccion JWT_SECRET debe tener al menos 32 caracteres")
		}
		if len(adminPwd) < 10 {
			log.Fatal("En produccion ADMIN_PASSWORD debe tener al menos 10 caracteres")
		}
	} else {
		if len(jwtSecret) < 32 {
			log.Println("ADVERTENCIA: JWT_SECRET tiene menos de 32 caracteres; usá una clave larga en produccion")
		}
		if len(adminPwd) < 10 {
			log.Println("ADVERTENCIA: ADMIN_PASSWORD tiene menos de 10 caracteres; usá una contraseña fuerte en produccion")
		}
	}

	cfg := &Config{
		DatabaseURL:         dbURL,
		JWTSecret:           jwtSecret,
		MPAccessToken:       os.Getenv("MP_ACCESS_TOKEN"),
		MPPublicKey:         os.Getenv("MP_PUBLIC_KEY"),
		MPWebhookSecret:     os.Getenv("MP_WEBHOOK_SECRET"),
		FrontendURL:         getEnv("FRONTEND_URL", "http://localhost:5173"),
		BackendURL:          getEnv("BACKEND_URL", "http://localhost:"+port),
		Port:                port,
		AdminEmail:          getEnv("ADMIN_EMAIL", "admin@bellaboutique.com"),
		AdminPassword:       adminPwd,
		Env:                 env,
		DemoMode:            strings.EqualFold(os.Getenv("DEMO_MODE"), "true"),
		CloudinaryCloudName: strings.TrimSpace(os.Getenv("CLOUDINARY_CLOUD_NAME")),
		CloudinaryAPIKey:    strings.TrimSpace(os.Getenv("CLOUDINARY_API_KEY")),
		CloudinaryAPISecret: strings.TrimSpace(os.Getenv("CLOUDINARY_API_SECRET")),
		CloudinaryFolder:    getEnv("CLOUDINARY_FOLDER", "bellaboutique/products"),
	}
	if env == "production" && !cfg.HasCloudinary() {
		log.Println("ADVERTENCIA: Cloudinary no configurado en produccion; las imagenes en ./uploads son efimeras")
	}
	return cfg
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
