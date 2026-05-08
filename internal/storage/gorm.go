// Package storage provides a GORM-backed implementation of shorten.Store.
package storage

import (
	"errors"
	"strings"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/kosamrv-ux/shortn/internal/shorten"
)

// Open connects to the database described by databaseURL and runs migrations.
// A "postgres" DSN uses the Postgres driver; anything else is a SQLite file.
func Open(databaseURL string) (*gorm.DB, error) {
	var dialector gorm.Dialector
	if strings.HasPrefix(databaseURL, "postgres") {
		dialector = postgres.Open(databaseURL)
	} else {
		dialector = sqlite.Open(databaseURL)
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		TranslateError: true, // surfaces gorm.ErrDuplicatedKey / ErrRecordNotFound uniformly
		Logger:         logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&shorten.Link{}); err != nil {
		return nil, err
	}
	return db, nil
}

// GormStore implements shorten.Store on top of GORM.
type GormStore struct {
	db *gorm.DB
}

// NewGormStore wraps an open *gorm.DB.
func NewGormStore(db *gorm.DB) *GormStore {
	return &GormStore{db: db}
}

func (g *GormStore) Create(link *shorten.Link) error {
	if err := g.db.Create(link).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return shorten.ErrCodeTaken
		}
		return err
	}
	return nil
}

func (g *GormStore) GetByCode(code string) (*shorten.Link, error) {
	var link shorten.Link
	if err := g.db.Where("code = ?", code).First(&link).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, shorten.ErrNotFound
		}
		return nil, err
	}
	return &link, nil
}

func (g *GormStore) IncrementVisits(code string) error {
	res := g.db.Model(&shorten.Link{}).
		Where("code = ?", code).
		UpdateColumn("visits", gorm.Expr("visits + 1"))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return shorten.ErrNotFound
	}
	return nil
}

func (g *GormStore) List(limit, offset int) ([]shorten.Link, error) {
	var links []shorten.Link
	err := g.db.Order("id desc").Limit(limit).Offset(offset).Find(&links).Error
	return links, err
}

func (g *GormStore) Delete(code string) error {
	res := g.db.Where("code = ?", code).Delete(&shorten.Link{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return shorten.ErrNotFound
	}
	return nil
}
