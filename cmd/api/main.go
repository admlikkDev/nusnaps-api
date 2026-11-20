package main

import (
	"backend/config"
	"backend/internal/routes"
	"log"
	
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: file .env tidak ditemukan")
	}
	// 1. Hubungkan ke database
	config.ConnectDatabase()

	// 2. Jalankan router Gin
	routes.AppRoutes()
}