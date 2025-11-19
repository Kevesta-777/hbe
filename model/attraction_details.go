package model

import (
	"bytes"
	"fmt"
	attraction2 "roomres/model/attraction"
	utils "roomres/utils"
	"strconv"
)

type AttractionDetails struct {
	BookingRequest *AttractionBookingRequest `json:"bookingRequest"`
	ActivityDetail *ActivityDetail           `json:"activityDetail"`

	ConfirmationRequest  interface{}                        `json:"confirmationRequest"`
	ConfirmationResponse *attraction2.BookingDetailResponse `json:"confirmationResponse"`

	CancellationResponse *attraction2.BookingDetailResponse `json:"cancellationResponse"`

	CancellationPolicyText string `json:"cancellationPolicyText"`

	Errors interface{} `json:"errors"`
}

func (m *AttractionDetails) IsConfirmed() bool {

	//return false

	return m.ConfirmationResponse != nil && m.ConfirmationResponse.IsConfirmed()
}

func (m *AttractionDetails) GetName() string {

	if m.ConfirmationResponse == nil ||
		m.ConfirmationResponse.Booking == nil ||
		len(m.ConfirmationResponse.Booking.Activities) == 0 {

		if m.ActivityDetail == nil {
			return ""
		}

		return m.ActivityDetail.Name
	}

	return m.ConfirmationResponse.Booking.Activities[0].Name
}

func (m *AttractionDetails) GetPhone() string {

	if m.BookingRequest == nil {
		return ""
	}

	return m.BookingRequest.Phone
}

func (m *AttractionDetails) GetModalityName() string {

	if m.ConfirmationResponse == nil ||
		m.ConfirmationResponse.Booking == nil ||
		len(m.ConfirmationResponse.Booking.Activities) == 0 ||
		m.ConfirmationResponse.Booking.Activities[0].Modality == nil {

		if m.ActivityDetail == nil || len(m.ActivityDetail.Modalities) == 0 {
			return ""
		}

		return fmt.Sprintf("%s - %s", m.ActivityDetail.Modalities[0].Name, m.ActivityDetail.Modalities[0].Code)
	}

	modality := m.ConfirmationResponse.Booking.Activities[0].Modality

	return fmt.Sprintf("%s - %s", modality.Name, modality.Code)
}

func (m *AttractionDetails) GetAddress() string {

	if m.ConfirmationResponse == nil ||
		m.ConfirmationResponse.Booking == nil ||
		len(m.ConfirmationResponse.Booking.Activities) == 0 ||
		m.ConfirmationResponse.Booking.Activities[0].ContactInfo == nil {

		return ""
	}

	contactInfo := m.ConfirmationResponse.Booking.Activities[0].ContactInfo

	var address bytes.Buffer

	address.WriteString(contactInfo.Address)

	if contactInfo.City != "" {

		if address.Len() > 0 {
			address.WriteString(", ")
		}

		address.WriteString(contactInfo.City)
	}

	if contactInfo.Country != nil {

		if address.Len() > 0 {
			address.WriteString(", ")
		}

		if contactInfo.Country.Name != "" {
			address.WriteString(contactInfo.Country.Name)
		} else if len(contactInfo.Country.Destinations) > 0 {
			address.WriteString(contactInfo.Country.Destinations[0].Name)
		}
	}

	if contactInfo.PostalCode != "" {

		if address.Len() > 0 {
			address.WriteString(", ")
		}

		address.WriteString(contactInfo.PostalCode)
	}

	return address.String()
}

func (m *AttractionDetails) GetPaxInfo() string {

	if m.ConfirmationResponse == nil ||
		m.ConfirmationResponse.Booking == nil ||
		len(m.ConfirmationResponse.Booking.Activities) == 0 ||
		len(m.ConfirmationResponse.Booking.Activities[0].Paxes) == 0 {

		return ""
	}

	activity := m.ConfirmationResponse.Booking.Activities[0]

	var ageInfo bytes.Buffer

	adults := 0
	children := 0

	for _, pax := range activity.Paxes {

		if pax.IsAdult() {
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

func (m *AttractionDetails) GetPaxInfoFromRequest() string {

	if m.BookingRequest == nil {

		return ""
	}

	var ageInfo bytes.Buffer

	adults := 0
	children := 0

	for _, pax := range m.BookingRequest.Paxes {

		if pax.Age == 30 {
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

func (m *AttractionDetails) GetQuestions() []*AttractionDetailsQuestion {

	questions := []*AttractionDetailsQuestion{}

	if m.ConfirmationResponse == nil ||
		m.ConfirmationResponse.Booking == nil ||
		len(m.ConfirmationResponse.Booking.Activities) == 0 ||
		len(m.ConfirmationResponse.Booking.Activities[0].Questions) == 0 {

		return questions
	}

	activity := m.ConfirmationResponse.Booking.Activities[0]

	for _, question := range activity.Questions {

		if question.Question == nil || !question.Question.Required {
			continue
		}

		questions = append(questions, &AttractionDetailsQuestion{
			Question: question.Question.Text,
			Answer:   question.Answer,
		})
	}

	return questions
}

func (m *AttractionDetails) GetVouchers() []*AttractionDetailsVoucher {

	vouchers := []*AttractionDetailsVoucher{}

	if m.ConfirmationResponse == nil ||
		m.ConfirmationResponse.Booking == nil ||
		len(m.ConfirmationResponse.Booking.Activities) == 0 ||
		len(m.ConfirmationResponse.Booking.Activities[0].Vouchers) == 0 {

		return vouchers
	}

	for _, voucher := range m.ConfirmationResponse.Booking.Activities[0].Vouchers {

		if voucher.Language == "ENG" {
			vouchers = append(vouchers, &AttractionDetailsVoucher{VoucherUrl: voucher.Url})
		}
	}

	return vouchers
}

func (m *AttractionDetails) GetSupplierInfo() string {

	if m.ConfirmationResponse == nil ||
		m.ConfirmationResponse.Booking == nil ||
		len(m.ConfirmationResponse.Booking.Activities) == 0 ||
		m.ConfirmationResponse.Booking.Activities[0].Supplier == nil {

		return ""
	}

	supplier := m.ConfirmationResponse.Booking.Activities[0].Supplier

	var supplierInfo bytes.Buffer

	if supplier.Name != "" {
		supplierInfo.WriteString(supplier.Name)
	}

	if supplier.VatNumber != "" {

		if supplierInfo.Len() > 0 {
			supplierInfo.WriteString(", ")
		}

		supplierInfo.WriteString("Vat: ")
		supplierInfo.WriteString(supplier.VatNumber)
	}

	return supplierInfo.String()
}

func (m *AttractionDetails) GetProviderName() string {

	if m.ConfirmationResponse == nil ||
		m.ConfirmationResponse.Booking == nil ||
		len(m.ConfirmationResponse.Booking.Activities) == 0 ||
		m.ConfirmationResponse.Booking.Activities[0].ProviderInformation == nil {

		return ""
	}

	return m.ConfirmationResponse.Booking.Activities[0].ProviderInformation.Name
}

func (m *AttractionDetails) GetPayableByInfo() string {

	if m.ConfirmationResponse == nil ||
		m.ConfirmationResponse.Booking == nil ||
		m.ConfirmationResponse.Booking.PaymentData == nil ||
		m.ConfirmationResponse.Booking.PaymentData.InvoicingCompany == nil {

		return ""
	}

	invoicingCompany := m.ConfirmationResponse.Booking.PaymentData.InvoicingCompany

	var payableByInfo bytes.Buffer

	if invoicingCompany.Name != "" {
		payableByInfo.WriteString(invoicingCompany.Name)
	}

	if invoicingCompany.RegistrationNumber != "" {
		if payableByInfo.Len() > 0 {
			payableByInfo.WriteString(", ")
		}

		payableByInfo.WriteString(invoicingCompany.RegistrationNumber)
	}

	return payableByInfo.String()
}

func (m *AttractionDetails) GetNotes() string {

	if m.ActivityDetail != nil && m.ActivityDetail.Content != nil {
		return m.ActivityDetail.Content.Description
	}

	return ""
}

func (m *AttractionDetails) GetBookingComments() string {

	var comments bytes.Buffer

	if m.ConfirmationResponse != nil && m.ConfirmationResponse.Booking != nil {

		for _, activity := range m.ConfirmationResponse.Booking.Activities {

			if comments.Len() > 0 {
				comments.WriteString("<br />")
			}

			for _, comment := range activity.Comments {

				comments.WriteString(utils.MultiReplaceAll(comment.Text, []string{"\n", "//"}, []string{"<br />", "<br />"}))
			}
		}
	}

	return comments.String()
}

func (m *AttractionDetails) GetCancelPolicies() string {

	return m.CancellationPolicyText
}

func (m *AttractionDetails) GetPaxType(age int) string {

	if m.ActivityDetail != nil && m.ActivityDetail.PaxAmounts != nil {

		for _, amount := range m.ActivityDetail.PaxAmounts {

			if amount.AgeFrom <= age && age <= amount.AgeTo {

				return amount.PaxType
			}
		}
	}

	return ""
}
