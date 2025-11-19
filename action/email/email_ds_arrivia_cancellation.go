package email

import (
	"encoding/json"
	"fmt"
	"roomres/providers/directsupplier"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
	"strings"
)

func (m *EmailAction) SendCancellationEmailToArrivia(bookingId int) {

	var data struct {
		HotelName               string
		CustomerName            string
		CheckInDate             string
		CheckOutDate            string
		NumberOfNights          int
		RoomName                string
		NumberOfRooms           int
		HotelConfirmationNumber string
		BookingRef              string
	}

	booking := m.BookingRepository.Get(bookingId)
	data.HotelName = booking.BookingDetails.HotelName
	data.CustomerName = booking.CustomerName
	data.CheckInDate = booking.CheckIn.Format("02-Jan-2006")
	data.CheckOutDate = booking.CheckOut.Format("02-Jan-2006")
	data.NumberOfNights = booking.GetNumNights()
	data.RoomName = booking.RoomType
	data.NumberOfRooms = booking.GetNumRooms()
	data.BookingRef = booking.ProviderBookingRef
	if booking.Hcn != "" {
		data.HotelConfirmationNumber = booking.Hcn
	} else {
		data.HotelConfirmationNumber = "N/A"
	}

	profile := m.ProfileRepository.Get(booking.ProfileId, true)
	affiliateProfile := m.AffiliateProfileRepository.Get(booking.AffiliateProfileId)
	dsProfileVariable := profile.GetVariableValueOrDefault(repository.DirectSupplierSettingsEnum, "")
	var directSupplierSettings *directsupplier.DirectSupplierSettings

	err := json.Unmarshal([]byte(dsProfileVariable), &directSupplierSettings)
	if err != nil {
		fmt.Println(err)
		return
	}

	partner := m.DsPartnerRepository.Get(directSupplierSettings.PartnerId)
	if partner == nil {
		fmt.Println("Not found partner", directSupplierSettings.PartnerId)
		return
	}

	if partner.ReservationEmailRecipients == "" {
		fmt.Println("Not found receipients from partner", directSupplierSettings.PartnerId)
		return
	}

	var template = resource.CreateDSArriviaBookingCancellationTemplate()
	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		fmt.Println(err)
		return
	}

	emailFrom := m.GenerateEmailFrom(profile, affiliateProfile)
	emailTos := []*utils.EmailAddress{}

	for _, email := range strings.Split(partner.ReservationEmailRecipients, ",") {
		emailTos = append(emailTos, &utils.EmailAddress{
			Email: email,
		})
	}

	subject := fmt.Sprintf("Booking Cancellation - %s, %s", data.HotelName, data.CheckInDate)

	m.EmailClient.SendEmailMulti(
		emailFrom,
		emailTos,
		&utils.EmailBody{
			Subject:  subject,
			HtmlBody: output,
			TextBody: subject,
		},
		[]*utils.EmailAttachment{},
	)
}
