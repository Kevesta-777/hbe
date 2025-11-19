package model

type BookingsSearch struct {
	FromDate string `json:"from"`
	ToDate   string `json:"to"`
}
type BookingIdsResponse struct {
	GenericResponse
	BookingIds []int `json:"booking_ids"`
}
type SearchBookingDetails struct {
	BookingId int `json:"id"`
}
type SearchBookingDetailsResponse struct {
	GenericResponse
	BookingDetail *APIBookingResponse `json:"booking_detail,omitempty"`
}
type APIBookingResponse struct {
	Status             string                              `json:"status,omitempty"`
	ProviderName       string                              `json:"original_supplier,omitempty"`
	Nationality        string                              `json:"nationality,omitempty"`
	CreatedAt          string                              `json:"created_date,omitempty"`
	CancelledDate      string                              `json:"cancelled_date"`
	CancellationPolicy []ExternalApiCancellationPolicyItem `json:"cancellation_policies"`
	CancellationText   string                              `json:"-"`
	Rooms              []*BookingRoom                      `json:"rooms,omitempty"`
	TotalCost          TotalPrice                          `json:"total_net_cost"`
	BookingId          int                                 `json:"id"`
	HotelId            int                                 `json:"hotel_code,omitempty"`
	HotelName          string                              `json:"hotel_name,omitempty"`
	HotelAddress       string                              `json:"hotel_address,omitempty"`
	CheckIn            string                              `json:"checkin,omitempty"`
	CheckOut           string                              `json:"checkout,omitempty"`
	ProductType        string                              `json:"product_type,omitempty"`
	HotelLat           float32                             `json:"hotel_lat,omitempty"`
	HotelLng           float32                             `json:"hotel_lng,omitempty"`
	CityName           string                              `json:"city_name,omitempty"`
	CountryName        string                              `json:"country_name,omitempty"`
}
type ExternalApiCancellationPolicyItem struct {
	PenaltyValue    float32 `json:"penalty_value"`
	PenaltyCurrency string  `json:"penalty_currency,omitempty"`
	FromDate        string  `json:"from,omitempty"`
}
type TotalPrice struct {
	Currency   string  `json:"currency"`
	TotalPrice float32 `json:"price"`
}
type APIBookingDetails struct {
	Firstname    string `json:"-"`
	Lastname     string `json:"-"`
	BookingEmail string `json:"-"`
	RoomId       string `json:"roomId,omitempty"`
}

type BookingRoom struct {
	Adults       int    `json:"adults,omitempty"`
	Children     int    `json:"children,omitempty"`
	ChildrenAges []int  `json:"children_ages,omitempty"`
	BoardType    string `json:"board,omitempty"`
	Description  string `json:"description,omitempty"`
}
