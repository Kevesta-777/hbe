package hotelbeds

type Settings struct {
	ApiKey                 string `json:"apiKey"`
	SecretKey              string `json:"secretKey"`
	ContentHotels          string `json:"contentHotels"`
	ContentRoomTypes       string `json:"contentRoomTypes"`
	ContentImageTypes      string `json:"contentImageTypes"`
	ContentFacilities      string `json:"contentFacilities"`
	ContentFacilityGroups  string `json:"contentFacilityGroups"`
	ContentGroupTypologies string `json:"contentGroupTypologies"`
}
