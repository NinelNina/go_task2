package domain

import "time"

type Transaction struct {
	ID          int
	Amount      float64
	Category    string
	Description string
	Date        time.Time
}

func (tx Transaction) Validate() error {
	if tx.Amount <= 0 {
		return ValidationError{Message: "amount must be greater than zero"}
	}
	if tx.Category == "" {
		return ValidationError{Message: "category cannot be empty"}
	}
	return nil
}
