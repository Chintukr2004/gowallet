package main

import (
	"log"

	"github.com/Chintukr2004/gowallet/monolith/internal/config"
	"github.com/Chintukr2004/gowallet/monolith/internal/database"
	"github.com/Chintukr2004/gowallet/monolith/internal/logger"
	"github.com/Chintukr2004/gowallet/monolith/internal/middleware"
	userHandler "github.com/Chintukr2004/gowallet/monolith/internal/user/handler"
	UserRepository "github.com/Chintukr2004/gowallet/monolith/internal/user/repository"
	userService "github.com/Chintukr2004/gowallet/monolith/internal/user/service"
	walletHandler "github.com/Chintukr2004/gowallet/monolith/internal/wallet/handler"
	walletRepository "github.com/Chintukr2004/gowallet/monolith/internal/wallet/repository"
	walletService "github.com/Chintukr2004/gowallet/monolith/internal/wallet/service"
	"github.com/gin-gonic/gin"
)

func main() {

	logger.InitLogger()
	logger.Log.Info("Starting Monolith Wallet Application")

	//1.  load configuration
	cfg := config.LoadConfig()

	db, err := database.ConnectWithRetry(cfg.DBDSN)
	if err != nil {
		logger.Log.Error("Critical Error: Could not connect to database after retries", "error", err)
	}
	defer db.Close()

	log.Println("Application succesfully intialized")

	//1. Initiate layer
	uRepo := UserRepository.NewMySQLUserRepository(db)
	wRepo := walletRepository.NewMySQLWalletRepository(db)

	uSvc := userService.NewUserService(db, uRepo, wRepo)
	wSvc := walletService.NewWalletService(wRepo)

	uHandler := userHandler.NewUserHandler(uSvc)
	wHandler := walletHandler.NewWalletHandler(wSvc)

	//2. setup gin router
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.ErrorHandler())

	//Protected routes
	v1 := r.Group("/api/v1")
	{
		// Public routes
		v1.POST("/users/register", uHandler.Register)
		v1.POST("/users/login", uHandler.Login)
		// v1.POST("/users", uHandler.Register)
		// v1.GET("/users/:id", uHandler.GetProfile)
		// v1.PUT("/users/:id", uHandler.UpdateProfile)

		// Protected routes (requires valid JWT token)
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.GET("/users/me", uHandler.GetProfileMe)
			protected.GET("/wallets/me", wHandler.GetMyWallet)

		}
	}
	// start server

	logger.Log.Info("Server running on port 8080....")
	if err := r.Run(":8080"); err != nil {
		logger.Log.Error("Server failed to run", "error", err)
	}

}
