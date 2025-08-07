package config

import (
	"encoding/json"
	"io/ioutil"
	"time"

	log "github.com/sirupsen/logrus"
)

// AdminServer represents the configuration for the admin server
type AdminServer struct {
	ListenURL string `json:"listen_url"`
	UseTLS    bool   `json:"use_tls"`
	CertPath  string `json:"cert_path"`
	KeyPath   string `json:"key_path"`
}

// Logging represents the logging configuration
type Logging struct {
	Filename string `json:"filename"`
	Level    string `json:"level"`
}

// Config represents the configuration information
type Config struct {
	AdminConf AdminServer `json:"admin_server"`
	DBName    string      `json:"db_name"`
	DBPath    string      `json:"db_path"`
	Logging   Logging     `json:"logging"`
}

// Version contains the current version of the application
var Version = ""

// LoadConfig loads the configuration from the specified filepath
func LoadConfig(filepath string) (*Config, error) {
	// Get the config file
	configFile, err := ioutil.ReadFile(filepath)
	if err != nil {
		return nil, err
	}
	config := &Config{}
	err = json.Unmarshal(configFile, config)
	if err != nil {
		return nil, err
	}
	
	// Set default values if not specified
	if config.AdminConf.ListenURL == "" {
		config.AdminConf.ListenURL = "127.0.0.1:8080"
	}
	if config.DBName == "" {
		config.DBName = "sqlite3"
	}
	if config.DBPath == "" {
		config.DBPath = "products.db"
	}
	if config.Logging.Level == "" {
		config.Logging.Level = "info"
	}
	
	return config, nil
}

// ServerTimeoutConfig holds timeout configurations for the server
type ServerTimeoutConfig struct {
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}
