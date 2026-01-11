package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
)

type Env struct {
	AppEnv string
	AppPort string

	DBPort string
	DBHost string
	DBUser string
	DBPass string
	DBName string
}

var ENV Env

func LoadEnv() {
	// load .env (optional in production)
	_ = godotenv.Load()

	ENV = Env{
		AppEnv:  getEnv("APP_ENV"),
		AppPort: getEnv("APP_PORT"),

		DBHost: getEnv("DB_HOST"),
		DBPort: getEnv("DB_PORT"),
		DBUser: getEnv("DB_USER"),
		DBPass: os.Getenv("DB_PASS"), // boleh kosong
		DBName: getEnv("DB_NAME"),
	}
}

func getEnv(key string) string {
	value , exists := os.LookupEnv(key)

	if value == "" && !exists {
		log.Fatalf("ENV %s is required", key)
	}

	return value
}
