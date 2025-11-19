package model

type MultiTourItineraryRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	BookingRequest *MultiTourBookingRequest `json:"bookingRequest"`
	UseTemplate    bool                     `json:"useTemplate"`
}
