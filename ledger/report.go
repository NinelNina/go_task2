package ledger

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type ReportSummary struct {
	From       string             `json:"from"`
	To         string             `json:"to"`
	Total      float64            `json:"total"`
	ByCategory map[string]float64 `json:"by_category"`
}

func GetReportSummary(ctx context.Context, from, to string) (ReportSummary, error) {
	key := fmt.Sprintf("report:summary:%s:%s", from, to)

	var summary ReportSummary
	val, err := RDB.Get(ctx, key).Result()
	if err == nil {
		if err = json.Unmarshal([]byte(val), &summary); err == nil {
			return summary, nil
		}
	} else if !errors.Is(err, redis.Nil) {
		return ReportSummary{}, err
	}

	rows, err := DB.Query("SELECT category, COALESCE(SUM(amount), 0)\nFROM expenses\nWHERE date >= $1 AND date <= $2\nGROUP BY category", from, to)
	if err != nil {
		return ReportSummary{}, err
	}
	defer rows.Close()

	summary = ReportSummary{
		From:       from,
		To:         to,
		ByCategory: make(map[string]float64),
	}

	for rows.Next() {
		var category string
		var sum float64
		if err := rows.Scan(&category, &sum); err != nil {
			return ReportSummary{}, err
		}
		summary.ByCategory[category] = sum
		summary.Total += sum
	}

	if err := rows.Err(); err != nil {
		return ReportSummary{}, err
	}

	if data, err := json.Marshal(summary); err == nil {
		_ = RDB.Set(ctx, key, data, 30*time.Second).Err()
	}

	return summary, nil
}
