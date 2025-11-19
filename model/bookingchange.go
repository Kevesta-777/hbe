package model

type BookingChangeRequest struct {
	AgencyId int `json:"agencyId"`

	BookingId     int    `json:"bookingId"`
	ItineraryCode string `json:"itineraryCode"`
}

type BookingChangeResponse struct {
	BookingId     int    `json:"bookingId"`
	ItineraryCode string `json:"itineraryCode"`
}
