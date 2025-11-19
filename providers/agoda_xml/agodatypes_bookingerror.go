package agoda_xml

import "encoding/json"

type BookingErrorMessage struct {
	ErrorCode    string `json:"errorCode"`
	ErrorMessage string `json:"errorMessage"`
}

func (m *BookingErrorMessage) ToString() string {
	bytes, _ := json.Marshal(m)

	return string(bytes)
}

func MakeBookingErrorMessage(errorCode string, errorMessage string) string {
	bookingErrorMessage := &BookingErrorMessage{
		ErrorCode:    errorCode,
		ErrorMessage: errorMessage,
	}

	return bookingErrorMessage.ToString()
}
