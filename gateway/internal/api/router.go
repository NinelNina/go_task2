package api

import (
	"fmt"
	"ledger/service"
	"net/http"
)

func pingHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "pong")
}

func NewRouter(svc service.Service) http.Handler {
	h := NewHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", pingHandler)
	mux.HandleFunc("POST /api/transactions", h.CreateTransaction)
	mux.HandleFunc("GET /api/transactions", h.ListTransactions)
	mux.HandleFunc("POST /api/budgets", h.CreateBudget)
	mux.HandleFunc("GET /api/budgets", h.ListBudgets)
	mux.HandleFunc("GET /api/reports/summary", h.GetReportSummary)

	return Logging(mux)
}
