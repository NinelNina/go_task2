package ledger

import (
	"errors"
	"time"
)

var ErrBudgetExceeded = errors.New("budget exceeded")

type Transaction struct {
	ID          int
	Amount      float64
	Category    string
	Description string
	Date        time.Time
}

func (tx Transaction) Validate() error {
	if tx.Amount <= 0 {
		return errors.New("amount must be greater than zero")
	}
	if tx.Category == "" {
		return errors.New("category cannot be empty")
	}
	return nil
}

var transactions []Transaction

func AddTransaction(tx Transaction) error {
	if err := tx.Validate(); err != nil {
		return err
	}
	budget, exists := budgets[tx.Category]
	if exists {
		expensesAmount := tx.Amount
		for _, transaction := range transactions {
			if transaction.Category == tx.Category {
				expensesAmount += transaction.Amount
			}
		}
		if expensesAmount > budget.Limit {
			return ErrBudgetExceeded
		}
	}

	tx.ID = len(transactions) + 1
	transactions = append(transactions, tx)
	return nil
}

func ListTransactions() ([]Transaction, error) {
	rows, err := DB.Query("SELECT id, amount, category, description, date FROM expenses ORDER BY date DESC, id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	transactionsList := make([]Transaction, 0)
	for rows.Next() {
		var t Transaction
		if err := rows.Scan(&t.ID, &t.Amount, &t.Category, &t.Description, &t.Date); err != nil {
			return nil, err
		}
		transactionsList = append(transactionsList, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return transactionsList, nil
}
