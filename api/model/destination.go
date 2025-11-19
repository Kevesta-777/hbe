package model

type Destination struct {
	Id             int    `json:"id" gorm:"RegionId"`
	RegionType     string `json:"regionType" gorm:"RegionType"`
	RegionName     string `json:"regionName" gorm:"RegionName"`
	RegionNameLong string `json:"regionNameLong" gorm:"RegionNameLong"`
}

func (Destination) TableName() string {
	return "parentregionlist"
}
