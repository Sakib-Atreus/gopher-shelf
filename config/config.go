package config

import (
	"log"
	"os"
)

var (
	JwtSecret string
	Port      string
)

func Load() {
	JwtSecret = os.Getenv("JWT_SECRET")
	if JwtSecret == "" {
		log.Println("WARNING: JWT_SECRET not set. Using default secret")
		JwtSecret = "super-secret"
	}

	Port = os.Getenv("PORT")
	if Port == "" {
		Port = "8080"
	}
}
