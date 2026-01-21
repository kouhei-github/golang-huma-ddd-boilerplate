package di

import (
	"database/sql"
	"fmt"
	"log"
	"time"
	"your-girlfriend-golang/internal/api/middleware"
	"your-girlfriend-golang/internal/api/public/auth"
	"your-girlfriend-golang/internal/api/public/hello"
	"your-girlfriend-golang/internal/api/user/me"
	db "your-girlfriend-golang/internal/db/sqlc"
	"your-girlfriend-golang/internal/infrastructure/external"
	"your-girlfriend-golang/internal/infrastructure/repository"
	"your-girlfriend-golang/internal/utils"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type Container struct {
	HelloHandler          *hello.HelloHandler
	AuthMiddleware        *middleware.AuthMiddleware
	AuthenticationHandler *auth.AuthenticationHandler
	MeHandler             *me.MeHandler
}

func NewContainer() *Container {
	envConfig := utils.NewEnvConfig()

	dbHost := envConfig.GetDbHost()
	dbPort := envConfig.GetDbPort()
	dbUser := envConfig.GetDbUser()
	dbPassword := envConfig.GetDbPass()
	dbName := envConfig.GetDbName()
	sslMode := envConfig.GetDbSslMode()

	dbURL := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		dbHost, dbPort, dbUser, dbPassword, dbName, sslMode)

	sqlDB, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)

	if err := sqlDB.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	log.Printf("[Database]: Connected successfully to %s:%s/%s", dbHost, dbPort, dbName)

	sqlxDB := sqlx.NewDb(sqlDB, "postgres")
	queries := db.New(sqlxDB)

	helloService := hello.NewHelloService()
	helloHandler := hello.NewHelloHandler(helloService)

	jwtToken := external.NewSelfJwtAuth(envConfig)

	authMiddleware := middleware.NewAuthMiddleware(envConfig, queries, jwtToken)
	hashPasswordExternal := external.NewArgon2idHash()
	userRepository := repository.NewPostgresUserRepository(queries)
	emailExternal := external.NewEmailSmtpServer(envConfig)
	passwordResetTokenRepository := repository.NewPostgresPasswordResetTokenRepository(queries)
	authService := auth.NewAuthenticationService(hashPasswordExternal, userRepository, jwtToken, emailExternal, passwordResetTokenRepository)
	authHandler := auth.NewAuthenticationHandler(authService)

	meService := me.NewMeService(userRepository)
	meHandler := me.NewMeHandler(meService)

	return &Container{
		HelloHandler:          helloHandler,
		AuthMiddleware:        authMiddleware,
		AuthenticationHandler: authHandler,
		MeHandler:             meHandler,
	}
}

func (c *Container) Close() error {
	return nil
}
