package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	AppName       string
	Debug         bool
	DatabaseURL   string
	CORSOrigins   string
	StoragePath   string
	UploadsPath   string
	ProcessedPath string
	CookiesPath   string
	MaxFileSize   int64
	OpenAIKey     string
	WhisperModel  string
}

var Settings *Config

func Init() {
	storagePath := getEnv("STORAGE_PATH", "./storage")

	// Convert to absolute path if relative
	if !filepath.IsAbs(storagePath) {
		absPath, err := filepath.Abs(storagePath)
		if err == nil {
			storagePath = absPath
		}
	}

	Settings = &Config{
		AppName:       getEnv("APP_NAME", "Video AI Summarizer"),
		Debug:         getEnv("DEBUG", "true") == "true",
		DatabaseURL:   getEnv("DATABASE_URL", "vedio_summan.db"),
		CORSOrigins:   getEnv("CORS_ORIGINS", "http://localhost:3000,http://localhost:5173"),
		StoragePath:   storagePath,
		UploadsPath:   filepath.Join(storagePath, "uploads"),
		ProcessedPath: filepath.Join(storagePath, "processed"),
		CookiesPath:   getCookiesPath(storagePath),
		MaxFileSize:   int64(2 * 1024 * 1024 * 1024), // 2GB
		OpenAIKey:     getEnv("OPENAI_API_KEY", ""),
		WhisperModel:  getEnv("WHISPER_MODEL", "whisper-1"),
	}

	// Ensure directories exist
	os.MkdirAll(Settings.UploadsPath, 0755)
	os.MkdirAll(Settings.ProcessedPath, 0755)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getCookiesPath returns the cookies directory path
// Uses COOKIES_PATH env var if set, otherwise uses cookies folder relative to storage
func getCookiesPath(storagePath string) string {
	if cookiesPath := os.Getenv("COOKIES_PATH"); cookiesPath != "" {
		return cookiesPath
	}
	// Default: cookies directory is at the same level as storage folder
	// storagePath is typically ./storage or E:/path/to/vedio-summan/storage
	// We want E:/path/to/vedio-summan/cookies (parallel to storage folder)
	parentDir := filepath.Dir(storagePath)
	return filepath.Join(parentDir, "cookies")
}
