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

// ProductController handles HTTP requests for products
type ProductController struct {
	productService *services.ProductService
}

// NewProductController creates a new product controller
func NewProductController() *ProductController {
	return &ProductController{
		productService: services.NewProductService(),
	}
}

// GetProducts handles GET /api/products
func (pc *ProductController) GetProducts(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	req := &services.ProductListRequest{
		CategoryID: r.URL.Query().Get("category_id"),
		MinPrice:   r.URL.Query().Get("min_price"),
		MaxPrice:   r.URL.Query().Get("max_price"),
		Active:     r.URL.Query().Get("active"),
		Search:     r.URL.Query().Get("search"),
		Page:       r.URL.Query().Get("page"),
		Limit:      r.URL.Query().Get("limit"),
	}

	response, err := pc.productService.GetProducts(req)
	if err != nil {
		log.WithError(err).Error("Failed to get products")
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve products")
		return
	}

	writeJSONResponse(w, http.StatusOK, models.Response{
		Message: "Products retrieved successfully",
		Success: true,
		Data:    response,
	})
}

// GetProductByID handles GET /api/products/{id}
func (pc *ProductController) GetProductByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	product, err := pc.productService.GetProductByID(uint(id))
	if err != nil {
		if err == models.ErrProductNotFound {
			writeErrorResponse(w, http.StatusNotFound, "Product not found")
			return
		}
		log.WithError(err).WithField("product_id", id).Error("Failed to get product by ID")
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve product")
		return
	}

	writeJSONResponse(w, http.StatusOK, models.Response{
		Message: "Product retrieved successfully",
		Success: true,
		Data:    product,
	})
}

// CreateProduct handles POST /api/products
func (pc *ProductController) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req services.ProductRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	// Validate request
	if err := validation.GlobalValidator.ValidateStruct(&req); err != nil {
		writeValidationErrorResponse(w, err)
		return
	}

	product, err := pc.productService.CreateProduct(&req)
	if err != nil {
		if err.Error() == "category not found" {
			writeErrorResponse(w, http.StatusBadRequest, "Category not found")
			return
		}
		log.WithError(err).Error("Failed to create product")
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to create product")
		return
	}

	log.WithField("product_id", product.ID).Info("Product created successfully")
	writeJSONResponse(w, http.StatusCreated, models.Response{
		Message: "Product created successfully",
		Success: true,
		Data:    product,
	})
}

// UpdateProduct handles PUT /api/products/{id}
func (pc *ProductController) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	var req services.ProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	// Validate request
	if err := validation.GlobalValidator.ValidateStruct(&req); err != nil {
		writeValidationErrorResponse(w, err)
		return
	}

	product, err := pc.productService.UpdateProduct(uint(id), &req)
	if err != nil {
		if err == models.ErrProductNotFound {
			writeErrorResponse(w, http.StatusNotFound, "Product not found")
			return
		}
		if err.Error() == "category not found" {
			writeErrorResponse(w, http.StatusBadRequest, "Category not found")
			return
		}
		log.WithError(err).WithField("product_id", id).Error("Failed to update product")
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to update product")
		return
	}

	log.WithField("product_id", id).Info("Product updated successfully")
	writeJSONResponse(w, http.StatusOK, models.Response{
		Message: "Product updated successfully",
		Success: true,
		Data:    product,
	})
}

// DeleteProduct handles DELETE /api/products/{id}
func (pc *ProductController) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	err = pc.productService.DeleteProduct(uint(id))
	if err != nil {
		if err == models.ErrProductNotFound {
			writeErrorResponse(w, http.StatusNotFound, "Product not found")
			return
		}
		log.WithError(err).WithField("product_id", id).Error("Failed to delete product")
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to delete product")
		return
	}

	log.WithField("product_id", id).Info("Product deleted successfully")
	writeJSONResponse(w, http.StatusOK, models.Response{
		Message: "Product deleted successfully",
		Success: true,
		Data:    nil,
	})
}

// UpdateStock handles PATCH /api/products/{id}/stock
func (pc *ProductController) UpdateStock(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	var req services.StockUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	// Validate request
	if err := validation.GlobalValidator.ValidateStruct(&req); err != nil {
		writeValidationErrorResponse(w, err)
		return
	}

	product, err := pc.productService.UpdateStock(uint(id), &req)
	if err != nil {
		if err == models.ErrProductNotFound {
			writeErrorResponse(w, http.StatusNotFound, "Product not found")
			return
		}
		if err == models.ErrInsufficientStock {
			writeErrorResponse(w, http.StatusBadRequest, "Insufficient stock")
			return
		}
		if err.Error() == "quantity cannot be zero" {
			writeErrorResponse(w, http.StatusBadRequest, "Quantity cannot be zero")
			return
		}
		log.WithError(err).WithField("product_id", id).Error("Failed to update stock")
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to update stock")
		return
	}

	log.WithFields(log.Fields{
		"product_id": id,
		"quantity":   req.Quantity,
		"reason":     req.Reason,
	}).Info("Stock updated successfully")

	writeJSONResponse(w, http.StatusOK, models.Response{
		Message: "Stock updated successfully",
		Success: true,
		Data:    product,
	})
}

// GetLowStockProducts handles GET /api/products/low-stock
func (pc *ProductController) GetLowStockProducts(w http.ResponseWriter, r *http.Request) {
	thresholdStr := r.URL.Query().Get("threshold")
	threshold := 10 // Default threshold

	if thresholdStr != "" {
		if t, err := strconv.Atoi(thresholdStr); err == nil && t > 0 {
			threshold = t
		}
	}

	products, err := pc.productService.GetLowStockProducts(threshold)
	if err != nil {
		log.WithError(err).Error("Failed to get low stock products")
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve low stock products")
		return
	}

	writeJSONResponse(w, http.StatusOK, models.Response{
		Message: "Low stock products retrieved successfully",
		Success: true,
		Data: map[string]interface{}{
			"products":  products,
			"threshold": threshold,
			"count":     len(products),
		},
	})
}

// GetProductsByCategory handles GET /api/categories/{id}/products
func (pc *ProductController) GetProductsByCategory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	products, err := pc.productService.GetProductsByCategory(uint(id))
	if err != nil {
		if err == models.ErrCategoryNotFound {
			writeErrorResponse(w, http.StatusNotFound, "Category not found")
			return
		}
		log.WithError(err).WithField("category_id", id).Error("Failed to get products by category")
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve products")
		return
	}

	writeJSONResponse(w, http.StatusOK, models.Response{
		Message: "Products retrieved successfully",
		Success: true,
		Data: map[string]interface{}{
			"products":    products,
			"category_id": id,
			"count":       len(products),
		},
	})
}