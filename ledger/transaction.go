package ledger

import (
	"database/sql"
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

func AddTransaction(tx Transaction) error {
	if err := tx.Validate(); err != nil {
		return err
	}

	var limit float64
	err := DB.QueryRow("SELECT limit_amount FROM budgets WHERE category = $1", tx.Category).Scan(&limit)
	if err == nil {
		var spent float64
		err = DB.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM expenses WHERE category = $1", tx.Category).Scan(&spent)
		if err != nil {
			return err
		}
		spent += tx.Amount
		if spent > limit {
			return ErrBudgetExceeded
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	_, err = DB.Exec("INSERT INTO expenses (amount, category, description, date) VALUES ($1, $2, $3, $4)", tx.Amount, tx.Category, tx.Description, tx.Date)

	if err != nil {
		return err
	}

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
