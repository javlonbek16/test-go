package model

import "time"

type ClientImage struct {
	ID             uint      `json:"id" gorm:"primary_key"`
	ClientID       uint      `json:"client_id"`
	ClientImageURL string    `json:"client_image_url"`
	Datetime       time.Time `json:"datetime"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
