package services

import (
	"product-crud/models"
	log "github.com/sirupsen/logrus"
)

// CategoryService handles business logic for categories
type CategoryService struct{}

// NewCategoryService creates a new category service
func NewCategoryService() *CategoryService {
	return &CategoryService{}
}

// CategoryRequest represents a category creation/update request
type CategoryRequest struct {
	Name        string `json:"name" validate:"required,min=2,max=50"`
	Description string `json:"description" validate:"max=200"`
	Active      *bool  `json:"active,omitempty"`
}

// GetCategories returns all categories
func (cs *CategoryService) GetCategories() ([]models.Category, error) {
	categories, err := models.GetCategories()
	if err != nil {
		log.WithError(err).Error("Failed to get categories from service")
		return nil, err
	}
	
	return categories, nil
}

// GetCategoriesWithCount returns categories with product count
func (cs *CategoryService) GetCategoriesWithCount() ([]models.CategoryWithCount, error) {
	categories, err := models.GetCategoriesWithCount()
	if err != nil {
		log.WithError(err).Error("Failed to get categories with count from service")
		return nil, err
	}
	
	return categories, nil
}

// GetCategoryByID returns a category by its ID
func (cs *CategoryService) GetCategoryByID(id uint) (*models.Category, error) {
	category, err := models.GetCategoryByID(id)
	if err != nil {
		if err == models.ErrCategoryNotFound {
			return nil, err
		}
		log.WithError(err).WithField("category_id", id).Error("Failed to get category by ID from service")
		return nil, err
	}
	
	return category, nil
}

// CreateCategory creates a new category
func (cs *CategoryService) CreateCategory(req *CategoryRequest) (*models.Category, error) {
	category := &models.Category{
		Name:        req.Name,
		Description: req.Description,
		Active:      true, // Default to active
	}
	
	if req.Active != nil {
		category.Active = *req.Active
	}
	
	err := models.CreateCategory(category)
	if err != nil {
		log.WithError(err).Error("Failed to create category from service")
		return nil, err
	}
	
	return category, nil
}

// UpdateCategory updates an existing category
func (cs *CategoryService) UpdateCategory(id uint, req *CategoryRequest) (*models.Category, error) {
	// Check if category exists
	_, err := models.GetCategoryByID(id)
	if err != nil {
		return nil, err
	}
	
	updates := &models.Category{
		Name:        req.Name,
		Description: req.Description,
	}
	
	if req.Active != nil {
		updates.Active = *req.Active
	}
	
	err = models.UpdateCategory(id, updates)
	if err != nil {
		log.WithError(err).WithField("category_id", id).Error("Failed to update category from service")
		return nil, err
	}
	
	// Return the updated category
	return cs.GetCategoryByID(id)
}

// DeleteCategory deletes a category
func (cs *CategoryService) DeleteCategory(id uint) error {
	// Check if category exists
	_, err := models.GetCategoryByID(id)
	if err != nil {
		return err
	}
	
	err = models.DeleteCategory(id)
	if err != nil {
		log.WithError(err).WithField("category_id", id).Error("Failed to delete category from service")
		return err
	}
	
	return nil
}

// GetActiveCategories returns only active categories
func (cs *CategoryService) GetActiveCategories() ([]models.Category, error) {
	categories, err := models.GetActiveCategories()
	if err != nil {
		log.WithError(err).Error("Failed to get active categories from service")
		return nil, err
	}
	
	return categories, nil
}