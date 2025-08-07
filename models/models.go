package models

import (
	"crypto/rand"
	"fmt"
	"io"
	"time"

	"product-crud/config"
	"product-crud/db"
	log "github.com/sirupsen/logrus"
	"github.com/jinzhu/gorm"
)

// Response contains the attributes found in an API response
type Response struct {
	Message string      `json:"message"`
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
}

// Flash is used to hold flash information for use in templates
type Flash struct {
	Type    string
	Message string
}

// generateSecureKey generates a secure random key
func generateSecureKey() string {
	k := make([]byte, 32)
	io.ReadFull(rand.Reader, k)
	return fmt.Sprintf("%x", k)
}

// Setup initializes the models and database
func Setup(conf *config.Config) error {
	// Initialize database connection
	err := db.Setup(conf)
	if err != nil {
		return err
	}

	// Run migrations
	err = migrateDatabase()
	if err != nil {
		return err
	}

	log.Info("Models setup completed successfully")
	return nil
}

// migrateDatabase runs the database migrations
func migrateDatabase() error {
	database := db.GetDB()
	
	log.Info("Running database migrations...")
	
	// Auto-migrate all models
	err := database.AutoMigrate(
		&Product{},
		&Category{},
	).Error
	
	if err != nil {
		return fmt.Errorf("failed to run migrations: %v", err)
	}
	
	// Create default categories if they don't exist
	err = createDefaultCategories(database)
	if err != nil {
		return err
	}
	
	log.Info("Database migrations completed successfully")
	return nil
}

// createDefaultCategories creates default categories if none exist
func createDefaultCategories(db *gorm.DB) error {
	var count int64
	db.Model(&Category{}).Count(&count)
	
	if count == 0 {
		defaultCategories := []Category{
			{Name: "Eletrônicos", Description: "Produtos eletrônicos e tecnologia"},
			{Name: "Roupas", Description: "Vestuário e acessórios"},
			{Name: "Casa", Description: "Produtos para casa e decoração"},
			{Name: "Esportes", Description: "Artigos esportivos e fitness"},
			{Name: "Livros", Description: "Livros e materiais educativos"},
		}
		
		for _, category := range defaultCategories {
			category.CreatedAt = time.Now()
			category.UpdatedAt = time.Now()
			if err := db.Create(&category).Error; err != nil {
				return fmt.Errorf("failed to create default category %s: %v", category.Name, err)
			}
		}
		
		log.Info("Default categories created successfully")
	}
	
	return nil
}
