package main

import (
	"log"
	"os"

	"github.com/jaros1av/final-project/internal/config"
	"github.com/jaros1av/final-project/internal/db"
	"github.com/jaros1av/final-project/internal/server"
	"github.com/joho/godotenv"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile)

	if err := godotenv.Load(); err != nil {
		logger.Println("env file not found")
	}

	conf := config.Load() //читаем из .env

	if err := db.Init(conf.DBFile); err != nil {
		logger.Fatalf("db init: %v", err)
	}

	defer func() {
		if err := db.Close(); err != nil {
			logger.Printf("db close: %v", err)
		}
	}()

	srv := server.InitServer(logger, conf)

	logger.Printf("starting server on :%s", conf.Port)
	if err := srv.Http.ListenAndServe(); err != nil {
		logger.Fatalf("failed start server: %v", err)
	}
}
