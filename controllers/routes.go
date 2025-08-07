package controllers

import (
	"context"
	"crypto/tls"
	"net/http"
	"time"

	"product-crud/config"
	log "github.com/sirupsen/logrus"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

// Server represents the HTTP server
type Server struct {
	server            *http.Server
	config            config.AdminServer
	productController *ProductController
	categoryController *CategoryController
}

// NewServer creates a new HTTP server
func NewServer(conf config.AdminServer) *Server {
	server := &http.Server{
		Addr:         conf.ListenURL,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	s := &Server{
		server:             server,
		config:             conf,
		productController:  NewProductController(),
		categoryController: NewCategoryController(),
	}

	s.registerRoutes()
	return s
}

// registerRoutes sets up all the routes for the application
func (s *Server) registerRoutes() {
	router := mux.NewRouter()

	// Apply middleware
	router.Use(LoggingMiddleware)
	router.Use(CORSMiddleware)
	router.Use(ContentTypeMiddleware)

	// API routes
	api := router.PathPrefix("/api").Subrouter()

	// Product routes
	productRoutes := api.PathPrefix("/products").Subrouter()
	productRoutes.HandleFunc("", s.productController.GetProducts).Methods("GET")
	productRoutes.HandleFunc("", s.productController.CreateProduct).Methods("POST")
	productRoutes.HandleFunc("/low-stock", s.productController.GetLowStockProducts).Methods("GET")
	productRoutes.HandleFunc("/{id:[0-9]+}", s.productController.GetProductByID).Methods("GET")
	productRoutes.HandleFunc("/{id:[0-9]+}", s.productController.UpdateProduct).Methods("PUT")
	productRoutes.HandleFunc("/{id:[0-9]+}", s.productController.DeleteProduct).Methods("DELETE")
	productRoutes.HandleFunc("/{id:[0-9]+}/stock", s.productController.UpdateStock).Methods("PATCH")

	// Category routes
	categoryRoutes := api.PathPrefix("/categories").Subrouter()
	categoryRoutes.HandleFunc("", s.categoryController.GetCategories).Methods("GET")
	categoryRoutes.HandleFunc("", s.categoryController.CreateCategory).Methods("POST")
	categoryRoutes.HandleFunc("/active", s.categoryController.GetActiveCategories).Methods("GET")
	categoryRoutes.HandleFunc("/{id:[0-9]+}", s.categoryController.GetCategoryByID).Methods("GET")
	categoryRoutes.HandleFunc("/{id:[0-9]+}", s.categoryController.UpdateCategory).Methods("PUT")
	categoryRoutes.HandleFunc("/{id:[0-9]+}", s.categoryController.DeleteCategory).Methods("DELETE")
	categoryRoutes.HandleFunc("/{id:[0-9]+}/products", s.productController.GetProductsByCategory).Methods("GET")

	// Health check route
	router.HandleFunc("/health", s.healthCheck).Methods("GET")

	// API documentation route
	router.HandleFunc("/", s.apiDocumentation).Methods("GET")

	// Handle OPTIONS requests for all routes
	router.Methods("OPTIONS").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		enableCORS(w, r)
	})

	// Add recovery middleware
	handler := handlers.RecoveryHandler(handlers.PrintRecoveryStack(true))(router)

	s.server.Handler = handler
}

// Start starts the HTTP server
func (s *Server) Start() {
	log.WithField("address", s.config.ListenURL).Info("Starting HTTP server")

	if s.config.UseTLS {
		// Configure TLS
		s.server.TLSConfig = &tls.Config{
			PreferServerCipherSuites: true,
			CurvePreferences: []tls.CurveID{
				tls.X25519,
				tls.CurveP256,
			},
			MinVersion: tls.VersionTLS12,
			CipherSuites: []uint16{
				tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
				tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
				tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305,
				tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305,
				tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
				tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
			},
		}

		log.Info("Starting HTTPS server")
		if err := s.server.ListenAndServeTLS(s.config.CertPath, s.config.KeyPath); err != nil && err != http.ErrServerClosed {
			log.WithError(err).Fatal("Failed to start HTTPS server")
		}
	} else {
		log.Info("Starting HTTP server")
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.WithError(err).Fatal("Failed to start HTTP server")
		}
	}
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown() {
	log.Info("Shutting down HTTP server...")
	
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := s.server.Shutdown(ctx); err != nil {
		log.WithError(err).Error("Failed to shutdown server gracefully")
	} else {
		log.Info("HTTP server shutdown completed")
	}
}

// healthCheck handles health check requests
func (s *Server) healthCheck(w http.ResponseWriter, r *http.Request) {
	writeJSONResponse(w, http.StatusOK, map[string]interface{}{
		"status":    "ok",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"service":   "product-crud",
		"version":   config.Version,
	})
}

// apiDocumentation provides basic API documentation
func (s *Server) apiDocumentation(w http.ResponseWriter, r *http.Request) {
	docs := map[string]interface{}{
		"service":     "Product CRUD API",
		"version":     config.Version,
		"description": "RESTful API for managing products and categories",
		"endpoints": map[string]interface{}{
			"health": map[string]string{
				"GET /health": "Health check endpoint",
			},
			"products": map[string]string{
				"GET /api/products":                    "Get all products with filtering and pagination",
				"POST /api/products":                   "Create a new product",
				"GET /api/products/{id}":               "Get product by ID",
				"PUT /api/products/{id}":               "Update product by ID",
				"DELETE /api/products/{id}":            "Delete product by ID",
				"PATCH /api/products/{id}/stock":       "Update product stock",
				"GET /api/products/low-stock":          "Get products with low stock",
			},
			"categories": map[string]string{
				"GET /api/categories":           "Get all categories",
				"POST /api/categories":          "Create a new category",
				"GET /api/categories/active":    "Get active categories only",
				"GET /api/categories/{id}":      "Get category by ID",
				"PUT /api/categories/{id}":      "Update category by ID",
				"DELETE /api/categories/{id}":   "Delete category by ID",
				"GET /api/categories/{id}/products": "Get products in a category",
			},
		},
		"query_parameters": map[string]interface{}{
			"products": map[string]string{
				"category_id": "Filter by category ID",
				"min_price":   "Minimum price filter",
				"max_price":   "Maximum price filter",
				"active":      "Filter by active status (true/false)",
				"search":      "Search in name and description",
				"page":        "Page number for pagination",
				"limit":       "Number of items per page (max 100)",
			},
			"categories": map[string]string{
				"with_count": "Include product count (true/false)",
			},
			"low_stock": map[string]string{
				"threshold": "Stock threshold (default: 10)",
			},
		},
	}

	writeJSONResponse(w, http.StatusOK, docs)
}