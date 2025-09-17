package model

import "time"

type PhoneNumber struct {
	ID          uint      `json:"id" gorm:"primary_key"`
	Type        string    `json:"type"`
	PhoneNumber string    `json:"phone_number"`
	ClientID    uint      `json:"client_id"`
	IsMain      bool      `json:"is_main"`
	Active      bool      `json:"active"`
	Comment     string    `json:"comment"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
