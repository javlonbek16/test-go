package model

type SafeUser struct {
	ID             int64   `json:"id"`
	FullName       string  `json:"fullname"`
	Username       string  `json:"username"`
	Phone          *string `json:"phone,omitempty"`
	OrganizationID *int64  `json:"organization_id,omitempty"`
	PositionID     *int64  `json:"position_id,omitempty"`
	Active         bool    `json:"active"`
	PositionType   *string `json:"position_type,omitempty"`
	TerritoryID    *int64  `json:"territory_id,omitempty"`
	StaffID        *int64  `json:"staff_id,omitempty"`
	Collaboration  bool    `json:"collaboration"`
}

func (u *User) ToSafeUser() *SafeUser {
	return &SafeUser{
		ID:             u.ID,
		FullName:       u.FullName,
		Username:       u.Username,
		OrganizationID: u.OrganizationID,
		PositionID:     u.PositionID,
		Active:         u.Active,
		Collaboration:  u.Collaboration,
	}
}
