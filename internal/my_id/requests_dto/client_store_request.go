package requests_dto

type ClientStoreRequest struct {
	PassData       string `json:"pass_data" binding:"required"`
	BirthDate      string `json:"birth_date" binding:"required"`
	Front          string `json:"front" binding:"required"`
	Focus          string `json:"focus"`
	ClientID       *uint  `json:"client_id"`
	AcceptedOferta bool   `json:"accepted_oferta"`
	OrganizationID uint   `json:"organization_id"`
	UserID         uint   `json:"user_id"`
}
