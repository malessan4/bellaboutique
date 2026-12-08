package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode"

	"bellaboutique/config"
	"bellaboutique/middleware"
	"bellaboutique/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	adminTokenTTL          = 2 * time.Hour
	maxFailedLoginAttempts = 5
	accountLockDuration    = 15 * time.Minute
)

var dummyBcryptHash []byte

func init() {
	hash, err := bcrypt.GenerateFromPassword([]byte("dummy-constant-time-check"), bcrypt.DefaultCost)
	if err == nil {
		dummyBcryptHash = hash
	}
}

type AuthHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewAuthHandler(db *gorm.DB, cfg *config.Config) *AuthHandler {
	return &AuthHandler{db: db, cfg: cfg}
}

// ValidatePasswordStrength enforces a strong admin password policy.
func ValidatePasswordStrength(pwd string) error {
	if len(pwd) < 10 {
		return fmt.Errorf("la contraseña debe tener al menos 10 caracteres")
	}
	var hasUpper, hasLower, hasDigit bool
	for _, r := range pwd {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		}
	}
	if !hasUpper || !hasLower || !hasDigit {
		return fmt.Errorf("la contraseña debe incluir al menos una mayúscula, una minúscula y un número")
	}
	return nil
}

func (h *AuthHandler) issueAdminCookie(c *gin.Context, user *models.User) error {
	tv := user.TokenVersion
	if tv == 0 {
		tv = 1
	}
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"name":    user.Name,
		"role":    user.Role,
		"tv":      tv,
		"exp":     time.Now().Add(adminTokenTTL).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString([]byte(h.cfg.JWTSecret))
	if err != nil {
		return err
	}

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     middleware.AdminCookieName,
		Value:    tokenStr,
		Path:     "/",
		MaxAge:   int(adminTokenTTL.Seconds()),
		HttpOnly: true,
		Secure:   h.cfg.Env == "production",
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func (h *AuthHandler) clearAdminCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     middleware.AdminCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cfg.Env == "production",
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *AuthHandler) recordLoginLog(c *gin.Context, email, status, reason string) {
	if h.db == nil {
		return
	}
	ua := c.GetHeader("User-Agent")
	if len(ua) > 200 {
		ua = ua[:200]
	}
	entry := models.LoginLog{
		Email:     email,
		IP:        c.ClientIP(),
		UserAgent: ua,
		Status:    status,
		Reason:    reason,
	}
	_ = h.db.Create(&entry).Error
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email y contraseña son requeridos"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	var user models.User
	if err := h.db.Where("LOWER(email) = ? AND role = ?", email, "admin").First(&user).Error; err != nil || !user.IsActive {
		if len(dummyBcryptHash) > 0 {
			_ = bcrypt.CompareHashAndPassword(dummyBcryptHash, []byte(req.Password))
		}
		h.recordLoginLog(c, email, "failed", "invalid_credentials")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciales invalidas"})
		return
	}

	if user.LockedUntil != nil && time.Now().Before(*user.LockedUntil) {
		h.recordLoginLog(c, email, "locked", "account_locked")
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error": "Cuenta bloqueada temporalmente por demasiados intentos fallidos. Intentá nuevamente en unos minutos.",
		})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		attempts := user.FailedLoginAttempts + 1
		if attempts >= maxFailedLoginAttempts {
			lockedUntil := time.Now().Add(accountLockDuration)
			_ = h.db.Model(&user).Updates(map[string]interface{}{
				"failed_login_attempts": 0,
				"locked_until":          &lockedUntil,
			}).Error
			h.recordLoginLog(c, email, "locked", "max_attempts_reached")
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Cuenta bloqueada temporalmente por demasiados intentos fallidos. Intentá nuevamente en 15 minutos.",
			})
			return
		}

		_ = h.db.Model(&user).Updates(map[string]interface{}{
			"failed_login_attempts": attempts,
		}).Error
		h.recordLoginLog(c, email, "failed", "wrong_password")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciales invalidas"})
		return
	}

	if user.TokenVersion == 0 {
		user.TokenVersion = 1
	}
	if err := h.db.Model(&user).Updates(map[string]interface{}{
		"token_version":         user.TokenVersion,
		"failed_login_attempts": 0,
		"locked_until":          nil,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar sesión"})
		return
	}

	if err := h.issueAdminCookie(c, &user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar sesión"})
		return
	}

	h.recordLoginLog(c, email, "success", "ok")
	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":    user.ID,
			"email": user.Email,
			"name":  user.Name,
			"role":  user.Role,
		},
	})
}

func (h *AuthHandler) Me(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":    c.GetUint("user_id"),
			"email": c.GetString("email"),
			"name":  c.GetString("name"),
			"role":  c.GetString("role"),
		},
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	uid := c.GetUint("user_id")
	if h.db != nil && uid > 0 {
		_ = h.db.Model(&models.User{}).Where("id = ?", uid).
			Update("token_version", gorm.Expr("COALESCE(token_version, 1) + 1")).Error
	}
	h.clearAdminCookie(c)
	c.JSON(http.StatusOK, gin.H{"message": "Sesion cerrada"})
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req struct {
		CurrentPassword string `json:"current_password" binding:"required"`
		NewPassword     string `json:"new_password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Completá la contraseña actual y la nueva"})
		return
	}
	if req.NewPassword == req.CurrentPassword {
		c.JSON(http.StatusBadRequest, gin.H{"error": "La nueva contraseña debe ser distinta a la actual"})
		return
	}
	if err := ValidatePasswordStrength(req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	uid := c.GetUint("user_id")
	var user models.User
	if err := h.db.First(&user, uid).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no encontrado"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.CurrentPassword)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "La contraseña actual es incorrecta"})
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al procesar la nueva contraseña"})
		return
	}

	newTV := user.TokenVersion + 1
	if user.TokenVersion == 0 {
		newTV = 2
	}

	if err := h.db.Model(&user).Updates(map[string]interface{}{
		"password":              string(hashed),
		"token_version":         newTV,
		"failed_login_attempts": 0,
		"locked_until":          nil,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar la nueva contraseña"})
		return
	}

	user.TokenVersion = newTV
	if err := h.issueAdminCookie(c, &user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Contraseña actualizada, pero error al renovar sesión"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Contraseña actualizada. Todas las demás sesiones fueron cerradas."})
}

func (h *AuthHandler) GetLoginLogs(c *gin.Context) {
	var logs []models.LoginLog
	if err := h.db.Order("created_at DESC").Limit(30).Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener historial"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"logs": logs})
}
