package hotelbeds

type RoomTypesResponse struct {
	Response

	RoomTypes []*RoomType `json:"rooms"`
}

type RoomType struct {
	Code           string `json:"code"`
	Type           string `json:"type"`
	Characteristic string `json:"characteristic"`
	MinPax         int    `json:"minPax"`
	MaxPax         int    `json:"maxPax"`
	MaxAdults      int    `json:"maxAdults"`
	MaxChildren    int    `json:"maxChildren"`
	MinAdults      int    `json:"minAdults"`
	Description    string `json:"description"`

	TypeDescription           *Description `json:"typeDescription"`
	CharacteristicDescription *Description `json:"characteristicDescription"`
}
