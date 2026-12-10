package main

import (
	"context"
	"ledger/app"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	_, closeFn, err := app.New(context.Background())
	if err != nil {
		log.Fatalf("Не удалось инициализировать Ledger: %v", err)
	}
	if err := closeFn(); err != nil {
		log.Printf("Не удалось закрыть ресурсы Ledger: %v", err)
	}
}
