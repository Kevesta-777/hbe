package model

type CarRentalItineraryRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	BookingRequest *CarRentalBookingRequest `json:"bookingRequest"`
	UseTemplate    bool                     `json:"useTemplate"`
}
