package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"bellaboutique/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

const AdminCookieName = "bb_admin_session"

func AuthRequired(jwtSecret string, db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tokenStr string
		usedCookie := false

		if cookieVal, err := c.Cookie(AdminCookieName); err == nil && cookieVal != "" {
			tokenStr = cookieVal
			usedCookie = true
		} else {
			authHeader := c.GetHeader("Authorization")
			if authHeader == "" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Token requerido"})
				c.Abort()
				return
			}
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Formato de token invalido"})
				c.Abort()
				return
			}
			tokenStr = parts[1]
		}

		if usedCookie &&
			c.Request.Method != http.MethodGet &&
			c.Request.Method != http.MethodHead &&
			c.Request.Method != http.MethodOptions {
			if c.GetHeader("X-Requested-With") != "XMLHttpRequest" {
				c.JSON(http.StatusForbidden, gin.H{"error": "Solicitud rechazada (CSRF)"})
				c.Abort()
				return
			}
		}

		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("metodo de firma inesperado: %v", token.Header["alg"])
			}
			return []byte(jwtSecret), nil
		}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token invalido o expirado"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Claims invalidos"})
			c.Abort()
			return
		}
		role, ok := claims["role"].(string)
		if !ok || role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Acceso denegado"})
			c.Abort()
			return
		}

		userIDFloat, uidOk := claims["user_id"].(float64)
		tvFloat, tvOk := claims["tv"].(float64)

		if db != nil {
			if !uidOk || !tvOk {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Sesion invalida"})
				c.Abort()
				return
			}
			var user models.User
			if db.First(&user, uint(userIDFloat)).Error != nil || !user.IsActive || user.Role != "admin" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Sesion invalida"})
				c.Abort()
				return
			}
			currentTV := user.TokenVersion
			if currentTV == 0 {
				currentTV = 1
			}
			if uint(tvFloat) != currentTV {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Sesion expirada o revocada"})
				c.Abort()
				return
			}
		}

		c.Set("user_id", uint(userIDFloat))
		c.Set("email", claims["email"])
		c.Set("name", claims["name"])
		c.Set("role", role)
		c.Next()
	}
}
