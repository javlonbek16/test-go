package repository

import (
	"gorm.io/gorm"
)

type MyIDContract struct {
	ID                uint `gorm:"primaryKey"`
	ContractID        int
	ClientID          int
	GuarantorClientID *int
	GuarantorClient2ID *int
	GuarantorClient3ID *int
	UserID            int
}

type MyIDContractRepo struct {
	db *gorm.DB
}

func NewMyIDContractRepo(db *gorm.DB) *MyIDContractRepo {
	return &MyIDContractRepo{db: db}
}

// FindByContractID fetch first contract by contractID
func (r *MyIDContractRepo) FindByContractID(contractID int) (*MyIDContract, error) {
	var contract MyIDContract
	if err := r.db.Where("contract_id = ?", contractID).First(&contract).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &contract, nil
}

// Create insert new contract
func (r *MyIDContractRepo) Create(contract *MyIDContract) error {
	return r.db.Create(contract).Error
}

// Update saves contract changes
func (r *MyIDContractRepo) Update(contract *MyIDContract) error {
	return r.db.Save(contract).Error
}
