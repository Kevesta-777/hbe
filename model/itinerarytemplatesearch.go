package model

type ItineraryTemplateSearchRequest struct {
	AgencyId      int    `json:"agencyId"`
	UserId        int    `json:"userId"`
	SearchText    string `json:"search"`
	ItineraryType int    `json:"itineraryType"`
	Offset        int    `json:"offset"`
	Limit         int    `json:"limit"`
}
