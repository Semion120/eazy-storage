package config

import (
	"encoding/json"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
    Port string `json:"PORT"`
    BasePath string `json:"BASE_PATH"`
    MaxUploadSize int64 `json:"MAX_UPLOAD_SIZE"`
    BackupInterval string `json:"BACKUP_INTERVAL"`
    LogLevel string `json:"LOG_LEVEL"`
}

var cfg *Config

func GetConfig() *Config {
    if cfg != nil {
        return cfg
    }

    loadEnvVars()
    cfg = loadFromDefault()
    overrideWithEnv()

    return cfg
}

// loadEnvVars загружает переменные окружения из .env файла
func loadEnvVars() {
    if _, err := os.Stat(".env"); !os.IsNotExist(err) {
        if err := godotenv.Load(); err != nil {
            log.Fatal("Error loading .env file:", err)
        }
    }
}

// loadFromDefault создает конфигурацию с дефолтными значениями
func loadFromDefault() *Config {
    defaultCfg := &Config{
        Port:           "8080",
        BasePath:       "./uploads/",
        MaxUploadSize:  10 << 20, // 10MB
        BackupInterval: "24h",
        LogLevel:       "info",
    }

    return defaultCfg
}

// overrideWithEnv переопределяет значения из переменных окружения
func overrideWithEnv() {
    envPort := os.Getenv("PORT")
    if envPort != "" {
        cfg.Port = envPort
    }

    envBasePath := os.Getenv("BASE_PATH")
    if envBasePath != "" {
        cfg.BasePath = envBasePath
    }

    envMaxUploadSizeStr := os.Getenv("MAX_UPLOAD_SIZE")
    if envMaxUploadSizeStr != "" {
        maxUploadSize, _ := strconv.ParseInt(envMaxUploadSizeStr, 10, 64)
        cfg.MaxUploadSize = maxUploadSize
    }

    envBackupInterval := os.Getenv("BACKUP_INTERVAL")
    if envBackupInterval != "" {
        cfg.BackupInterval = envBackupInterval
    }

    envLogLevel := os.Getenv("LOG_LEVEL")
    if envLogLevel != "" {
        cfg.LogLevel = envLogLevel
    }
}

// LoadFromFile загружает конфигурацию из внешнего файла (при необходимости)
func LoadFromFile(filePath string) (*Config, error) {
    data, err := os.ReadFile(filePath)
    if err != nil {
        return nil, err
    }

    var conf Config
    if err := json.Unmarshal(data, &conf); err != nil {
        return nil, err
    }

    return &conf, nil
}