package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"
	_ "time/tzdata"

	"medilingo/backend/common/database"
)

const googleUsageProvider = "google_basic_nmt"
const maxMonthlyCharacters = 450_000

var ErrMonthlyLimit = errors.New("monthly translation character limit reached")
var ErrUsageUnavailable = errors.New("translation usage cannot be safely recorded")
var pacificTime, pacificTimeError = time.LoadLocation("America/Los_Angeles")

type monthlyBudget struct {
	limit int
	write func(context.Context, string, int64, int, int) error
}

func (b monthlyBudget) reserve(ctx context.Context, now time.Time, characters int) error {
	if characters < 1 || b.limit < 1 || b.limit > maxMonthlyCharacters || b.write == nil || pacificTimeError != nil {
		return ErrUsageUnavailable
	}
	if characters > b.limit {
		return ErrMonthlyLimit
	}
	month := now.In(pacificTime).Format("2006-01")
	if now.Add(googleTimeout).In(pacificTime).Format("2006-01") != month {
		return ErrUsageUnavailable
	}
	return b.write(ctx, month, now.Unix(), characters, b.limit)
}

func writeMonthlyUsage(ctx context.Context, month string, timestamp int64, characters, limit int) error {
	db, cancel := database.GetDBInstance()
	defer cancel()
	pool, err := db.DB()
	if err != nil {
		return ErrUsageUnavailable
	}
	return reserveMonthlyUsage(ctx, pool, month, timestamp, characters, limit)
}

func reserveMonthlyUsage(ctx context.Context, db *sql.DB, month string, timestamp int64, characters, limit int) error {
	return reserveProviderUsage(ctx, db, googleUsageProvider, month, timestamp, characters, limit)
}

func reserveProviderUsage(ctx context.Context, db *sql.DB, provider, month string, timestamp int64, characters, limit int) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return ErrUsageUnavailable
	}
	defer tx.Rollback()

	// Creating the month row and checking capacity are one transaction. The
	// conditional UPDATE checks the current row while holding its write lock.
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO translation_monthly_usage (provider, usage_month, reserved_chars, reg_at, mod_at)
		VALUES (?, ?, 0, ?, ?)
		ON DUPLICATE KEY UPDATE provider = VALUES(provider)`,
		provider, month, timestamp, timestamp); err != nil {
		return ErrUsageUnavailable
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE translation_monthly_usage
		SET reserved_chars = reserved_chars + ?, mod_at = ?
		WHERE provider = ? AND usage_month = ? AND reserved_chars <= ?`,
		characters, timestamp, provider, month, limit-characters)
	if err != nil {
		return ErrUsageUnavailable
	}
	affected, err := result.RowsAffected()
	if err != nil || affected > 1 {
		return ErrUsageUnavailable
	}
	if affected == 0 {
		return ErrMonthlyLimit
	}
	// A failed or unconfirmed commit must never permit a provider call.
	if tx.Commit() != nil {
		return ErrUsageUnavailable
	}
	return nil
}
