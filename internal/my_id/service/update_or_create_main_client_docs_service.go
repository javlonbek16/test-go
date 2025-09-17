package service

import (
	"errors"
	"myid-go-backend/internal/my_id/repository"
	"time"

	"gorm.io/gorm"
)

type DocumentService struct {
	repo *repository.DocumentRepo
	db   *gorm.DB
}

// NewDocumentService requires the main DB connection
func NewDocumentService(db *gorm.DB) *DocumentService {
	return &DocumentService{
		repo: repository.NewDocumentRepo(db),
		db:   db,
	}
}

// UpdateOrCreateMainClientDocs handles deletion + creation in a transaction
func (s *DocumentService) UpdateOrCreateMainClientDocs(clientID int, docData map[string]interface{}) error {
	passData, ok := docData["pass_data"].(string)
	if !ok || passData == "" {
		return errors.New("pass_data missing or not a string")
	}
	if len(passData) < 2 {
		return errors.New("pass_data too short")
	}

	series := passData[:2]
	seriesNumber := passData[2:]

	issuedDateStr, ok := docData["issued_date"].(string)
	if !ok {
		return errors.New("issued_date missing or not string")
	}
	givenDate, err := time.Parse("2006-01-02", issuedDateStr)
	if err != nil {
		return err
	}

	expireDateStr, ok := docData["expiry_date"].(string)
	if !ok {
		return errors.New("expiry_date missing or not string")
	}
	expireDate, err := time.Parse("2006-01-02", expireDateStr)
	if err != nil {
		return err
	}

	docType := "ID карта"
	if docTypeID, ok := docData["doc_type_id"].(string); ok && docTypeID == "46" {
		docType = "Паспорт"
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		r := repository.NewDocumentRepo(tx)

		if err := r.DeleteMain(clientID, series, seriesNumber); err != nil {
			return err
		}

		newDoc := &repository.Document{
			Type:         docType,
			Series:       series,
			SeriesNumber: seriesNumber,
			GivenDate:    givenDate,
			GivenBy:      getString(docData["issued_by"]),
			DateOfExpire: expireDate,
			IsMain:       true,
			Active:       true,
			ClientID:     clientID,
		}

		return r.Create(newDoc)
	})
}

func getString(val interface{}) string {
	if s, ok := val.(string); ok {
		return s
	}
	return ""
}
