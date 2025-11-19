package model

type HeldFailedItineraryRequest struct {
	BookingId     int `json:"bookingId"`
	ItineraryId   int `json:"itineraryId"`
	BookingStatus int `json:"bookingStatus"`
}
