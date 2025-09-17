package model

type Province struct {
	ID             uint   `json:"id" gorm:"primary_key"`
	ProvinceName   string `json:"province_name"`
	MyIdProvinceID *int   `json:"myid_province_id"`
}
