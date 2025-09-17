package model

import "time"

type MyIdExtension struct {
	ID           uint      `json:"id" gorm:"primary_key"`
	ContractID   uint      `json:"contract_id"`
	ClientID     uint      `json:"client_id"`
	ClientStatus bool      `json:"client_status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
