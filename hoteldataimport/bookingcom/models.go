package bookingcom

type Bookingcom_Hotel struct {
	Id                    int     `json:"id"`
	EanHotelId            int     `json:"ean_hotel_id"`
	Name                  string  `json:"name"`
	Country               string  `json:"country"`
	City                  string  `json:"city"`
	Address               string  `json:"address"`
	Zip                   string  `json:"zip"`
	Class                 float32 `json:"class"`
	ExactClass            float32 `json:"exact_class"`
	NumberOfRooms         int     `json:"number_of_rooms"`
	MaxRoomsInReservation int     `json:"max_rooms_in_reservation"`
	DefaultLanguage       string  `json:"default_language"`
	IsClosed              bool    `json:"is_closed"`
	HotelTypeId           int     `json:"hotel_type_id"`
	CheckInFrom           string  `json:"checkin_from"`
	CheckInTo             string  `json:"checkin_to"`
	CheckOutFrom          string  `json:"checkout_from"`
	CheckOutTo            string  `json:"checkout_to"`
	CityId                int     `json:"city_id"`
	Currency              string  `json:"currency"`
	ReviewScore           float32 `json:"review_score"`
	Latitude              float32 `json:"latitude"`
	Longitude             float32 `json:"longitude"`
	Url                   string  `json:"url"`
	DeepLinkUrl           string  `json:"deep_link_url"`
	Ranking               int     `json:"ranking"`
}

type HotelResponse struct {
	Hotels []*Hotel `json:"result"`
}

type ProcessResponse struct {
	Result string
}

type Hotel struct {
	HotelId   int        `json:"hotel_id"`
	HotelData *HotelData `json:"hotel_data"`
}

type HotelData struct {
	Name                  string                `json:"name"`
	Country               string                `json:"country"`
	City                  string                `json:"city"`
	Address               string                `json:"address"`
	Zip                   string                `json:"zip"`
	Class                 float32               `json:"class"`
	ExactClass            float32               `json:"exact_class"`
	DeepLinkUrl           string                `json:"deep_link_url"`
	NumberOfRooms         int                   `json:"number_of_rooms"`
	MaxRoomsInReservation int                   `json:"max_rooms_in_reservation"`
	DefaultLanguage       string                `json:"default_language"`
	IsClosed              bool                  `json:"is_closed"`
	HotelTypeId           int                   `json:"hotel_type_id"`
	CheckinCheckoutTimes  *CheckinCheckoutTimes `json:"checkin_checkout_times"`
	CityId                int                   `json:"city_id"`
	Currency              string                `json:"currency"`
	ReviewScore           float32               `json:"review_score"`
	Location              *Location             `json:"location"`
	Url                   string                `json:"url"`
	Ranking               int                   `json:"ranking"`
}

type CheckinCheckoutTimes struct {
	CheckoutTo   string `json:"checkout_to"`
	CheckinFrom  string `json:"checkin_from"`
	CheckoutFrom string `json:"checkout_from"`
	CheckinTo    string `json:"checkin_to"`
}

type Location struct {
	Latitude  float32 `json:"latitude"`
	Longitude float32 `json:"longitude"`
}
