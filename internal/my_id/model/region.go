package model

type Region struct {
	ID           uint   `json:"id" gorm:"primary_key"`
	RegionName   string `json:"region_name"`
	MyIdRegionID *int   `json:"myid_region_id"`
}
