package model

type RequestItineraryQuote struct {
	ItineraryId int `json:"itineraryId"`
	QuoteId     int `json:"quoteId"`
	UserId      int `json:"userId"`
	AgencyId    int `json:"agencyId"`
}

type ResponseItineraryQuote struct {
	Itinerary *ItineraryForCustomerUrl `json:"itinerary"`

	AgencyLogo string `json:"agencyLogo"`
	AgencyName string `json:"agencyName"`

	CustomerQuote *ItineraryQuota `json:"customerQuote"`
}
