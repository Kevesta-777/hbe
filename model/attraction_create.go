package model

type AttractionItineraryRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	BookingRequest *AttractionBookingRequest `json:"bookingRequest"`
	UseTemplate    bool                      `json:"useTemplate"`
}
