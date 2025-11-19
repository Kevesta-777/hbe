package unicaapi

type Settings struct {
	AccountId string
	ApiKey    string
	ApiUrlv1  string
	ApiUrlv2  string
}

type GetHotelIdsRequest struct {
	Offset             int    `json:"offset"`
	Limit              int    `json:"limit"`
	LastUpdateDateTime string `json:"lastUpdateDateTime"`
}

type GetHotelIdsResponse struct {
	Offset   int     `json:"Offset"`
	Limit    int     `json:"Limit"`
	UnicaIds []int64 `json:"UnicaIds"`
}

type GeneralHotelsRequest struct {
	Offset             int    `json:"offset"`
	Limit              int    `json:"limit"`
	LastUpdateDateTime string `json:"lastUpdateDateTime"`
}

type GeneralHotelsResponse struct {
	Offset   int        `json:"Offset"`
	Limit    int        `json:"Limit"`
	Total    int        `json:"Total"`
	Mappings []*Mappings `json:"Mappings"`
}

type GetHotelContentRequest struct {
	UnicaIds            []int64  `json:"unicaIds"`
	OpinionatedContent  bool     `json:"opinionatedContent"`
	AllProvidersContent bool     `json:"allProvidersContent"`
	ProviderPreferences []string `json:"providerPreferences"`
}

type GetHotelContentResponse struct {
	Hotels []*Hotel `json:"Hotels"`
}

type Hotel struct {
	UnicaId        int64            `json:"UnicaId"`
	ProviderHotels []*ProviderHotel `json:"ProviderHotels"`
}

type Mappings struct {
	UnicaId        int64                  `json:"UnicaId"`
	ProviderHotels []*ProviderHotelSimple `json:"Hotels"`
}
type ProviderHotel struct {
	Id               string   `json:"Id"`
	UnicaId          int64    `json:"UnicaId"`
	Name             string   `json:"Name"`
	ProviderHotelId  string   `json:"ProviderHotelId"`
	ProviderFamily   string   `json:"ProviderFamily"`
	GeoCode          *GeoCode `json:"GeoCode"`
	ProviderGeocodes *GeoCode `json:"ProviderGeocodes"`
	Rating           string   `json:"Rating"`
	Contact          *Contact `json:"Contact"`
}

type ProviderHotelSimple struct {
	ProviderHotelId string `json:"ProviderHotelId"`
	ProviderFamily  string `json:"ProviderFamily"`
}

type GeoCode struct {
	Lat  float64 `json:"Lat"`
	Long float64 `json:"Long"`
}

type Contact struct {
	Address *Address `json:"Address"`
	// Phones           string   `json:"Phones"`
	// Fax string `json:"Fax"`
	// Emails           string `json:"Emails"`
	// Web              string `json:"Web"`
	// FormattedAddress string `json:"FormattedAddress"`
}

type Address struct {
	Line1           string `json:"Line1"`
	Line2           string `json:"Line2"`
	City            string `json:"City"`
	Code            string `json:"Code"`
	Locality        string `json:"Locality"`
	DestinationCode string `json:"DestinationCode"`
	State           string `json:"State"`
	StateCode       string `json:"StateCode"`
	Country         string `json:"Country"`
	CountryCode     string `json:"CountryCode"`
	LocationIds     string `json:"LocationIds"`
	PostalCode      string `json:"PostalCode"`
}
