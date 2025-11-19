package email

import (
	"encoding/json"
	"fmt"
	"roomres/providers/directsupplier"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
	"strconv"
	"strings"
)

func (m *EmailAction) SendEmailToArrivia(bookingId int) {

	type RoomInfo struct {
		RoomNumber string
		GuestName  string
	}

	var data struct {
		HotelName      string
		CustomerName   string
		CheckInDate    string
		CheckOutDate   string
		NumberOfNights int
		RoomName       string
		NumberOfRooms  int
		BookingRef     string

		Rooms []*RoomInfo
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

	data.Rooms = []*RoomInfo{}

	for i, room := range booking.BookingDetails.Rooms {

		data.Rooms = append(data.Rooms, &RoomInfo{
			RoomNumber: strconv.Itoa(i + 1),
			GuestName:  fmt.Sprintf("%s %s", room.Guests[0].FirstName, room.Guests[0].LastName),
		})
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

	var template = resource.CreateDSArriviaBookingConfirmationTemplate()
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

	subject := fmt.Sprintf("Booking %s, %s, %d night(s)", data.HotelName, data.CheckInDate, booking.GetLos())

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
