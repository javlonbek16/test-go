package requests_dto

import "time"

type MyIdRequest struct {
	PassData   string `json:"pass_data" binding:"required"`
	BirthDate  time.Time  `json:"birth_date" binding:"required"`
	Front      *string `json:"front" binding:"required"`
	Focus      *string `json:"focus"`
	ClientID   *uint  `json:"client_id"`
	ContractID uint   `json:"contract_id"`
	Client     bool   `json:"client"`
}
