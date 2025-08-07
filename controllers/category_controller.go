package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"product-crud/models"
	"product-crud/services"
	"product-crud/validation"
	log "github.com/sirupsen/logrus"
	"github.com/gorilla/mux"
)

// CategoryController handles HTTP requests for categories
type CategoryController struct {
	categoryService *services.CategoryService
}

// NewCategoryController creates a new category controller
func NewCategoryController() *CategoryController {
	return &CategoryController{
		categoryService: services.NewCategoryService(),
	}
}

// GetCategories handles GET /api/categories
func (cc *CategoryController) GetCategories(w http.ResponseWriter, r *http.Request) {
	// Check if we need categories with product count
	withCount := r.URL.Query().Get("with_count") == "true"

	if withCount {
		categories, err := cc.categoryService.GetCategoriesWithCount()
		if err != nil {
			log.WithError(err).Error("Failed to get categories with count")
			writeErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve categories")
			return
		}

		writeJSONResponse(w, http.StatusOK, models.Response{
			Message: "Categories retrieved successfully",
			Success: true,
			Data:    categories,
		})
		return
	}

	// Regular categories without count
	categories, err := cc.categoryService.GetCategories()
	if err != nil {
		log.WithError(err).Error("Failed to get categories")
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve categories")
		return
	}

	writeJSONResponse(w, http.StatusOK, models.Response{
		Message: "Categories retrieved successfully",
		Success: true,
		Data:    categories,
	})
}

// GetActiveCategories handles GET /api/categories/active
func (cc *CategoryController) GetActiveCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := cc.categoryService.GetActiveCategories()
	if err != nil {
		log.WithError(err).Error("Failed to get active categories")
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve active categories")
		return
	}

	writeJSONResponse(w, http.StatusOK, models.Response{
		Message: "Active categories retrieved successfully",
		Success: true,
		Data:    categories,
	})
}

// GetCategoryByID handles GET /api/categories/{id}
func (cc *CategoryController) GetCategoryByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	category, err := cc.categoryService.GetCategoryByID(uint(id))
	if err != nil {
		if err == models.ErrCategoryNotFound {
			writeErrorResponse(w, http.StatusNotFound, "Category not found")
			return
		}
		log.WithError(err).WithField("category_id", id).Error("Failed to get category by ID")
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve category")
		return
	}

	writeJSONResponse(w, http.StatusOK, models.Response{
		Message: "Category retrieved successfully",
		Success: true,
		Data:    category,
	})
}

// CreateCategory handles POST /api/categories
func (cc *CategoryController) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var req services.CategoryRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	// Validate request
	if err := validation.GlobalValidator.ValidateStruct(&req); err != nil {
		writeValidationErrorResponse(w, err)
		return
	}

	category, err := cc.categoryService.CreateCategory(&req)
	if err != nil {
		if err == models.ErrCategoryNameExists {
			writeErrorResponse(w, http.StatusConflict, "Category name already exists")
			return
		}
		log.WithError(err).Error("Failed to create category")
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to create category")
		return
	}

	log.WithField("category_id", category.ID).Info("Category created successfully")
	writeJSONResponse(w, http.StatusCreated, models.Response{
		Message: "Category created successfully",
		Success: true,
		Data:    category,
	})
}

// UpdateCategory handles PUT /api/categories/{id}
func (cc *CategoryController) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	var req services.CategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	// Validate request
	if err := validation.GlobalValidator.ValidateStruct(&req); err != nil {
		writeValidationErrorResponse(w, err)
		return
	}

	category, err := cc.categoryService.UpdateCategory(uint(id), &req)
	if err != nil {
		if err == models.ErrCategoryNotFound {
			writeErrorResponse(w, http.StatusNotFound, "Category not found")
			return
		}
		if err == models.ErrCategoryNameExists {
			writeErrorResponse(w, http.StatusConflict, "Category name already exists")
			return
		}
		log.WithError(err).WithField("category_id", id).Error("Failed to update category")
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to update category")
		return
	}

	log.WithField("category_id", id).Info("Category updated successfully")
	writeJSONResponse(w, http.StatusOK, models.Response{
		Message: "Category updated successfully",
		Success: true,
		Data:    category,
	})
}

// DeleteCategory handles DELETE /api/categories/{id}
func (cc *CategoryController) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	err = cc.categoryService.DeleteCategory(uint(id))
	if err != nil {
		if err == models.ErrCategoryNotFound {
			writeErrorResponse(w, http.StatusNotFound, "Category not found")
			return
		}
		if err == models.ErrCategoryHasProducts {
			writeErrorResponse(w, http.StatusConflict, "Cannot delete category that has products")
			return
		}
		log.WithError(err).WithField("category_id", id).Error("Failed to delete category")
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to delete category")
		return
	}

	log.WithField("category_id", id).Info("Category deleted successfully")
	writeJSONResponse(w, http.StatusOK, models.Response{
		Message: "Category deleted successfully",
		Success: true,
		Data:    nil,
	})
}