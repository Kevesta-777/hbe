package utils

import (
	"encoding/json"
	"fmt"
)

const (
	EmptyJson string = "{}"
)

type GenericProviderBooking struct {
	Booking string `json:"booking"`
}

func GenerateProviderBookingGenericJsonFromObject(providerBooking interface{}) map[string]*json.RawMessage {

	data, err := json.Marshal(providerBooking)

	if err != nil {
		return GenerateProviderBookingGenericJson(fmt.Sprintf("%v", providerBooking))
	}

	return GenerateProviderBookingGenericJson(string(data))
}

func GenerateProviderBookingGenericJson(providerBooking string) map[string]*json.RawMessage {

	var s map[string]*json.RawMessage

	err := json.Unmarshal([]byte(providerBooking), &s)

	if err != nil {

		genericBooking := &GenericProviderBooking{Booking: providerBooking}
		bookingData, _ := json.Marshal(genericBooking)

		json.Unmarshal(bookingData, &s)
	}

	return s
}

func JsonEscape(i string) string {
	b, err := json.Marshal(i)
	if err != nil {
		panic(err)
	}
	s := string(b)
	return s[1 : len(s)-1]
}

func GenerateRawMessageString(value string) *json.RawMessage {

	b := json.RawMessage([]byte(fmt.Sprintf(`"%s"`, JsonEscape(value))))

	return &b
}

func GenerateRawMessageBool(value bool) *json.RawMessage {

	b := json.RawMessage([]byte(FormatBool(value)))

	return &b
}

func GenerateRawMessageNumber(value string) *json.RawMessage {

	b := json.RawMessage([]byte(fmt.Sprintf(`%s`, value)))

	return &b
}
