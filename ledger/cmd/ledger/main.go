package main

import (
	"ledger"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	if err := ledger.InitDB(); err != nil {
		log.Fatalf("Не удалось подключиться к базе данных: %v", err)
	}
	defer ledger.DB.Close()

	if err := ledger.InitRedis(); err != nil {
		log.Fatalf("Не удалось подключиться к Redis: %v", err)
	}
	defer ledger.RDB.Close()

}
