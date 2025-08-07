package db

import (
	"fmt"
	"time"

	"product-crud/config"
	log "github.com/sirupsen/logrus"
	"github.com/jinzhu/gorm"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/mattn/go-sqlite3"
)

var DB *gorm.DB

// Setup initializes the database connection
func Setup(conf *config.Config) error {
	var err error
	var connectionString string

	switch conf.DBName {
	case "mysql":
		// Format: user:password@tcp(localhost:3306)/dbname?charset=utf8&parseTime=True&loc=Local
		connectionString = fmt.Sprintf("root:password@tcp(localhost:3306)/products?charset=utf8&parseTime=True&loc=Local")
	case "sqlite3":
		connectionString = conf.DBPath
	default:
		return fmt.Errorf("unsupported database type: %s", conf.DBName)
	}

	log.Infof("Connecting to database: %s", conf.DBName)
	
	// Attempt to connect to the database with retry logic
	maxAttempts := 10
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		DB, err = gorm.Open(conf.DBName, connectionString)
		if err == nil {
			break
		}
		
		log.WithFields(log.Fields{
			"attempt": attempt,
			"error":   err,
		}).Warn("Failed to connect to database, retrying...")
		
		if attempt == maxAttempts {
			return fmt.Errorf("failed to connect to database after %d attempts: %v", maxAttempts, err)
		}
		
		time.Sleep(time.Second * 2)
	}

	// Configure connection pool
	DB.DB().SetMaxIdleConns(10)
	DB.DB().SetMaxOpenConns(100)
	DB.DB().SetConnMaxLifetime(time.Hour)

	// Enable logging in debug mode
	if conf.Logging.Level == "debug" {
		DB.LogMode(true)
	}

	log.Info("Successfully connected to database")
	return nil
}

// Close closes the database connection
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// GetDB returns the database instance
func GetDB() *gorm.DB {
	return DB
}