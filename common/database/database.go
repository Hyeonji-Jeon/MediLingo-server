package database

import (
	"context"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var dbConn *gorm.DB

const (
	dbTimeout             = 60 * time.Second
	CardDetailsTable      = "card_details"
	CardTemplatesTable    = "card_templates"
	CardTranslationsTable = "card_translations"
	KoDisplayYnColumn     = "ko_display_yn"
	KoDisplayDisabled     = 0
	KoDisplayEnabled      = 1
)

func InitDatabase() error {
	host := strings.TrimSpace(os.Getenv("DB_HOST"))
	port := strings.TrimSpace(os.Getenv("DB_PORT"))
	user := strings.TrimSpace(os.Getenv("DB_USER"))
	dbname := strings.TrimSpace(os.Getenv("DB_NAME"))
	password := os.Getenv("DB_PASSWORD")
	if port == "" {
		port = "3306"
	}
	if host == "" || user == "" || dbname == "" {
		return fmt.Errorf("DB_HOST, DB_USER and DB_NAME are required")
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, password, net.JoinHostPort(host, port), dbname,
	)
	maxIdle, maxOpen := 100, 1024
	switch strings.ToLower(strings.TrimSpace(os.Getenv("DB_MODE"))) {
	case "", "mariadb":
	case "tidb":
		dsn += "&tls=true&timeout=5s"
		maxIdle, maxOpen = 2, 8
	default:
		return fmt.Errorf("DB_MODE must be mariadb or tidb")
	}

	var db *gorm.DB
	var err error

	for i := 0; i < 10; i++ {
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
		})

		if err == nil {
			break
		}

		time.Sleep(2 * time.Second)
	}

	if err != nil {
		return err
	}

	sqlDb, err := db.DB()
	if err != nil {
		return err
	}

	sqlDb.SetMaxIdleConns(maxIdle)
	sqlDb.SetMaxOpenConns(maxOpen)

	sqlDb.SetConnMaxIdleTime(time.Minute)
	sqlDb.SetConnMaxLifetime(time.Hour)

	dbConn = db

	return nil
}

func GetDBInstance() (*gorm.DB, context.CancelFunc) {
	ctx, cancelFunc := context.WithTimeout(context.Background(), dbTimeout)

	tx := dbConn.WithContext(ctx)

	return tx, cancelFunc
}
