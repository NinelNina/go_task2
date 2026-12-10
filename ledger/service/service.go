package service

import (
	"context"
	"errors"
	"fmt"
	"ledger/domain"
	"time"
)

const reportCacheTTL = 30 * time.Second

type (
	Budget          = domain.Budget
	Transaction     = domain.Transaction
	ReportSummary   = domain.ReportSummary
	ValidationError = domain.ValidationError
)

var ErrBudgetExceeded = domain.ErrBudgetExceeded

type Service interface {
	SetBudget(ctx context.Context, budget Budget) error
	ListBudgets(ctx context.Context) ([]Budget, error)
	AddTransaction(ctx context.Context, transaction Transaction) (Transaction, error)
	ListTransactions(ctx context.Context) ([]Transaction, error)
	GetReportSummary(ctx context.Context, from, to string) (ReportSummary, error)
}

type service struct {
	budgets  domain.BudgetRepository
	expenses domain.ExpenseRepository
	cache    domain.ReportCache
}

var _ Service = (*service)(nil)

func New(budgets domain.BudgetRepository, expenses domain.ExpenseRepository, cache domain.ReportCache) Service {
	return &service{
		budgets:  budgets,
		expenses: expenses,
		cache:    cache,
	}
}

func (s *service) SetBudget(ctx context.Context, budget Budget) error {
	if err := budget.Validate(); err != nil {
		return err
	}
	return s.budgets.Upsert(ctx, budget)
}

func (s *service) ListBudgets(ctx context.Context) ([]Budget, error) {
	return s.budgets.List(ctx)
}

func (s *service) AddTransaction(ctx context.Context, transaction Transaction) (Transaction, error) {
	if err := transaction.Validate(); err != nil {
		return Transaction{}, err
	}

	budget, err := s.budgets.GetByCategory(ctx, transaction.Category)
	switch {
	case err == nil:
		spent, err := s.expenses.SumByCategory(ctx, transaction.Category)
		if err != nil {
			return Transaction{}, err
		}
		if spent+transaction.Amount > budget.Limit {
			return Transaction{}, domain.ErrBudgetExceeded
		}
	case errors.Is(err, domain.ErrNotFound):
	default:
		return Transaction{}, err
	}

	return s.expenses.Add(ctx, transaction)
}

func (s *service) ListTransactions(ctx context.Context) ([]Transaction, error) {
	return s.expenses.List(ctx)
}

func (s *service) GetReportSummary(ctx context.Context, from, to string) (ReportSummary, error) {
	key := fmt.Sprintf("report:summary:%s:%s", from, to)

	cached, found, err := s.cache.Get(ctx, key)
	if err != nil {
		return ReportSummary{}, err
	}
	if found {
		return cached, nil
	}

	byCategory, err := s.expenses.SumByCategoryBetween(ctx, from, to)
	if err != nil {
		return ReportSummary{}, err
	}

	summary := ReportSummary{
		From:       from,
		To:         to,
		ByCategory: byCategory,
	}
	for _, sum := range byCategory {
		summary.Total += sum
	}

	_ = s.cache.Set(ctx, key, summary, reportCacheTTL)

	return summary, nil
}
