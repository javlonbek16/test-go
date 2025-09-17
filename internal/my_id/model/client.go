package model

import "time"

type Client struct {
	ID                    uint       `json:"id" gorm:"primary_key"`
	OrganizationID        uint       `json:"organization_id"`
	Active                bool       `json:"active"`
	IsBlocked             bool       `json:"is_blocked"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
	INPS                  string     `json:"inps"`
	FIO                   string     `json:"fio"`
	FirstName             string     `json:"first_name"`
	LastName              string     `json:"last_name"`
	MiddleName            string     `json:"middle_name"`
	DateOfBirth           time.Time  `json:"date_of_birth"`
	Gender                string     `json:"gender"`
	MainPhoneNumber       string     `json:"main_phone_number"`
	MainWorkplaceName     string     `json:"main_workplace_name"`
	RankTitle             string     `json:"rank_title"`
	Salary                float64    `json:"salary"`
	AddedByMyID           bool       `json:"added_by_my_id"`
	CreatedUserID         uint       `json:"created_user_id"`
	ProvinceID            *uint      `json:"province_id"`
	RegionID              *uint      `json:"region_id"`
	VillageID             *uint      `json:"village_id"`
	MainWorkplaceID       *uint      `json:"main_workplace_id"`
	AdditionalPhoneNumber string     `json:"additional_phone_number"`
	PassportSeries        string     `json:"passport_series"`
	PassportNumber        string     `json:"passport_number"`
	PassportGivenDate     *time.Time `json:"passport_given_date"`
	PassportGivenBy       string     `json:"passport_given_by"`
	OfertaAcceptedDate    *time.Time `json:"oferta_accepted_date"`
	MainAddress           string     `json:"main_address"`
}
