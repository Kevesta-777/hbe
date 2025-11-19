package model

type Hotel struct {
	Id              int    `json:"id"`
	ProviderId      string `json:"providerId"`
	HotelRef        string `json:"hotelRef"`
	ContentItemEnum string `json:"contentItemEnum"`
	ContentItemData string `json:"contentItemData"`
}

func (Hotel) TableName() string {
	return "hotel"
}

type HotelPage struct {
	Total    int      `json:"total"`
	Offset   int      `json:"offset"`
	PageSize int      `json:"pageSize"`
	Hotels   []*Hotel `json:"hotels"`
}

type HotelAll struct {
	ProviderId   string `json:"providerId"`
	HotelRef     string `json:"hotelRef"`
	General      string `json:"general"`
	Descriptions string `json:"descriptions"`
	Images       string `json:"images"`
	Rooms        string `json:"rooms"`
	Facilities   string `json:"facilities"`
	Destinations string `json:"destinations"`
	GuestRatings string `json:"guestratings"`
}
