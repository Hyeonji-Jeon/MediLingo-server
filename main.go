package main

import (
	"errors"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"medilingo/backend/common/database"
	"medilingo/backend/router"
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal("Could not load .env. Check the file permissions and KEY=VALUE format.")
	}
	if err := database.InitDatabase(); err != nil {
		log.Fatal("MariaDB connection failed. Check DB_HOST, DB_PORT, DB_USER, DB_NAME and DB_PASSWORD.")
	}
	engine := gin.Default()
	router.Init(engine)
	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	if err := engine.Run(address); err != nil {
		log.Fatal(err)
	}
}
