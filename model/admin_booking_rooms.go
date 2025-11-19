package model

type BookingUpdateRoomDetailsRequest struct {
	BookingId int                  `json:"bookingId"`
	Rooms     []*BookingUpdateRoom `json:"rooms"`
}

type BookingUpdateRoomDetailsResponse struct {
	ReturnCode int         `json:"returnCode"` // 1 - success
	Booking    interface{} `json:"booking"`
}

type BookingUpdateRoom struct {
	Adults   int    `json:"adults"`
	Children int    `json:"children"`
	Phone    string `json:"phone"`

	Guests []*BookingUpdateRoomGuest `json:"guests"`
}

type BookingUpdateRoomGuest struct {
	Type      string `json:"type"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Age       int    `json:"age"`
}
