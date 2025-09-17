package repository

import (
	"time"

	"gorm.io/gorm"
)

type Document struct {
	ID           uint      `gorm:"primaryKey"`
	Type         string
	Series       string
	SeriesNumber string
	GivenDate    time.Time
	GivenBy      string
	DateOfExpire time.Time
	IsMain       bool
	Active       bool
	ClientID     int
}

type DocumentRepo struct {
	db *gorm.DB
}

func NewDocumentRepo(db *gorm.DB) *DocumentRepo {
	return &DocumentRepo{db: db}
}

// DeleteMain deletes existing main document for client
func (r *DocumentRepo) DeleteMain(clientID int, series, seriesNumber string) error {
	return r.db.Where("series = ? AND series_number = ? AND client_id = ? AND active = ? AND is_main = ?",
		series, seriesNumber, clientID, true, true).Delete(&Document{}).Error
}

// Create inserts a new document
func (r *DocumentRepo) Create(doc *Document) error {
	return r.db.Create(doc).Error
}
