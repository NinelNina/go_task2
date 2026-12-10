package ledger

import (
	"context"
	"errors"
	"ledger/domain"
	"ledger/service"
	"testing"
	"time"
)

type testBudgetRepository struct {
	budgets map[string]domain.Budget
}

func newTestBudgetRepository() *testBudgetRepository {
	return &testBudgetRepository{budgets: make(map[string]domain.Budget)}
}

func (r *testBudgetRepository) Upsert(_ context.Context, budget domain.Budget) error {
	r.budgets[budget.Category] = budget
	return nil
}

func (r *testBudgetRepository) GetByCategory(_ context.Context, category string) (domain.Budget, error) {
	budget, ok := r.budgets[category]
	if !ok {
		return domain.Budget{}, domain.ErrNotFound
	}
	return budget, nil
}

func (r *testBudgetRepository) List(_ context.Context) ([]domain.Budget, error) {
	budgets := make([]domain.Budget, 0, len(r.budgets))
	for _, budget := range r.budgets {
		budgets = append(budgets, budget)
	}
	return budgets, nil
}

type testExpenseRepository struct {
	transactions []domain.Transaction
	nextID       int
}

func (r *testExpenseRepository) Add(_ context.Context, transaction domain.Transaction) (domain.Transaction, error) {
	r.nextID++
	transaction.ID = r.nextID
	r.transactions = append(r.transactions, transaction)
	return transaction, nil
}

func (r *testExpenseRepository) List(_ context.Context) ([]domain.Transaction, error) {
	result := make([]domain.Transaction, len(r.transactions))
	copy(result, r.transactions)
	return result, nil
}

func (r *testExpenseRepository) SumByCategory(_ context.Context, category string) (float64, error) {
	var sum float64
	for _, transaction := range r.transactions {
		if transaction.Category == category {
			sum += transaction.Amount
		}
	}
	return sum, nil
}

func (r *testExpenseRepository) SumByCategoryBetween(_ context.Context, from, to string) (map[string]float64, error) {
	fromDate, err := time.Parse("2006-01-02", from)
	if err != nil {
		return nil, err
	}
	toDate, err := time.Parse("2006-01-02", to)
	if err != nil {
		return nil, err
	}

	sums := make(map[string]float64)
	for _, transaction := range r.transactions {
		if transaction.Date.Before(fromDate) || transaction.Date.After(toDate) {
			continue
		}
		sums[transaction.Category] += transaction.Amount
	}
	return sums, nil
}

func TestTransactionValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		tx      domain.Transaction
		wantErr bool
	}{
		{name: "valid", tx: domain.Transaction{Amount: 100, Category: "еда"}, wantErr: false},
		{name: "zero amount", tx: domain.Transaction{Amount: 0, Category: "еда"}, wantErr: true},
		{name: "negative amount", tx: domain.Transaction{Amount: -100, Category: "еда"}, wantErr: true},
		{name: "empty category", tx: domain.Transaction{Amount: 100, Category: ""}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.tx.Validate()
			if (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestBudgetValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		budget  domain.Budget
		wantErr bool
	}{
		{name: "valid", budget: domain.Budget{Limit: 100, Category: "еда"}, wantErr: false},
		{name: "zero limit", budget: domain.Budget{Limit: 0, Category: "еда"}, wantErr: true},
		{name: "negative limit", budget: domain.Budget{Limit: -100, Category: "еда"}, wantErr: true},
		{name: "empty category", budget: domain.Budget{Limit: 100, Category: ""}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.budget.Validate()
			if (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestBudgetLimit(t *testing.T) {
	svc := service.New(newTestBudgetRepository(), &testExpenseRepository{}, nil)
	ctx := context.Background()

	if err := svc.SetBudget(ctx, service.Budget{Category: "еда", Limit: 5000}); err != nil {
		t.Fatalf("SetBudget() error = %v", err)
	}

	if _, err := svc.AddTransaction(ctx, service.Transaction{
		Amount:      3000,
		Category:    "еда",
		Description: "транзакция",
		Date:        time.Now(),
	}); err != nil {
		t.Fatalf("first AddTransaction() error = %v", err)
	}

	_, err := svc.AddTransaction(ctx, service.Transaction{
		Amount:      2500,
		Category:    "еда",
		Description: "транзакция",
		Date:        time.Now(),
	})
	if !errors.Is(err, service.ErrBudgetExceeded) {
		t.Errorf("AddTransaction() error = %v, wantErr %v", err, service.ErrBudgetExceeded)
	}

	transactions, err := svc.ListTransactions(ctx)
	if err != nil {
		t.Fatalf("ListTransactions() error = %v", err)
	}
	if len(transactions) != 1 {
		t.Errorf("len(ListTransactions()) = %v, want %v", len(transactions), 1)
	}
}
