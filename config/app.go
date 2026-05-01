package config

import "os"

type AppConfig struct {
	HTTPPort string
	AppEnv   string
}

func LoadAppConfig() AppConfig {
	return AppConfig{
		HTTPPort: getEnv("APP_PORT", "8080"),
		AppEnv:   getEnv("APP_ENV", "development"),
	}
}

type LogConfig struct {
	Level string
}

func LoadLogConfig() LogConfig {
	return LogConfig{
		Level: getEnv("LOG_LEVEL", "info"),
	}
}

func IsProduction() bool {
	return os.Getenv("APP_ENV") == "production"
}
