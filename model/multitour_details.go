package model

import (
	"bytes"
	"fmt"
	"roomres/bokun"
	"strconv"
)

type MultiTourDetails struct {
	BookingRequest      *MultiTourBookingRequest `json:"bookingRequest"`
	ConfirmationRequest *bokun.CheckoutRequest   `json:"confirmationRequest"`
	// ConfirmationResponse *bokun.CheckoutResponse  `json:"confirmationResponse"`

	ActivityDetail *bokun.ActivityDto `json:"activityDetail"`

	BookingDetail *bokun.BookingDetailsDto `json:"bookingDetail"`

	CancellationResponse *bokun.CancelBookingResponse `json:"cancellationResponse"`

	CancellationPolicyText string `json:"cancellationPolicyText"`

	Errors interface{} `json:"errors"`
}

func (m *MultiTourDetails) IsConfirmed() bool {

	//return false

	return m.BookingDetail != nil && m.BookingDetail.Status == "CONFIRMED"
}

func (m *MultiTourDetails) GetCancelPolicies() string {

	return m.CancellationPolicyText
}

func (m *MultiTourDetails) GetNameBasic() string {
	return m.ActivityDetail.Title
}

func (m *MultiTourDetails) GetPaxInfo() string {

	var ageInfo bytes.Buffer

	adults := 0
	children := 0

	for _, pax := range m.BookingRequest.Paxes {

		if pax.Type == "ADULT" {
			adults++
		} else {
			children++

			if ageInfo.Len() > 0 {
				ageInfo.WriteString(", ")
			}

			if ageInfo.Len() == 0 {
				ageInfo.WriteString("(")
			}

			ageInfo.WriteString(strconv.Itoa(pax.Age))
			ageInfo.WriteString(" age")
		}
	}

	if ageInfo.Len() > 0 {
		ageInfo.WriteString(")")
	}

	return fmt.Sprintf("Adults: %d, Children: %d%s", adults, children, ageInfo.String())
}

type MultiTourDetailsForAdmin struct {
	ActivityDetail         *bokun.ActivityDto `json:"activityDetail"`
	CancellationPolicyText string             `json:"cancellationPolicyText"`

	Errors interface{} `json:"errors"`
}
