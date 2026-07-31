package main

import (
	"log"

	"github.com/Chintukr2004/gowallet/monolith/internal/config"
	"github.com/Chintukr2004/gowallet/monolith/internal/database"
	UserHandler "github.com/Chintukr2004/gowallet/monolith/internal/user/handler"
	UserRepository "github.com/Chintukr2004/gowallet/monolith/internal/user/repository"
	userService "github.com/Chintukr2004/gowallet/monolith/internal/user/service"

	"github.com/gin-gonic/gin"
)

func main() {
	log.Println("Starting monolith appllication")

	//1.  load configuration
	cfg := config.LoadConfig()

	db, err := database.ConnectWithRetry(cfg.DBDSN)
	if err != nil {
		log.Fatalf("Critical error : Could not connect to database after retries")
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

	log.Println("Server running on port 8080....")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Server failed to run: %v", err)
	}

}
