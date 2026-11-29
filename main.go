package main

import (
	"errors"
	"log"
	"net"
	"os"
	"strings"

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
		log.Fatal("Database connection failed. Check DB_MODE, DB_HOST, DB_PORT, DB_USER, DB_NAME and DB_PASSWORD.")
	}
	engine := gin.Default()
	router.Init(engine)
	if err := engine.Run(listenAddress()); err != nil {
		log.Fatal(err)
	}
}

func listenAddress() string {
	if port := strings.TrimSpace(os.Getenv("PORT")); port != "" {
		return net.JoinHostPort("0.0.0.0", port)
	}
	if address := os.Getenv("HTTP_ADDR"); address != "" {
		return address
	}
	return "127.0.0.1:8080"
}
