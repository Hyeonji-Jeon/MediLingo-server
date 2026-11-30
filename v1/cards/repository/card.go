package repository

import (
	"context"
	"crypto/rand"
	"errors"
	"math"
	"math/big"
	"medilingo/backend/common/database"
	"medilingo/backend/v1/cards/model/dao"
	"medilingo/backend/v1/cards/model/vo"
	translationDao "medilingo/backend/v1/translations/model/dao"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

var ErrTemplate = errors.New("card template unavailable")

func List(keyword string) ([]vo.Card, error) {
	db, cancel := database.GetDBInstance()
	defer cancel()
	cards := make([]vo.Card, 0)
	query := db.Table(database.CardDetailsTable).Select("card_id", "medi_name", "category", "price", "reg_at")
	if keyword != "" {
		escaped := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(keyword)
		query = query.Where("medi_name LIKE ? ESCAPE '!'", "%"+escaped+"%")
	}
	err := query.Order("reg_at DESC").Order("card_id DESC").Find(&cards).Error
	return cards, err
}

func Detail(id int) (vo.CardDetailResponse, error) {
	db, cancel := database.GetDBInstance()
	defer cancel()
	var detail vo.CardDetailResponse
	err := db.Transaction(func(tx *gorm.DB) error {
		var err error
		detail, err = readDetail(tx, id)
		return err
	})
	return detail, err
}

func readDetail(db *gorm.DB, id int) (vo.CardDetailResponse, error) {
	var row dao.CardDetails
	if err := db.Table(database.CardDetailsTable).Where("card_id = ?", id).Take(&row).Error; err != nil {
		return vo.CardDetailResponse{}, err
	}
	translations := make([]vo.Translation, 0)
	if err := db.Table(database.CardTranslationsTable).Select("language_code", "description", "display_yn").
		Where("card_id = ?", id).Order("language_code").Find(&translations).Error; err != nil {
		return vo.CardDetailResponse{}, err
	}
	return vo.CardDetailResponse{
		CardID: row.CardID, TemplateID: row.TemplateID, MediName: row.MediName,
		Quantity: row.Quantity, Capacity: row.Capacity, Price: row.Price,
		DiscountPrice: row.DiscountPrice, DescriptionKo: row.DesciptionKo,
		KoDisplayYn: row.KoDisplayYn,
		Width:       row.Width, Height: row.Height, Translations: translations, RegAt: row.RegAt, ModAt: row.ModAt,
	}, nil
}

func Save(id int, request vo.CardRequest) (vo.CardDetailResponse, error) {
	var detail vo.CardDetailResponse
	err := writeTransaction(func(tx *gorm.DB) error {
		var old dao.CardDetails
		if id != 0 {
			if err := tx.Table(database.CardDetailsTable).Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("card_id = ?", id).Take(&old).Error; err != nil {
				return err
			}
		}
		// A previously selected design remains valid for edits if it was deactivated.
		template := tx.Table(database.CardTemplatesTable).Where("template_id = ?", *request.TemplateID)
		if old.TemplateID == nil || *old.TemplateID != *request.TemplateID {
			template = template.Where("active_yn = ?", 1)
		}
		var templateCount int64
		if err := template.Count(&templateCount).Error; err != nil {
			return err
		}
		if templateCount == 0 {
			return ErrTemplate
		}
		values := map[string]any{
			"template_id": request.TemplateID, "medi_name": request.MediName,
			"capacity": request.Capacity, "price": request.Price,
			"description_ko": request.DescriptionKo, "width": request.Width, "height": request.Height,
		}
		if request.QuantityProvided || request.Quantity != nil {
			values["quantity"] = request.Quantity
		}
		if request.DiscountPriceProvided || request.DiscountPrice != nil {
			values["discount_price"] = request.DiscountPrice
		}
		if request.KoDisplayYn != nil {
			values[database.KoDisplayYnColumn] = *request.KoDisplayYn
		} else if id == 0 {
			values[database.KoDisplayYnColumn] = database.KoDisplayEnabled
		}
		if id == 0 {
			var err error
			id, err = newCardID(tx)
			if err != nil {
				return err
			}
			values["card_id"] = id
			values["reg_at"] = time.Now().Unix()
			if err := tx.Table(database.CardDetailsTable).Create(values).Error; err != nil {
				return err
			}
		} else {
			values["mod_at"] = time.Now().Unix()
			if err := tx.Table(database.CardDetailsTable).Where("card_id = ?", id).Updates(values).Error; err != nil {
				return err
			}
		}
		if err := replaceTranslations(tx, id, request.Translations); err != nil {
			return err
		}
		var err error
		detail, err = readDetail(tx, id)
		return err
	})
	return detail, err
}

func newCardID(tx *gorm.DB) (int, error) {
	// Avoid immediately reusing a deleted card's public URL.
	for range 8 {
		value, err := rand.Int(rand.Reader, big.NewInt(math.MaxInt32))
		if err != nil {
			return 0, err
		}
		id := int(value.Int64()) + 1
		var count int64
		if err := tx.Table(database.CardDetailsTable).Where("card_id = ?", id).Count(&count).Error; err != nil {
			return 0, err
		}
		if count == 0 {
			return id, nil
		}
	}
	return 0, errors.New("unable to allocate a card ID")
}

func replaceTranslations(tx *gorm.DB, id int, translations []vo.Translation) error {
	var previous []translationDao.CardTranslations
	if len(translations) > 0 {
		if err := tx.Table(database.CardTranslationsTable).Select("language_code", "display_yn").
			Where("card_id = ?", id).Find(&previous).Error; err != nil {
			return err
		}
	}
	displayByLanguage := make(map[int]int, len(previous))
	for _, row := range previous {
		displayByLanguage[*row.LanguageCode] = *row.DisplayYn
	}
	if err := tx.Table(database.CardTranslationsTable).Where("card_id = ?", id).Delete(&translationDao.CardTranslations{}).Error; err != nil {
		return err
	}
	if len(translations) == 0 {
		return nil
	}
	var next int
	if err := tx.Table(database.CardTranslationsTable).Select("COALESCE(MAX(translation_id), 0) + 1").Scan(&next).Error; err != nil {
		return err
	}
	rows := make([]map[string]any, 0, len(translations))
	for index, translation := range translations {
		display := 1
		if existing, ok := displayByLanguage[*translation.LanguageCode]; ok {
			display = existing
		}
		if translation.DisplayYn != nil {
			display = *translation.DisplayYn
		}
		rows = append(rows, map[string]any{"translation_id": next + index, "card_id": id,
			"language_code": translation.LanguageCode, "description": translation.Description,
			"display_yn": display})
	}
	return tx.Table(database.CardTranslationsTable).Create(&rows).Error
}

func Delete(id int) error {
	return writeTransaction(func(tx *gorm.DB) error {
		if err := replaceTranslations(tx, id, nil); err != nil {
			return err
		}
		result := tx.Table(database.CardDetailsTable).Where("card_id = ?", id).Delete(&dao.CardDetails{})
		if result.Error == nil && result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return result.Error
	})
}

func writeTransaction(operation func(*gorm.DB) error) error {
	db, cancel := database.GetDBInstance()
	defer cancel()
	db = db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)})
	// The existing schema assigns neither ID automatically.
	const lockName = "SHA2(CONCAT(DATABASE(), ':medilingo-cards'), 256)"
	return db.Connection(func(conn *gorm.DB) error {
		var locked *int
		if err := conn.Raw("SELECT GET_LOCK(" + lockName + ", 5)").Row().Scan(&locked); err != nil {
			return err
		}
		if locked == nil || *locked != 1 {
			return errors.New("card write lock unavailable")
		}
		defer func() {
			ctx, stop := context.WithTimeout(context.Background(), 2*time.Second)
			defer stop()
			_ = conn.WithContext(ctx).Exec("DO RELEASE_LOCK(" + lockName + ")").Error
		}()
		return conn.Transaction(operation)
	})
}
