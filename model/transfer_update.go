package model

type TransferUpdateRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	BookingId     int                    `json:"bookingId"`
	FromType      string                 `json:"fromType"`
	ToType        string                 `json:"toType"`
	Contact       *Contact               `json:"contact,omitempty"`
	Flight        *FlightLocation        `json:"flight,omitempty"`
	Accommodation *AccommodationLocation `json:"accommodation,omitempty"`
	Cruise        *CruiseLocation        `json:"cruise,omitempty"`
}
