package ledger

import (
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"
)

// openTestDB подключает тесты к отдельной базе из TEST_DATABASE_URL.
// Без переменной тест пропускается, чтобы unit-тесты не требовали PostgreSQL.
func openTestDB(t *testing.T) {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping PostgreSQL integration test")
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		t.Fatalf("db.Ping() error = %v", err)
	}
	if _, err := db.Exec("TRUNCATE budgets, expenses RESTART IDENTITY"); err != nil {
		_ = db.Close()
		t.Fatalf("prepare test DB (did you apply goose migrations?): %v", err)
	}

	previous := DB
	DB = db
	t.Cleanup(func() {
		_, _ = db.Exec("TRUNCATE budgets, expenses RESTART IDENTITY")
		DB = previous
		_ = db.Close()
	})
}

func TestTransactionValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		tx      Transaction
		wantErr bool
	}{
		{name: "valid", tx: Transaction{Amount: 100, Category: "еда"}, wantErr: false},
		{name: "zero amount", tx: Transaction{Amount: 0, Category: "еда"}, wantErr: true},
		{name: "negative amount", tx: Transaction{Amount: -100, Category: "еда"}, wantErr: true},
		{name: "empty category", tx: Transaction{Amount: 100, Category: ""}, wantErr: true},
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
		b       Budget
		wantErr bool
	}{
		{name: "valid", b: Budget{Limit: 100, Category: "еда"}, wantErr: false},
		{name: "zero limit", b: Budget{Limit: 0, Category: "еда"}, wantErr: true},
		{name: "negative limit", b: Budget{Limit: -100, Category: "еда"}, wantErr: true},
		{name: "empty category", b: Budget{Limit: 100, Category: ""}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.b.Validate()
			if (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestBudgetLimit(t *testing.T) {
	openTestDB(t)

	wantErr := ErrBudgetExceeded
	if err := SetBudget(Budget{Category: "еда", Limit: 5000}); err != nil {
		t.Fatalf("SetBudget() error = %v", err)
	}

	if err := AddTransaction(Transaction{
		Amount:      3000,
		Category:    "еда",
		Description: "транзакция",
		Date:        time.Now(),
	}); err != nil {
		t.Fatalf("first AddTransaction() error = %v", err)
	}

	err := AddTransaction(Transaction{
		Amount:      2500,
		Category:    "еда",
		Description: "транзакция",
		Date:        time.Now(),
	})

	if !errors.Is(err, wantErr) {
		t.Errorf("AddTransaction() error = %v, wantErr %v", err, wantErr)
	}

	txs, err := ListTransactions()
	if err != nil {
		t.Fatalf("ListTransactions() error = %v", err)
	}
	if len(txs) != 1 {
		t.Errorf("len(ListTransactions()) = %v, want %v", len(txs), 1)
	}
}
