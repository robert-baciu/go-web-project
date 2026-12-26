package main

import (
	"embed"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
	"gorm.io/gorm"

	"bitswap/handler"
	"bitswap/middleware"
	"bitswap/repository"
	"bitswap/service"
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

func main() {
	_ = godotenv.Load()

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		log.Fatal("DB_PATH environment variable is required")
	}

	jwtSecretEnv := os.Getenv("JWT_SECRET")
	if jwtSecretEnv == "" {
		log.Fatal("JWT_SECRET environment variable is required")
	}
	jwtSecret := []byte(jwtSecretEnv)

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		TranslateError: true,
	})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get sql.DB: %v", err)
	}

	sqlDB.SetMaxOpenConns(1)

	goose.SetBaseFS(embedMigrations)
	if err := goose.SetDialect("sqlite3"); err != nil {
		log.Fatalf("failed to set goose dialect: %v", err)
	}
	if err := goose.Up(sqlDB, "migrations"); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	r := gin.Default()

	if err := r.SetTrustedProxies([]string{"127.0.0.1", "::1", "10.0.0.0/8"}); err != nil {
		log.Fatal(err)
	}

	userRepo := repository.NewUserRepository(db)
	listingRepo := repository.NewListingRepository(db)

	authSvc := service.NewAuthService(userRepo, jwtSecret)
	listingSvc := service.NewListingService(listingRepo)

	authHndl := handler.NewAuthHandler(authSvc)
	listingHndl := handler.NewListingHandler(listingSvc)

	auth := middleware.Auth(jwtSecret)

	r.POST("/auth/register", authHndl.Register)
	r.POST("/auth/login", authHndl.Login)
	r.GET("/auth/test", auth, authHndl.Test)

	// GET /listings
	r.POST("/listings", auth, listingHndl.Create)
	r.GET("/listings/:id", listingHndl.GetByID)
	// PATCH /listings/:id
	r.DELETE("/listings/:id", auth, listingHndl.Delete)

	// DELETE /users/me

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
