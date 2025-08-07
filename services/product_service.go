package services

import (
	"errors"
	"strconv"

	"product-crud/models"
	log "github.com/sirupsen/logrus"
)

// ProductService handles business logic for products
type ProductService struct{}

// NewProductService creates a new product service
func NewProductService() *ProductService {
	return &ProductService{}
}

// ProductRequest represents a product creation/update request
type ProductRequest struct {
	Name        string  `json:"name" validate:"required,min=2,max=100"`
	Description string  `json:"description" validate:"max=500"`
	Price       float64 `json:"price" validate:"required,gt=0"`
	Stock       int     `json:"stock" validate:"gte=0"`
	CategoryID  uint    `json:"category_id" validate:"required"`
	Active      *bool   `json:"active,omitempty"`
}

// ProductListRequest represents a request for listing products
type ProductListRequest struct {
	CategoryID string `json:"category_id,omitempty"`
	MinPrice   string `json:"min_price,omitempty"`
	MaxPrice   string `json:"max_price,omitempty"`
	Active     string `json:"active,omitempty"`
	Search     string `json:"search,omitempty"`
	Page       string `json:"page,omitempty"`
	Limit      string `json:"limit,omitempty"`
}

// ProductListResponse represents the response for product listings
type ProductListResponse struct {
	Products   []models.ProductSummary `json:"products"`
	Total      int64                   `json:"total"`
	Page       int                     `json:"page"`
	Limit      int                     `json:"limit"`
	TotalPages int                     `json:"total_pages"`
}

// StockUpdateRequest represents a stock update request
type StockUpdateRequest struct {
	Quantity int    `json:"quantity" validate:"required"`
	Reason   string `json:"reason,omitempty"`
}

// GetProducts returns a paginated list of products with filtering
func (ps *ProductService) GetProducts(req *ProductListRequest) (*ProductListResponse, error) {
	filter := &models.ProductFilter{}
	
	// Parse filters
	if req.CategoryID != "" {
		if categoryID, err := strconv.ParseUint(req.CategoryID, 10, 32); err == nil {
			categoryIDUint := uint(categoryID)
			filter.CategoryID = &categoryIDUint
		}
	}
	
	if req.MinPrice != "" {
		if minPrice, err := strconv.ParseFloat(req.MinPrice, 64); err == nil {
			filter.MinPrice = &minPrice
		}
	}
	
	if req.MaxPrice != "" {
		if maxPrice, err := strconv.ParseFloat(req.MaxPrice, 64); err == nil {
			filter.MaxPrice = &maxPrice
		}
	}
	
	if req.Active != "" {
		if active, err := strconv.ParseBool(req.Active); err == nil {
			filter.Active = &active
		}
	}
	
	if req.Search != "" {
		filter.Search = req.Search
	}
	
	// Parse pagination
	page := 1
	if req.Page != "" {
		if p, err := strconv.Atoi(req.Page); err == nil && p > 0 {
			page = p
		}
	}
	
	limit := 20 // Default limit
	if req.Limit != "" {
		if l, err := strconv.Atoi(req.Limit); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}
	
	filter.Limit = limit
	filter.Offset = (page - 1) * limit
	
	// Get products
	products, err := models.GetProducts(filter)
	if err != nil {
		log.WithError(err).Error("Failed to get products from service")
		return nil, err
	}
	
	// Get total count
	total, err := models.GetProductCount(filter)
	if err != nil {
		log.WithError(err).Error("Failed to get product count from service")
		return nil, err
	}
	
	totalPages := int((total + int64(limit) - 1) / int64(limit))
	
	return &ProductListResponse{
		Products:   products,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

// GetProductByID returns a product by its ID
func (ps *ProductService) GetProductByID(id uint) (*models.Product, error) {
	product, err := models.GetProductByID(id)
	if err != nil {
		if err == models.ErrProductNotFound {
			return nil, err
		}
		log.WithError(err).WithField("product_id", id).Error("Failed to get product by ID from service")
		return nil, err
	}
	
	return product, nil
}

// CreateProduct creates a new product
func (ps *ProductService) CreateProduct(req *ProductRequest) (*models.Product, error) {
	// Validate category exists
	_, err := models.GetCategoryByID(req.CategoryID)
	if err != nil {
		if err == models.ErrCategoryNotFound {
			return nil, errors.New("category not found")
		}
		return nil, err
	}
	
	product := &models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		CategoryID:  req.CategoryID,
		Active:      true, // Default to active
	}
	
	if req.Active != nil {
		product.Active = *req.Active
	}
	
	err = models.CreateProduct(product)
	if err != nil {
		log.WithError(err).Error("Failed to create product from service")
		return nil, err
	}
	
	// Return the created product with category info
	return ps.GetProductByID(product.ID)
}

// UpdateProduct updates an existing product
func (ps *ProductService) UpdateProduct(id uint, req *ProductRequest) (*models.Product, error) {
	// Check if product exists
	_, err := models.GetProductByID(id)
	if err != nil {
		return nil, err
	}
	
	// Validate category exists
	_, err = models.GetCategoryByID(req.CategoryID)
	if err != nil {
		if err == models.ErrCategoryNotFound {
			return nil, errors.New("category not found")
		}
		return nil, err
	}
	
	updates := &models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		CategoryID:  req.CategoryID,
	}
	
	if req.Active != nil {
		updates.Active = *req.Active
	}
	
	err = models.UpdateProduct(id, updates)
	if err != nil {
		log.WithError(err).WithField("product_id", id).Error("Failed to update product from service")
		return nil, err
	}
	
	// Return the updated product
	return ps.GetProductByID(id)
}

// DeleteProduct deletes a product
func (ps *ProductService) DeleteProduct(id uint) error {
	// Check if product exists
	_, err := models.GetProductByID(id)
	if err != nil {
		return err
	}
	
	err = models.DeleteProduct(id)
	if err != nil {
		log.WithError(err).WithField("product_id", id).Error("Failed to delete product from service")
		return err
	}
	
	return nil
}

// UpdateStock updates product stock
func (ps *ProductService) UpdateStock(id uint, req *StockUpdateRequest) (*models.Product, error) {
	// Check if product exists
	product, err := models.GetProductByID(id)
	if err != nil {
		return nil, err
	}
	
	// Validate stock operation
	if req.Quantity == 0 {
		return nil, errors.New("quantity cannot be zero")
	}
	
	if req.Quantity < 0 && product.Stock < -req.Quantity {
		return nil, models.ErrInsufficientStock
	}
	
	err = models.UpdateStock(id, req.Quantity)
	if err != nil {
		log.WithError(err).WithField("product_id", id).Error("Failed to update stock from service")
		return nil, err
	}
	
	// Log stock change for audit
	log.WithFields(log.Fields{
		"product_id": id,
		"quantity":   req.Quantity,
		"reason":     req.Reason,
		"old_stock":  product.Stock,
	}).Info("Stock updated via service")
	
	// Return updated product
	return ps.GetProductByID(id)
}

// GetLowStockProducts returns products with low stock
func (ps *ProductService) GetLowStockProducts(threshold int) ([]models.ProductSummary, error) {
	if threshold <= 0 {
		threshold = 10 // Default threshold
	}
	
	filter := &models.ProductFilter{
		Active: &[]bool{true}[0], // Only active products
	}
	
	products, err := models.GetProducts(filter)
	if err != nil {
		return nil, err
	}
	
	// Filter products with low stock
	var lowStockProducts []models.ProductSummary
	for _, product := range products {
		if product.Stock <= threshold {
			lowStockProducts = append(lowStockProducts, product)
		}
	}
	
	return lowStockProducts, nil
}

// GetProductsByCategory returns products for a specific category
func (ps *ProductService) GetProductsByCategory(categoryID uint) ([]models.ProductSummary, error) {
	// Verify category exists
	_, err := models.GetCategoryByID(categoryID)
	if err != nil {
		return nil, err
	}
	
	filter := &models.ProductFilter{
		CategoryID: &categoryID,
	}
	
	products, err := models.GetProducts(filter)
	if err != nil {
		log.WithError(err).WithField("category_id", categoryID).Error("Failed to get products by category")
		return nil, err
	}
	
	return products, nil
}