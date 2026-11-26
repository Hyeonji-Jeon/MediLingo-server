package database

import (
	"context"
	"fmt"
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
)

type CRUD interface {
	Create() error
	Read() error
	Update() error
	Delete() error
	ConvertVoToDao(any) error
	ConvertDaoToVo() (any, error)
	ConvertDaoToVoWithTotalCount() (any, error)
}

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

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, password, host, port, dbname,
	)

	var db *gorm.DB
	var err error

	for i := 0; i < 10; i++ {
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
		})

		if err == nil {
			break
		}

		//log.WriteLogMessage("DB 연결 실패 : " + err.Error())
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		//log.WriteLogMessage("Error " + err.Error())
		return err
	}

	sqlDb, err := db.DB()
	if err != nil {
		return err
	}

	sqlDb.SetMaxIdleConns(100)
	sqlDb.SetMaxOpenConns(1024)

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

func Insert(crud CRUD) error {
	return crud.Create()
}

func Select(crud CRUD) error {
	return crud.Read()
}

func Update(crud CRUD) error {
	return crud.Update()
}

func Delete(crud CRUD) error {
	return crud.Delete()
}

func ConvertVoToDao(crud CRUD, data any) error {
	return crud.ConvertVoToDao(data)
}

func ConvertDaoToVo(crud CRUD) (any, error) {
	return crud.ConvertDaoToVo()
}

func ConvertDaoToVoWithTotalCount(crud CRUD) (any, error) {
	return crud.ConvertDaoToVoWithTotalCount()
}
