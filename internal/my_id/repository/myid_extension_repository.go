package repository

import (
	"gorm.io/gorm"
	"myid-go-backend/internal/my_id/model"
)

type MyIdExtensionRepo struct {
	db *gorm.DB
}

func NewMyIdExtensionRepo(db *gorm.DB) *MyIdExtensionRepo {
	return &MyIdExtensionRepo{db: db}
}

func (r *MyIdExtensionRepo) StoreMyIdExtension(contractID, clientID uint, clientStatus bool) error {
	extension := &model.MyIdExtension{
		ContractID:   contractID,
		ClientID:     clientID,
		ClientStatus: clientStatus,
	}
	return r.db.Create(extension).Error
}