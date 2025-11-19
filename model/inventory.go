package model

type Inventory struct {
	Rooms            []*HotelRoom      `json:"rooms"`
	HotelNotes       map[int]string    `json:"hotel_notes,omitempty"`
	RecommendedRooms *RecommendedRooms `json:"recommendedRooms"`
}
