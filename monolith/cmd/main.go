package main

import (
	"log"

	"github.com/Chintukr2004/gowallet/monolith/internal/config"
	"github.com/Chintukr2004/gowallet/monolith/internal/database"
	"github.com/Chintukr2004/gowallet/monolith/internal/logger"
	UserHandler "github.com/Chintukr2004/gowallet/monolith/internal/user/handler"
	UserRepository "github.com/Chintukr2004/gowallet/monolith/internal/user/repository"
	userService "github.com/Chintukr2004/gowallet/monolith/internal/user/service"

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
	uSvc := userService.NewUserService(uRepo)
	uHandler := UserHandler.NewUserHandler(uSvc)

	//2. setup gin router
	r := gin.Default()

	//routes
	r.POST("/api/v1/users", uHandler.Register)
	r.GET("/api/v1/users/:id", uHandler.GetProfile)
	r.PUT("/api/v1/users/:id", uHandler.UpdateProfile)

	// start server

	logger.Log.Info("Server running on port 8080....")
	if err := r.Run(":8080"); err != nil {
		logger.Log.Error("Server failed to run", "error", err)
	}

}
