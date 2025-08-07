package models

import (
	"errors"
	"time"

	"product-crud/db"
	log "github.com/sirupsen/logrus"
	"github.com/jinzhu/gorm"
)

// Product represents a product in the system
type Product struct {
	ID          uint      `json:"id" gorm:"primary_key"`
	Name        string    `json:"name" gorm:"not null" validate:"required,min=2,max=100"`
	Description string    `json:"description" gorm:"type:text" validate:"max=500"`
	Price       float64   `json:"price" gorm:"not null" validate:"required,gt=0"`
	Stock       int       `json:"stock" gorm:"not null" validate:"gte=0"`
	CategoryID  uint      `json:"category_id" gorm:"not null" validate:"required"`
	Category    Category  `json:"category" gorm:"foreignkey:CategoryID"`
	Active      bool      `json:"active" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" sql:"index"`
}

// ProductSummary represents a summary of products for listings
type ProductSummary struct {
	ID           uint    `json:"id"`
	Name         string  `json:"name"`
	Price        float64 `json:"price"`
	Stock        int     `json:"stock"`
	CategoryName string  `json:"category_name"`
	Active       bool    `json:"active"`
	CreatedAt    time.Time `json:"created_at"`
}

// ProductFilter represents filters for product queries
type ProductFilter struct {
	CategoryID *uint   `json:"category_id,omitempty"`
	MinPrice   *float64 `json:"min_price,omitempty"`
	MaxPrice   *float64 `json:"max_price,omitempty"`
	Active     *bool   `json:"active,omitempty"`
	Search     string  `json:"search,omitempty"`
	Limit      int     `json:"limit,omitempty"`
	Offset     int     `json:"offset,omitempty"`
}

// Validation errors
var (
	ErrProductNotFound      = errors.New("product not found")
	ErrProductNameRequired  = errors.New("product name is required")
	ErrProductPriceInvalid  = errors.New("product price must be greater than 0")
	ErrProductCategoryRequired = errors.New("product category is required")
	ErrInsufficientStock   = errors.New("insufficient stock")
)

// GetProducts returns all products with optional filtering
func GetProducts(filter *ProductFilter) ([]ProductSummary, error) {
	var products []ProductSummary
	database := db.GetDB()
	
	query := database.Table("products").
		Select("products.id, products.name, products.price, products.stock, products.active, products.created_at, categories.name as category_name").
		Joins("LEFT JOIN categories ON products.category_id = categories.id").
		Where("products.deleted_at IS NULL")
	
	// Apply filters
	if filter != nil {
		if filter.CategoryID != nil {
			query = query.Where("products.category_id = ?", *filter.CategoryID)
		}
		if filter.MinPrice != nil {
			query = query.Where("products.price >= ?", *filter.MinPrice)
		}
		if filter.MaxPrice != nil {
			query = query.Where("products.price <= ?", *filter.MaxPrice)
		}
		if filter.Active != nil {
			query = query.Where("products.active = ?", *filter.Active)
		}
		if filter.Search != "" {
			query = query.Where("products.name LIKE ? OR products.description LIKE ?", 
				"%"+filter.Search+"%", "%"+filter.Search+"%")
		}
		if filter.Limit > 0 {
			query = query.Limit(filter.Limit)
		}
		if filter.Offset > 0 {
			query = query.Offset(filter.Offset)
		}
	}
	
	err := query.Order("products.created_at DESC").Find(&products).Error
	if err != nil {
		log.WithError(err).Error("Failed to get products")
		return nil, err
	}
	
	return products, nil
}

// GetProductByID returns a product by its ID
func GetProductByID(id uint) (*Product, error) {
	var product Product
	database := db.GetDB()
	
	err := database.Preload("Category").Where("id = ?", id).First(&product).Error
	if err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return nil, ErrProductNotFound
		}
		log.WithError(err).WithField("product_id", id).Error("Failed to get product by ID")
		return nil, err
	}
	
	return &product, nil
}

// CreateProduct creates a new product
func CreateProduct(product *Product) error {
	if err := validateProduct(product); err != nil {
		return err
	}
	
	database := db.GetDB()
	
	// Verify category exists
	var category Category
	if err := database.First(&category, product.CategoryID).Error; err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return errors.New("category not found")
		}
		return err
	}
	
	product.CreatedAt = time.Now()
	product.UpdatedAt = time.Now()
	
	err := database.Create(product).Error
	if err != nil {
		log.WithError(err).Error("Failed to create product")
		return err
	}
	
	log.WithField("product_id", product.ID).Info("Product created successfully")
	return nil
}

// UpdateProduct updates an existing product
func UpdateProduct(id uint, updates *Product) error {
	database := db.GetDB()
	
	// Check if product exists
	var existingProduct Product
	if err := database.First(&existingProduct, id).Error; err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return ErrProductNotFound
		}
		return err
	}
	
	// Validate updates
	if err := validateProduct(updates); err != nil {
		return err
	}
	
	// Verify category exists if category is being updated
	if updates.CategoryID != 0 {
		var category Category
		if err := database.First(&category, updates.CategoryID).Error; err != nil {
			if gorm.IsRecordNotFoundError(err) {
				return errors.New("category not found")
			}
			return err
		}
	}
	
	updates.UpdatedAt = time.Now()
	
	err := database.Model(&existingProduct).Updates(updates).Error
	if err != nil {
		log.WithError(err).WithField("product_id", id).Error("Failed to update product")
		return err
	}
	
	log.WithField("product_id", id).Info("Product updated successfully")
	return nil
}

// DeleteProduct soft deletes a product
func DeleteProduct(id uint) error {
	database := db.GetDB()
	
	var product Product
	if err := database.First(&product, id).Error; err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return ErrProductNotFound
		}
		return err
	}
	
	err := database.Delete(&product).Error
	if err != nil {
		log.WithError(err).WithField("product_id", id).Error("Failed to delete product")
		return err
	}
	
	log.WithField("product_id", id).Info("Product deleted successfully")
	return nil
}

// UpdateStock updates the stock of a product
func UpdateStock(id uint, quantity int) error {
	database := db.GetDB()
	
	var product Product
	if err := database.First(&product, id).Error; err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return ErrProductNotFound
		}
		return err
	}
	
	newStock := product.Stock + quantity
	if newStock < 0 {
		return ErrInsufficientStock
	}
	
	err := database.Model(&product).Updates(map[string]interface{}{
		"stock":      newStock,
		"updated_at": time.Now(),
	}).Error
	
	if err != nil {
		log.WithError(err).WithField("product_id", id).Error("Failed to update product stock")
		return err
	}
	
	log.WithFields(log.Fields{
		"product_id": id,
		"old_stock":  product.Stock,
		"new_stock":  newStock,
		"change":     quantity,
	}).Info("Product stock updated successfully")
	
	return nil
}

// validateProduct validates product data
func validateProduct(product *Product) error {
	if product.Name == "" {
		return ErrProductNameRequired
	}
	if product.Price <= 0 {
		return ErrProductPriceInvalid
	}
	if product.CategoryID == 0 {
		return ErrProductCategoryRequired
	}
	if product.Stock < 0 {
		return errors.New("product stock cannot be negative")
	}
	
	return nil
}

// GetProductCount returns the total count of products with optional filtering
func GetProductCount(filter *ProductFilter) (int64, error) {
	var count int64
	database := db.GetDB()
	
	query := database.Model(&Product{}).Where("deleted_at IS NULL")
	
	if filter != nil {
		if filter.CategoryID != nil {
			query = query.Where("category_id = ?", *filter.CategoryID)
		}
		if filter.MinPrice != nil {
			query = query.Where("price >= ?", *filter.MinPrice)
		}
		if filter.MaxPrice != nil {
			query = query.Where("price <= ?", *filter.MaxPrice)
		}
		if filter.Active != nil {
			query = query.Where("active = ?", *filter.Active)
		}
		if filter.Search != "" {
			query = query.Where("name LIKE ? OR description LIKE ?", 
				"%"+filter.Search+"%", "%"+filter.Search+"%")
		}
	}
	
	err := query.Count(&count).Error
	if err != nil {
		log.WithError(err).Error("Failed to get product count")
		return 0, err
	}
	
	return count, nil
}