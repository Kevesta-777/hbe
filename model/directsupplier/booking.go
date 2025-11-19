package directsupplier

import "time"

type BookingStatus int

const (
	BookingStatusConfirmed   BookingStatus = 1
	BookingStatusCancelled   BookingStatus = 2
	BookingStatusUnavailable BookingStatus = 3
)

type BookingRequest struct {
	PartnerId  int
	HotelId    int
	RoomRef    string
	CheckIn    time.Time
	Los        int
	NumOfRooms int
	Capacity   *RoomCapacity

	BookingId int
}

type BookingResponse struct {
	Request *BookingRequest

	Room *Room

	BookingStatus             BookingStatus
	BookingConfirmationNumber string
}
