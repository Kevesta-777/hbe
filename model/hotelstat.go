package model

type HotelStat struct {
	AgenciesBooked int `json:"agenciesBooked"`
	TotalBookings  int `json:"totalBookings"`
}

type HotelProviderStat struct {
	ProviderId  int    `json:"providerId"`
	NumSearches int    `json:"numSearches"`
	MinPrice    string `json:"minPrice"`
}
