package main

import (
	"ledger"
	"log"
)

func main() {
	if err := ledger.InitDB(); err != nil {
		log.Fatalf("Не удалось подключиться к базе данных: %v", err)
	}
	defer ledger.DB.Close()
}
