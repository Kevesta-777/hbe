package strategy

type StrategyGroupParameters struct {
	HotelPage   *HotelPage   `json:"hotelPage"`
	BookingPage *BookingPage `json:"bookingPage"`
}

type HotelPage struct {
	PageUrlPart string `json:"pageUrlPart"`
}

type BookingPage struct {
	NoPayment int `json:"noPayment"`
}

func (m *StrategyGroupParameters) CheckParametersPresent() bool {
	return m.HotelPage != nil || m.BookingPage != nil
}
