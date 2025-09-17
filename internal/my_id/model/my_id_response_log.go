package model

import "time"

type MyIdResponseLog struct {
	ID                   uint       `json:"id" gorm:"primary_key"`
	ClientID             *uint      `json:"client_id"`
	JobID                string     `json:"job_id"`
	ResponseID           string     `json:"response_id"`
	ComparisonValue      float64    `json:"comparison_value"`
	ResultNote           string     `json:"result_note"`
	ResultCode           int        `json:"result_code"`
	FirstName            string     `json:"first_name"`
	MiddleName           string     `json:"middle_name"`
	LastName             string     `json:"last_name"`
	FirstNameEn          string     `json:"first_name_en"`
	LastNameEn           string     `json:"last_name_en"`
	PINFL                string     `json:"pinfl"`
	Gender               int        `json:"gender"`
	BirthPlace           string     `json:"birth_place"`
	BirthCountry         string     `json:"birth_country"`
	BirthCountryID       int        `json:"birth_country_id"`
	BirthCountryIDCBU    int        `json:"birth_country_id_cbu"`
	BirthDate            time.Time  `json:"birth_date"`
	Nationality          string     `json:"nationality"`
	NationalityID        int        `json:"nationality_id"`
	NationalityIDCBU     int        `json:"nationality_id_cbu"`
	Citizenship          string     `json:"citizenship"`
	CitizenshipID        int        `json:"citizenship_id"`
	CitizenshipIDCBU     int        `json:"citizenship_id_cbu"`
	SDKHash              string     `json:"sdk_hash"`
	LastUpdatePassData   string     `json:"last_update_pass_data"`
	LastUpdateAddress    string     `json:"last_update_address"`
	PassData             string     `json:"pass_data"`
	IssuedBy             string     `json:"issued_by"`
	IssuedByID           int        `json:"issued_by_id"`
	IssuedDate           time.Time  `json:"issued_date"`
	ExpiryDate           time.Time  `json:"expiry_date"`
	DocType              string     `json:"doc_type"`
	DocTypeID            int        `json:"doc_type_id"`
	DocTypeIDCBU         int        `json:"doc_type_id_cbu"`
	Phone                string     `json:"phone"`
	Email                string     `json:"email"`
	PermanentAddress     string     `json:"permanent_address"`
	TemporaryAddress     string     `json:"temporary_address"`
	PRegion              string     `json:"p_region"`
	PAddress             string     `json:"p_address"`
	PCountry             string     `json:"p_country"`
	PCadastre            string     `json:"p_cadastre"`
	PDistrict            string     `json:"p_district"`
	PRegionID            *int       `json:"p_region_id"`
	PCountryID           *int       `json:"p_country_id"`
	PDistrictID          *int       `json:"p_district_id"`
	PRegionIDCBU         *int       `json:"p_region_id_cbu"`
	PCountryIDCBU        *int       `json:"p_country_id_cbu"`
	PDistrictIDCBU       *int       `json:"p_district_id_cbu"`
	PRegistrationDate    *time.Time `json:"p_registration_date"`
	TRegion              string     `json:"t_region"`
	TAddress             string     `json:"t_address"`
	TCountry             string     `json:"t_country"`
	TCadastre            string     `json:"t_cadastre"`
	TDistrict            string     `json:"t_district"`
	TRegionID            *int       `json:"t_region_id"`
	TCountryID           *int       `json:"t_country_id"`
	TDistrictID          *int       `json:"t_district_id"`
	TRegionIDCBU         *int       `json:"t_region_id_cbu"`
	TCountryIDCBU        *int       `json:"t_country_id_cbu"`
	TDistrictIDCBU       *int       `json:"t_district_id_cbu"`
	TRegistrationDate    *time.Time `json:"t_registration_date"`
	AuthenticationMethod string     `json:"authentication_method"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}
