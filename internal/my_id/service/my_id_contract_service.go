package service

import (
	"fmt"
	"gorm.io/gorm"
	"myid-go-backend/internal/my_id/repository"
)

type MyIDContractService struct {
	repo *repository.MyIDContractRepo
	db   *gorm.DB
}

func NewMyIDContractService(db *gorm.DB) *MyIDContractService {
	return &MyIDContractService{
		repo: repository.NewMyIDContractRepo(db),
		db:   db,
	}
}

// StoreMyIDContract creates or updates contract based on client type
func (s *MyIDContractService) StoreMyIDContract(contractID int, clientID *uint, userID int, isClient bool) error {
	if clientID == nil {
		return fmt.Errorf("clientID is required")
	}
	cid := int(*clientID) // DB uchun int qilib olish
	return s.db.Transaction(func(tx *gorm.DB) error {
		r := repository.NewMyIDContractRepo(tx)

		contract, err := r.FindByContractID(contractID)
		if err != nil {
			return err
		}

		if contract == nil {
			// Create new
			newContract := &repository.MyIDContract{
				ContractID: contractID,
				ClientID:   cid,
				UserID:     userID,
			}

			if !isClient {
				newContract.GuarantorClientID = &cid
			}

			if err := r.Create(newContract); err != nil {
				return err
			}
		} else {
			// Update existing
			if isClient {
				contract.ClientID = cid
			} else {
				if contract.GuarantorClientID == nil {
					contract.GuarantorClientID = &cid
				} else if contract.GuarantorClient2ID == nil {
					contract.GuarantorClient2ID = &cid
				} else if contract.GuarantorClient3ID == nil {
					contract.GuarantorClient3ID = &cid
				} else {
					return fmt.Errorf("all guarantor slots are full")
				}
			}

			if err := r.Update(contract); err != nil {
				return err
			}
		}

		return nil
	})
}
