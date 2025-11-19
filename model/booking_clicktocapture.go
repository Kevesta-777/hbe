package model

type BookingClickToCaptureRequest struct {
	BookingId   int
	ItineraryId int
}

type BookingClickToCaptureResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
