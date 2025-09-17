package model

import "time"

type Address struct {
	ID               uint      `json:"id" gorm:"primary_key"`
	StreetNameNumber string    `json:"street_name_number"`
	Type             string    `json:"type"`
	ClientID         uint      `json:"client_id"`
	IsMain           bool      `json:"is_main"`
	Active           bool      `json:"active"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
