package getaroom

type BookingReportItem struct {
	ItineraryNumber    string `json:"itinerary_number"`
	Token              string `json:"token"`
	PropertyName       string `json:"property_name"`
	PropertyUuid       string `json:"property_uuid"`
	CheckIn            string `json:"check_in"`
	CheckOut           string `json:"check_out"`
	RoomCount          int    `json:"room_count"`
	GuestFirstName     string `json:"guest_first_name"`
	GuestLastName      string `json:"guest_last_name"`
	ReservationNumber  string `json:"reservation_number"`
	ReservationState   string `json:"reservation_state"`
	SellRateCurrency   string `json:"sell_rate_currency"`
	BookedAt           string `json:"booked_at"`
	BookingRequestCode string `json:"booking_request_code"`
	RoomName           string `json:"room_name"`
	SellRateSubtotal   string `json:"sell_rate_subtotal"`
	SellRateTotal      string `json:"sell_rate_total"`
}

/*
   "itinerary_number": "ITN36029684",
   "token": "d205b486-7daf-48d8-8df8-c55dfafd76a2",
   "property_name": "Four Seasons Hotel Sydney",
   "property_uuid": "92cf91e5-9032-5e03-8d78-ff1e3af7d9d0",
   "check_in": "2022-04-20",
   "check_out": "2022-04-21",
   "room_count": 1,
   "guest_first_name": "Dmitry",
   "guest_last_name": "Marenkin",
   "reservation_number": "R2913183896",
   "reservation_state": "cancelled",
   "sell_rate_currency": "AUD",
   "booked_at": "2021-11-02T16:29:45.532Z",
   "booking_request_code": "76381",
   "hotel_confirmation_number": null,
   "room_name": "(MD2S) DELUXE CITY ROOM TWIN",
   "sell_rate_subtotal": "304.95",
   "sell_rate_total": "345.61",
   "nights": 1,
   "refundable": true,
   "agent": false,
   "room_code": "2619207c-e0ac-502b-88fe-4d6fb35ca2c7"
*/

