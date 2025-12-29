package main

import (
	"data-hub/internal/bootstrap"
	"log"

	"data-hub/internal/config"
	"data-hub/internal/route"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	_ = godotenv.Load()

	gin.SetMode(gin.ReleaseMode)

	db, err := gorm.Open(postgres.Open(config.DatabaseDSN()), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	r := gin.Default()

	// FIX proxy warning
	err = r.SetTrustedProxies(nil)
	if err != nil {
		log.Fatalf("failed to set trusted proxies: %v", err)
	}

	// register route
	route.RegisterBook(r, bootstrap.BookHandler(db))

	host := config.Env("APP_HOST", "127.0.0.1")
	port := config.Env("APP_PORT", "8080")

	addr := host + ":" + port
	log.Println("app started " + addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
