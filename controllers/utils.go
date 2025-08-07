package controllers

import (
	"encoding/json"
	"net/http"

	"product-crud/models"
	"product-crud/validation"
	log "github.com/sirupsen/logrus"
)

// writeJSONResponse writes a JSON response to the HTTP response writer
func writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.WithError(err).Error("Failed to encode JSON response")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// writeErrorResponse writes an error response
func writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	response := models.Response{
		Message: message,
		Success: false,
		Data:    nil,
	}
	writeJSONResponse(w, statusCode, response)
}

// writeValidationErrorResponse writes a validation error response
func writeValidationErrorResponse(w http.ResponseWriter, err error) {
	if validationErrors, ok := err.(validation.ValidationErrors); ok {
		response := models.Response{
			Message: "Validation failed",
			Success: false,
			Data: map[string]interface{}{
				"validation_errors": validationErrors.Errors,
			},
		}
		writeJSONResponse(w, http.StatusBadRequest, response)
		return
	}
	
	// Fallback for other validation errors
	writeErrorResponse(w, http.StatusBadRequest, err.Error())
}

// enableCORS enables CORS headers
func enableCORS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
}

// CORSMiddleware is a middleware function that handles CORS
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		enableCORS(w, r)
		
		if r.Method == "OPTIONS" {
			return
		}
		
		next.ServeHTTP(w, r)
	})
}

// LoggingMiddleware logs HTTP requests
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.WithFields(log.Fields{
			"method":     r.Method,
			"url":        r.URL.String(),
			"user_agent": r.UserAgent(),
			"remote_ip":  r.RemoteAddr,
		}).Info("HTTP request")
		
		next.ServeHTTP(w, r)
	})
}

// ContentTypeMiddleware ensures JSON content type for API requests
func ContentTypeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip content type check for GET requests and OPTIONS
		if r.Method == "GET" || r.Method == "DELETE" || r.Method == "OPTIONS" {
			next.ServeHTTP(w, r)
			return
		}
		
		// Check content type for POST, PUT, PATCH requests
		contentType := r.Header.Get("Content-Type")
		if contentType != "application/json" && contentType != "application/json; charset=utf-8" {
			writeErrorResponse(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
			return
		}
		
		next.ServeHTTP(w, r)
	})
}