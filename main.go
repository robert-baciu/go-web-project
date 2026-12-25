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

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET environment variable is required")
	}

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

	authSvc := service.NewAuthService(userRepo, []byte(jwtSecret))
	authHandler := handler.NewAuthHandler(authSvc)

	r.POST("/auth/register", authHandler.Register)
	r.POST("/auth/login", authHandler.Login)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

// TODO: src/ directory
