package api

import (
	"ledger/service"
	"time"
)

type CreateTransactionRequest struct {
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Date        string  `json:"date"`
}

type TransactionResponse struct {
	ID          int     `json:"id"`
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Date        string  `json:"date"`
}

type CreateBudgetRequest struct {
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
}

type BudgetResponse struct {
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
}

type ReportSummaryResponse struct {
	From       string             `json:"from"`
	To         string             `json:"to"`
	Total      float64            `json:"total"`
	ByCategory map[string]float64 `json:"by_category"`
}

func ToTransaction(tReq CreateTransactionRequest) (service.Transaction, error) {
	parsedDate, err := time.Parse("2006-01-02", tReq.Date)
	if err != nil {
		return service.Transaction{}, err
	}

	return service.Transaction{
		Category:    tReq.Category,
		Amount:      tReq.Amount,
		Description: tReq.Description,
		Date:        parsedDate,
	}, nil
}

func FromTransaction(t service.Transaction) TransactionResponse {
	return TransactionResponse{
		ID:          t.ID,
		Amount:      t.Amount,
		Category:    t.Category,
		Description: t.Description,
		Date:        t.Date.Format("2006-01-02"),
	}
}

func ToBudget(bReq CreateBudgetRequest) service.Budget {
	return service.Budget{
		Category: bReq.Category,
		Limit:    bReq.Limit,
	}
}

func FromBudget(b service.Budget) BudgetResponse {
	return BudgetResponse{
		Category: b.Category,
		Limit:    b.Limit,
	}
}

func FromReportSummary(s service.ReportSummary) ReportSummaryResponse {
	return ReportSummaryResponse{
		From:       s.From,
		To:         s.To,
		Total:      s.Total,
		ByCategory: s.ByCategory,
	}
}
