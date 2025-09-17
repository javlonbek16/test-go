package model

import "time"

type MyIdContract struct {
	ID                 uint      `json:"id" gorm:"primary_key"`
	ContractID         uint      `json:"contract_id"`
	ClientID           *uint     `json:"client_id"`
	GuarantorClientID  *uint     `json:"guarantor_client_id"`
	GuarantorClient2ID *uint     `json:"guarantor_client2_id"`
	GuarantorClient3ID *uint     `json:"guarantor_client3_id"`
	UserID             uint      `json:"user_id"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}
