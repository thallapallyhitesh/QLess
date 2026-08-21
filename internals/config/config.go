package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	
)

type Config struct{
	PORT string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	JWTSecret string
}

func Load() *Config {
	err:= godotenv.Load()
	if err!=nil{
		log.Println("Error loading .env file")
	}

	return &Config{
		PORT:os.Getenv("PORT"),

		DBHost: os.Getenv("DB_HOST"),
		DBPort: os.Getenv("DB_PORT"),
		DBUser: os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName: os.Getenv("DB_NAME"),
		DBSSLMode: os.Getenv("DB_SSLMODE"),
		
		JWTSecret: os.Getenv("JWT_SECRET"),
	}

}