package hotelbeds

type Room struct {
	RoomCode           string `json:"roomCode"`
	MinPax             int    `json:"minPax"`
	MaxPax             int    `json:"maxPax"`
	MaxAdults          int    `json:"maxAdults"`
	MaxChildren        int    `json:"maxChildren"`
	MinAdults          int    `json:"minAdults"`
	RoomType           string `json:"roomType"`
	CharacteristicCode string `json:"characteristicCode"`

	Facilities []*RoomFacility `json:"roomFacilities"`
	RoomStays  []*RoomStay     `json:"roomStays"`
}

type RoomFacility struct {
	RoomStayFacility

	IndYesOrNo bool `json:"indYesOrNo"`
	Voucher    bool `json:"voucher"`
}

type RoomStay struct {
	StayType    string `json:"stayType"`
	Order       string `json:"order"`
	Description string `json:"description"`

	RoomStayFacilities []*RoomStayFacility `json:"roomStayFacilities"`
}

type RoomStayFacility struct {
	FacilityCode      int `json:"facilityCode"`
	FacilityGroupCode int `json:"facilityGroupCode"`
	Number            int `json:"number"`
}

