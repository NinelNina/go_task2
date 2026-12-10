package main

import (
	"context"
	"gateway/internal/api"
	"ledger/app"
	"log"
	"net/http"
)

func main() {
	svc, closeFn, err := app.New(context.Background())
	if err != nil {
		log.Fatalf("Failed to initialize Ledger: %v", err)
	}
	defer func() {
		if err := closeFn(); err != nil {
			log.Printf("Failed to close Ledger resources: %v", err)
		}
	}()

	log.Println("Gateway listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", api.NewRouter(svc)))
}
