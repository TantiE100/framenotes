package main

import (
	"context"
	"log"

	"framenotes/internal/config"
	"framenotes/internal/database"
)

func main() {
	cfg := config.Load(".env")
	db, err := database.Open(context.Background(), cfg.DBFile)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	log.Printf("database ready at %s", cfg.DBFile)
}
