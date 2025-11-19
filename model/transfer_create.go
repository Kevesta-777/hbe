package model

type TransferItineraryRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	BookingRequest *TransferBookingRequest `json:"bookingRequest"`
	UseTemplate    bool                    `json:"useTemplate"`
}
