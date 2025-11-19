package dida

type Request struct {
	IsGetUrlOnly bool    `json:"IsGetUrlOnly"`
	Header       *Header `json:"Header"`
	StaticType   string  `json:"StaticType"`
}

type Header struct {
	ClientID   string `json:"ClientID"`
	LicenseKey string `json:"LicenseKey"`
}

type Response struct {
	Url string `json:"Url"`
}

type RoomImageData struct {
	HotelID      string `json:"HotelID"`
	RoomID       string `json:"RoomID"`
	ImageUrl     string `json:"ImageUrl"`
	DefaultImage string `json:"DefaultImage"`
}
