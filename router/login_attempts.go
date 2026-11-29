package router

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/netip"
	"sync/atomic"
	"time"

	"gorm.io/gorm"
	"medilingo/backend/common/database"
)

const loginWindow = 15 * time.Minute
const loginIPLimit = 5
const loginGlobalLimit = 100

var errLoginLimited = errors.New("login attempt limit reached")

type loginAttempts struct {
	db          func() (*gorm.DB, context.CancelFunc)
	namespace   string
	nextCleanup atomic.Int64
}

type loginAttempt struct {
	AttemptKey   string
	AttemptCount int
	ExpiresAt    int64
}

// reserve debits the budget before password verification so concurrent work cannot
// exceed it. The returned function restores the debit on successful authentication.
func (s *loginAttempts) reserve(ctx context.Context, ip string, key []byte) (func() error, error) {
	globalKey, ipKey, err := s.bucketKeys(ip, key)
	if err != nil {
		return nil, err
	}

	db, cancel := s.db()
	defer cancel()
	db = db.WithContext(ctx)
	var used [2]loginAttempt
	err = db.Transaction(func(tx *gorm.DB) error {
		var now int64
		if err := tx.Raw("SELECT UNIX_TIMESTAMP()").Row().Scan(&now); err != nil {
			return err
		}
		expires := now + int64(loginWindow.Seconds())
		for index, bucket := range []struct {
			key   string
			limit int
		}{{globalKey, loginGlobalLimit}, {ipKey, loginIPLimit}} {
			// Upsert takes the write lock. Both buckets are locked in the same order.
			if err := tx.Exec(`
				INSERT INTO login_attempts (attempt_key, attempt_count, expires_at)
				VALUES (?, 1, ?)
				ON DUPLICATE KEY UPDATE
					attempt_count = IF(expires_at <= ?, 1, attempt_count + 1),
					expires_at = IF(expires_at <= ?, VALUES(expires_at), expires_at)`,
				bucket.key, expires, now, now).Error; err != nil {
				return err
			}
			var row loginAttempt
			if err := tx.Raw(`SELECT attempt_key, attempt_count, expires_at
				FROM login_attempts WHERE attempt_key = ? FOR UPDATE`, bucket.key).
				Row().Scan(&row.AttemptKey, &row.AttemptCount, &row.ExpiresAt); err != nil {
				return err
			}
			if row.AttemptCount > bucket.limit {
				return errLoginLimited
			}
			used[index] = row
		}
		return nil
	})
	s.cleanup(db)
	if err != nil {
		return nil, err
	}
	return func() error {
		ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		db, cancel := s.db()
		defer cancel()
		return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			for _, row := range used {
				if err := tx.Exec(`UPDATE login_attempts SET attempt_count = attempt_count - 1
					WHERE attempt_key = ? AND expires_at = ? AND attempt_count > 0`,
					row.AttemptKey, row.ExpiresAt).Error; err != nil {
					return err
				}
			}
			return nil
		})
	}, nil
}

func (s *loginAttempts) bucketKeys(ip string, key []byte) (string, string, error) {
	address, err := netip.ParseAddr(ip)
	if err != nil {
		return "", "", err
	}
	address = address.Unmap()
	scope := address.String()
	if address.Is6() {
		scope = netip.PrefixFrom(address, 64).Masked().String()
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(s.namespace + ":ip:" + scope))
	ipKey := fmt.Sprintf("%x", mac.Sum(nil))
	globalKey := fmt.Sprintf("%x", sha256.Sum256([]byte(s.namespace+":global")))
	return globalKey, ipKey, nil
}

func (s *loginAttempts) cleanup(db *gorm.DB) {
	now := time.Now().Unix()
	next := s.nextCleanup.Load()
	if now < next || !s.nextCleanup.CompareAndSwap(next, now+60) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	db.WithContext(ctx).Exec("DELETE FROM login_attempts WHERE expires_at <= UNIX_TIMESTAMP() ORDER BY expires_at LIMIT 200")
}

func newLoginAttempts() *loginAttempts {
	return &loginAttempts{db: database.GetDBInstance, namespace: "medilingo-login-v1"}
}
