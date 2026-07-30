package database

import (
	"database/sql"
	"log"
	"time"
)

func Connectwithretry(dsn string) (*sql.DB, error) {
	var db *sql.DB
	var err error
	maxRetries := 5
	backaff := 2 * time.Second

	for i := 1; i <= maxRetries; i++ {
		log.Printf("COnnection database %d /%d..", i, maxRetries)
		db, err = sql.Open("mysql", dsn)
		if err == nil {
			err = db.Ping()
			if err == nil {
				log.Printf("Successfully connected to databse")
				db.SetMaxOpenConns(25)
				db.SetMaxIdleConns(25)
				db.SetConnMaxLifetime(5 * time.Minute)

				return db, nil
			}
		}
		log.Printf("Database connection failed: %v. Retrying is %v...", err, backaff)
		time.Sleep(backaff)
		backaff *= 2

	}
	return nil, err

}
