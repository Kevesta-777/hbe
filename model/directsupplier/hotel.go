package directsupplier

import "time"

type HotelRequest struct {
	PartnerId  int
	HotelId    int
	CheckIn    time.Time
	Los        int
	NumOfRooms int
	Capacity   *RoomCapacity
}

type HotelResponse struct {
	Request *HotelRequest

	Rooms []*Room
}
