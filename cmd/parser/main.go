package main

import (
	"context"
	"math/rand"
	"parser/config"
	"parser/internal/database"
	"time"

	"github.com/joho/godotenv"

	"log"
	"parser/internal/service"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file", err)
	}

	db, err := database.New(config.DbUrl)
	if err != nil {
		log.Fatal("Failed to init storage", err)
	}

	parser := service.NewSearcher(db)
	parser.NewBrowser()
	defer parser.Shutdown()

	for {
		ctx := context.Background()
		if err := parser.Search(ctx); err != nil {
			log.Println(err)
		}

		mins := 10 + rand.Intn(6)
		time.Sleep(time.Duration(mins) * time.Minute)
	}
}
