package ledger

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

type Budget struct {
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
}

func (b Budget) Validate() error {
	if b.Limit <= 0 {
		return errors.New("limit must be greater than zero")
	}
	if b.Category == "" {
		return errors.New("category cannot be empty")
	}
	return nil
}

func SetBudget(b Budget) error {
	if err := b.Validate(); err != nil {
		return err
	}

	_, err := DB.Exec("INSERT INTO budgets (category, limit_amount) "+
		"VALUES ($1, $2) "+
		"ON CONFLICT(category) DO UPDATE SET limit_amount = EXCLUDED.limit_amount",
		b.Category, b.Limit)
	if err != nil {
		return err
	}

	return nil
}

func LoadBudgets(r io.Reader) error {
	decoder := json.NewDecoder(r)
	var loadedBudgets []Budget
	err := decoder.Decode(&loadedBudgets)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}

	for _, budget := range loadedBudgets {
		if err := SetBudget(budget); err != nil {
			return err
		}
	}
	return nil
}

func ListBudgets() ([]Budget, error) {
	rows, err := DB.Query("SELECT category, limit_amount FROM budgets ORDER BY category")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	budgetsList := make([]Budget, 0)
	for rows.Next() {
		var b Budget
		if err := rows.Scan(&b.Category, &b.Limit); err != nil {
			return nil, err
		}
		budgetsList = append(budgetsList, b)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return budgetsList, nil
}
