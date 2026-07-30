package main

import (
	"log"

	"github.com/Chintukr2004/gowallet/monolith/internal/config"
	"github.com/Chintukr2004/gowallet/monolith/internal/database"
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
}
