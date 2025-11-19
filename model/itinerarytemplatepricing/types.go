package itinerarytemplatepricing

type Itinerary struct {
	Id    int     `json:"id"`
	Total float32 `json:"total"`

	Bookings []*Booking `json:"bookings"`
}

type Booking struct {
	Id    int     `json:"id"`
	Total float32 `json:"total"`
}