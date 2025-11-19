package model

type AttractionUpsellRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	ItineraryId int    `json:"itineraryId"`
	MerchPageId int    `json:"merchPageId"`
	Email       string `json:"email"`
	Name        string `json:"name"`
}
type CancelAttractionUpsellRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	EventId int `json:"eventId"`
}
