package model

type RoomCxlPolicyRequest struct {
	ProviderId int    `json:"providerId"`
	HotelId    int    `json:"hotelId"`
	RoomRef    string `json:"roomRef"`
}

type RoomCxlPolicyResponse struct {
	Description string `json:"description"`
	ProviderId  int    `json:"providerId"`
	HotelId     int    `json:"hotelId"`
	RoomRef     string `json:"roomRef"`
}
