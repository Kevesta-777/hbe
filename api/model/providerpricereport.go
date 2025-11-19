package model

type ProviderPriceReport struct {
	Id          int     `json:"id" gorm:"column:id"`
	ProviderId  int     `json:"providerId" gorm:"column:provider_id"`
	HotelId     int     `json:"hotelId" gorm:"column:hotel_id"`
	NumSearches int     `json:"numSearches" gorm:"column:num_searches"`
	MinPrice    float32 `json:"minPrice" gorm:"column:min_price"`
}

func (ProviderPriceReport) TableName() string {
	return "hotel_provider_price_report"
}
