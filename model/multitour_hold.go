package model

type MultiTourHoldRequest struct {
	AgencyId int  `json:"agencyId"`
	UserId   int  `json:"userId"`
	PayLater bool `json:"payLater"`

	BookingRequest *MultiTourBookingRequest `json:"bookingRequest"`
	UseTemplate    bool                     `json:"useTemplate"`
}
