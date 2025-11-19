package hotelbeds

type HotelsResponse struct {
	Response

	Hotels []*Hotel `json:"hotels"`
}

type HotelDetailsResponse struct {
	Response

	Hotel *HotelDetails `json:"hotel"`
}


type Hotel struct {
	Code            int64  `json:"code"`
	DestinationCode string `json:"destinationCode"`

	Rooms  []*Room  `json:"rooms"`
	Images []*Image `json:"images"`
}

type HotelDetails struct {
	Code            int64  `json:"code"`
	Destination *Destination `json:"destination"`

	Rooms  []*Room  `json:"rooms"`
	Images []*Image `json:"images"`
}

type Destination struct {

	Code string `json:"code"`
}

type Image struct {
	ImageTypeCode      string `json:"imageTypeCode"`
	Path               string `json:"path"`
	RoomCode           string `json:"roomCode"`
	RoomType           string `json:"roomType"`
	CharacteristicCode string `json:"characteristicCode"`
	Order              int    `json:"order"`
	VisualOrder        int    `json:"visualOrder"`
}
