package model

import "time"

type Document struct {
	ID           uint      `json:"id" gorm:"primary_key"`
	Type         string    `json:"type"`
	Series       string    `json:"series"`
	SeriesNumber string    `json:"series_number"`
	GivenDate    time.Time `json:"given_date"`
	GivenBy      string    `json:"given_by"`
	DateOfExpire time.Time `json:"date_of_expire"`
	IsMain       bool      `json:"is_main"`
	Active       bool      `json:"active"`
	ClientID     uint      `json:"client_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
