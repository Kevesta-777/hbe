package directsupplier

import "time"

type RoomRequest struct {
	PartnerId  int
	HotelId    int
	RoomRef    string
	CheckIn    time.Time
	Los        int
	NumOfRooms int
	Capacity   *RoomCapacity
}

type RoomResponse struct {
	Request *RoomRequest

	Rooms []*Room
}
