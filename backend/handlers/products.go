package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"bellaboutique/config"
	"bellaboutique/models"
	"bellaboutique/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProductHandler struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewProductHandler(db *gorm.DB, cfg *config.Config) *ProductHandler {
	return &ProductHandler{db: db, cfg: cfg}
}

const maxUploadSize = 5 << 20 // 5 MB

var allowedImageMimes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

func (h *ProductHandler) UploadImage(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadSize+(1<<20))

	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No se recibio una imagen valida"})
		return
	}
	if file.Size <= 0 || file.Size > maxUploadSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "La imagen excede el limite permitido de 5 MB"})
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No se pudo leer el archivo"})
		return
	}
	defer src.Close()

	data, err := io.ReadAll(io.LimitReader(src, maxUploadSize+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No se pudo leer el archivo"})
		return
	}
	if len(data) == 0 || len(data) > maxUploadSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "La imagen excede el limite permitido de 5 MB"})
		return
	}

	sniffLen := len(data)
	if sniffLen > 512 {
		sniffLen = 512
	}
	mimeType := http.DetectContentType(data[:sniffLen])
	ext, ok := allowedImageMimes[mimeType]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Formato de imagen no permitido (solo JPG, PNG, WEBP o GIF)"})
		return
	}

	randBytes := make([]byte, 16)
	if _, err := rand.Read(randBytes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar nombre de archivo"})
		return
	}
	filename := hex.EncodeToString(randBytes) + ext

	if h.cfg.HasCloudinary() {
		secureURL, err := services.UploadToCloudinary(
			data,
			filename,
			h.cfg.CloudinaryCloudName,
			h.cfg.CloudinaryAPIKey,
			h.cfg.CloudinaryAPISecret,
			h.cfg.CloudinaryFolder,
		)
		if err != nil {
			log.Println("ERROR Cloudinary upload:", err.Error())
			c.JSON(http.StatusBadGateway, gin.H{"error": "Error al subir imagen a Cloudinary"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"url": secureURL, "storage": "cloudinary"})
		return
	}

	if err := os.MkdirAll("uploads", 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al preparar directorio de imagenes"})
		return
	}
	savePath := filepath.Join("uploads", filename)
	if err := os.WriteFile(savePath, data, 0644); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar imagen"})
		return
	}

	baseURL := strings.TrimRight(h.cfg.BackendURL, "/")
	url := fmt.Sprintf("%s/uploads/%s", baseURL, filename)
	c.JSON(http.StatusOK, gin.H{"url": url, "storage": "local"})
}

func (h *ProductHandler) GetAll(c *gin.Context) {
	var products []models.Product
	query := h.db.Preload("Category")

	if cat := c.Query("category"); cat != "" {
		var category models.Category
		if h.db.Where("slug = ?", cat).First(&category).Error == nil {
			query = query.Where("category_id = ?", category.ID)
		} else {
			query = query.Where("1 = 0")
		}
	}
	if feat := c.Query("featured"); feat == "true" {
		query = query.Where("featured = ?", true)
	}

	minP := c.Query("min_price")
	if minP == "" {
		minP = c.Query("min")
	}
	if minP != "" {
		if v, err := strconv.ParseFloat(minP, 64); err == nil {
			query = query.Where("COALESCE(sale_price, price) >= ?", v)
		}
	}

	maxP := c.Query("max_price")
	if maxP == "" {
		maxP = c.Query("max")
	}
	if maxP != "" {
		if v, err := strconv.ParseFloat(maxP, 64); err == nil {
			query = query.Where("COALESCE(sale_price, price) <= ?", v)
		}
	}

	if search := c.Query("search"); search != "" {
		query = query.Where("name ILIKE ? OR description ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	switch c.Query("sort") {
	case "price_asc":
		query = query.Order("COALESCE(sale_price, price) ASC")
	case "price_desc":
		query = query.Order("COALESCE(sale_price, price) DESC")
	case "name_asc":
		query = query.Order("name ASC")
	default:
		query = query.Order("featured DESC, created_at DESC")
	}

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
	offset := (page - 1) * limit

	var total int64
	query.Model(&models.Product{}).Count(&total)
	query.Limit(limit).Offset(offset).Find(&products)

	c.JSON(http.StatusOK, gin.H{
		"products": products,
		"total":    total,
		"page":     page,
		"limit":    limit,
		"pages":    (total + int64(limit) - 1) / int64(limit),
	})
}

func (h *ProductHandler) GetFeatured(c *gin.Context) {
	var products []models.Product
	h.db.Preload("Category").Where("featured = ?", true).Limit(8).Find(&products)
	c.JSON(http.StatusOK, products)
}

func (h *ProductHandler) GetBySlug(c *gin.Context) {
	var product models.Product
	if err := h.db.Preload("Category").Where("slug = ?", c.Param("slug")).First(&product).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Producto no encontrado"})
		return
	}
	c.JSON(http.StatusOK, product)
}

type productInput struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Price       float64           `json:"price"`
	SalePrice   *float64          `json:"sale_price"`
	Images      []string          `json:"images"`
	CategoryID  uint              `json:"category_id"`
	Sizes       []string          `json:"sizes"`
	Colors      []string          `json:"colors"`
	ColorImages map[string]string `json:"color_images"`
	Stock       int               `json:"stock"`
	Featured    bool              `json:"featured"`
	Tags        []string          `json:"tags"`
}

func (in *productInput) validate() error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return fmt.Errorf("el nombre del producto es obligatorio")
	}
	if in.Price <= 0 {
		return fmt.Errorf("el precio debe ser mayor a 0")
	}
	if in.SalePrice != nil {
		if *in.SalePrice <= 0 || *in.SalePrice >= in.Price {
			return fmt.Errorf("el precio de oferta debe ser mayor a 0 y menor al precio regular")
		}
	}
	if in.Stock < 0 {
		return fmt.Errorf("el stock no puede ser negativo")
	}
	if in.CategoryID == 0 {
		return fmt.Errorf("la categoria es obligatoria")
	}
	return nil
}

func (h *ProductHandler) Create(c *gin.Context) {
	var input productInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := input.validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product := models.Product{
		Name:        input.Name,
		Slug:        uniqueSlug(h.db, input.Name, 0),
		Description: input.Description,
		Price:       input.Price,
		SalePrice:   input.SalePrice,
		Images:      input.Images,
		CategoryID:  input.CategoryID,
		Sizes:       input.Sizes,
		Colors:      input.Colors,
		ColorImages: input.ColorImages,
		Stock:       input.Stock,
		Featured:    input.Featured,
		Tags:        input.Tags,
	}
	if err := h.db.Create(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear producto"})
		return
	}
	c.JSON(http.StatusCreated, product)
}

func (h *ProductHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Producto no encontrado"})
		return
	}
	var product models.Product
	if h.db.First(&product, id).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Producto no encontrado"})
		return
	}

	var input productInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := input.validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product.Name = input.Name
	product.Description = input.Description
	product.Price = input.Price
	product.SalePrice = input.SalePrice
	product.Images = input.Images
	product.CategoryID = input.CategoryID
	product.Sizes = input.Sizes
	product.Colors = input.Colors
	product.ColorImages = input.ColorImages
	product.Stock = input.Stock
	product.Featured = input.Featured
	product.Tags = input.Tags

	if err := h.db.Save(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar producto"})
		return
	}
	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Producto no encontrado"})
		return
	}

	var product models.Product
	if err := h.db.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Producto no encontrado"})
		return
	}

	res := h.db.Delete(&product)
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al eliminar"})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Producto no encontrado"})
		return
	}

	if h.cfg.HasCloudinary() && len(product.Images) > 0 {
		for _, imgURL := range product.Images {
			publicID := services.ExtractCloudinaryPublicID(imgURL, h.cfg.CloudinaryCloudName)
			if publicID == "" {
				continue
			}
			if err := services.DeleteFromCloudinary(
				publicID,
				h.cfg.CloudinaryCloudName,
				h.cfg.CloudinaryAPIKey,
				h.cfg.CloudinaryAPISecret,
			); err != nil {
				log.Printf("AVISO: no se pudo eliminar imagen %s de Cloudinary: %v", publicID, err)
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Producto eliminado"})
}

var (
	nonSlugCharsRe = regexp.MustCompile(`[^a-z0-9-]+`)
	multiHyphenRe  = regexp.MustCompile(`-+`)
)

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	replacer := strings.NewReplacer(
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u",
		"ñ", "n", "ü", "u", " ", "-", "_", "-",
	)
	s = replacer.Replace(s)
	s = nonSlugCharsRe.ReplaceAllString(s, "")
	s = multiHyphenRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "producto"
	}
	return s
}

func uniqueSlug(db *gorm.DB, name string, excludeID uint) string {
	base := slugify(name)
	candidate := base
	for i := 2; ; i++ {
		var count int64
		q := db.Unscoped().Model(&models.Product{}).Where("slug = ?", candidate)
		if excludeID > 0 {
			q = q.Where("id <> ?", excludeID)
		}
		q.Count(&count)
		if count == 0 {
			return candidate
		}
		candidate = fmt.Sprintf("%s-%d", base, i)
	}
}
