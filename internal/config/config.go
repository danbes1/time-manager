package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         string
	DatabaseURL  string
	JWTSecret    string
	SMTPHost     string
	SMTPPort     string
	SMTPUser     string
	SMTPPassword string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		// log.Fatal(".env не найден")
		log.Println(".env не найден")
	}

	return &Config{
		Port:         getEnv("PORT", ":80"),
		DatabaseURL:  getEnv("DATABASE_URL", "postgres://user:password@localhost:5432/database?sslmode=disable"),
		JWTSecret:    getEnv("JWT_SECRET", "poo... poo... poo..."),
		SMTPHost:     getEnv("SMTP_HOST", ""),
		SMTPPort:     getEnv("SMTP_PORT", "587"),
		SMTPUser:     getEnv("SMTP_USER", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return os.ExpandEnv(value)
	}
	return os.ExpandEnv(fallback)

}
