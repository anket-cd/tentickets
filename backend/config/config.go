package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port       string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
	CORSOrigin string
	Seed       SeedConfig
}

type SeedConfig struct {
	OnStartup     bool
	AdminName     string
	AdminUsername string
	AdminEmail    string
	AdminPassword string
	SampleData    bool
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Port:       getEnv("PORT", "8080"),
		DBHost:     getEnv("DB_HOST", "127.0.0.1"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "tenticket"),
		JWTSecret:  getEnv("JWT_SECRET", "tenticket-dev-secret-change-me"),
		CORSOrigin: getEnv("CORS_ORIGIN", "http://localhost:3000"),
		Seed: SeedConfig{
			OnStartup:     getEnvBool("SEED_ON_STARTUP", true),
			AdminName:     getEnv("ADMIN_FULL_NAME", "Admin User"),
			AdminUsername: getEnv("ADMIN_USERNAME", "admin"),
			AdminEmail:    getEnv("ADMIN_EMAIL", "admin@example.com"),
			AdminPassword: os.Getenv("ADMIN_PASSWORD"),
			SampleData:    getEnvBool("SEED_SAMPLE_DATA", false),
		},
	}

	return cfg, nil
}

func (c *Config) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&loc=Local",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
}

func (s SeedConfig) ValidateForBootstrap() error {
	if strings.TrimSpace(s.AdminUsername) == "" {
		return fmt.Errorf("ADMIN_USERNAME is required when SEED_ON_STARTUP=true")
	}
	if strings.TrimSpace(s.AdminEmail) == "" {
		return fmt.Errorf("ADMIN_EMAIL is required when SEED_ON_STARTUP=true")
	}
	if len(s.AdminPassword) < 8 {
		return fmt.Errorf("ADMIN_PASSWORD is required (min 8 chars) in .env")
	}
	return nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if v == "" {
		return fallback
	}
	return v == "1" || v == "true" || v == "yes"
}
