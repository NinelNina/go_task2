package main

import (
	"gateway/internal/api"
	"ledger"
	"log"
	"net/http"
)

func main() {
	log.Println("Gateway listening on :8080")
	ledger.InitDB()
	ledger.InitRedis()
	log.Fatal(http.ListenAndServe(":8080", api.NewRouter()))
}
