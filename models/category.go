package models

import (
	"errors"
	"time"

	"product-crud/db"
	log "github.com/sirupsen/logrus"
	"github.com/jinzhu/gorm"
)

// Category represents a product category
type Category struct {
	ID          uint      `json:"id" gorm:"primary_key"`
	Name        string    `json:"name" gorm:"not null;unique" validate:"required,min=2,max=50"`
	Description string    `json:"description" gorm:"type:text" validate:"max=200"`
	Active      bool      `json:"active" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" sql:"index"`
}

// CategoryWithCount represents a category with product count
type CategoryWithCount struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Active       bool   `json:"active"`
	ProductCount int64  `json:"product_count"`
	CreatedAt    time.Time `json:"created_at"`
}

// Validation errors for categories
var (
	ErrCategoryNotFound     = errors.New("category not found")
	ErrCategoryNameRequired = errors.New("category name is required")
	ErrCategoryNameExists   = errors.New("category name already exists")
	ErrCategoryHasProducts  = errors.New("cannot delete category that has products")
)

// GetCategories returns all categories
func GetCategories() ([]Category, error) {
	var categories []Category
	database := db.GetDB()
	
	err := database.Where("deleted_at IS NULL").Order("name ASC").Find(&categories).Error
	if err != nil {
		log.WithError(err).Error("Failed to get categories")
		return nil, err
	}
	
	return categories, nil
}

// GetCategoriesWithCount returns categories with product count
func GetCategoriesWithCount() ([]CategoryWithCount, error) {
	var categories []CategoryWithCount
	database := db.GetDB()
	
	err := database.Table("categories").
		Select("categories.id, categories.name, categories.description, categories.active, categories.created_at, COUNT(products.id) as product_count").
		Joins("LEFT JOIN products ON categories.id = products.category_id AND products.deleted_at IS NULL").
		Where("categories.deleted_at IS NULL").
		Group("categories.id, categories.name, categories.description, categories.active, categories.created_at").
		Order("categories.name ASC").
		Find(&categories).Error
	
	if err != nil {
		log.WithError(err).Error("Failed to get categories with count")
		return nil, err
	}
	
	return categories, nil
}

// GetCategoryByID returns a category by its ID
func GetCategoryByID(id uint) (*Category, error) {
	var category Category
	database := db.GetDB()
	
	err := database.Where("id = ?", id).First(&category).Error
	if err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return nil, ErrCategoryNotFound
		}
		log.WithError(err).WithField("category_id", id).Error("Failed to get category by ID")
		return nil, err
	}
	
	return &category, nil
}

// CreateCategory creates a new category
func CreateCategory(category *Category) error {
	if err := validateCategory(category); err != nil {
		return err
	}
	
	database := db.GetDB()
	
	// Check if category name already exists
	var existingCategory Category
	err := database.Where("name = ? AND deleted_at IS NULL", category.Name).First(&existingCategory).Error
	if err == nil {
		return ErrCategoryNameExists
	} else if !gorm.IsRecordNotFoundError(err) {
		return err
	}
	
	category.CreatedAt = time.Now()
	category.UpdatedAt = time.Now()
	
	err = database.Create(category).Error
	if err != nil {
		log.WithError(err).Error("Failed to create category")
		return err
	}
	
	log.WithField("category_id", category.ID).Info("Category created successfully")
	return nil
}

// UpdateCategory updates an existing category
func UpdateCategory(id uint, updates *Category) error {
	database := db.GetDB()
	
	// Check if category exists
	var existingCategory Category
	if err := database.First(&existingCategory, id).Error; err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return ErrCategoryNotFound
		}
		return err
	}
	
	// Validate updates
	if err := validateCategory(updates); err != nil {
		return err
	}
	
	// Check if name already exists (excluding current category)
	if updates.Name != "" && updates.Name != existingCategory.Name {
		var duplicateCategory Category
		err := database.Where("name = ? AND id != ? AND deleted_at IS NULL", updates.Name, id).First(&duplicateCategory).Error
		if err == nil {
			return ErrCategoryNameExists
		} else if !gorm.IsRecordNotFoundError(err) {
			return err
		}
	}
	
	updates.UpdatedAt = time.Now()
	
	err := database.Model(&existingCategory).Updates(updates).Error
	if err != nil {
		log.WithError(err).WithField("category_id", id).Error("Failed to update category")
		return err
	}
	
	log.WithField("category_id", id).Info("Category updated successfully")
	return nil
}

// DeleteCategory soft deletes a category
func DeleteCategory(id uint) error {
	database := db.GetDB()
	
	var category Category
	if err := database.First(&category, id).Error; err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return ErrCategoryNotFound
		}
		return err
	}
	
	// Check if category has products
	var productCount int64
	database.Model(&Product{}).Where("category_id = ? AND deleted_at IS NULL", id).Count(&productCount)
	if productCount > 0 {
		return ErrCategoryHasProducts
	}
	
	err := database.Delete(&category).Error
	if err != nil {
		log.WithError(err).WithField("category_id", id).Error("Failed to delete category")
		return err
	}
	
	log.WithField("category_id", id).Info("Category deleted successfully")
	return nil
}

// validateCategory validates category data
func validateCategory(category *Category) error {
	if category.Name == "" {
		return ErrCategoryNameRequired
	}
	
	return nil
}

// GetActiveCategories returns only active categories
func GetActiveCategories() ([]Category, error) {
	var categories []Category
	database := db.GetDB()
	
	err := database.Where("active = ? AND deleted_at IS NULL", true).Order("name ASC").Find(&categories).Error
	if err != nil {
		log.WithError(err).Error("Failed to get active categories")
		return nil, err
	}
	
	return categories, nil
}