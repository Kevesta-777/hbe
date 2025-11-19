package model

type TransferHoldRequest struct {

	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	PayLater bool `json:"payLater"`

	BookingRequest *TransferBookingRequest `json:"bookingRequest"`
}