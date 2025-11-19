package email

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"

	. "github.com/ahmetb/go-linq"
)

func (m *EmailAction) SendAdminBookingNotification(bookingId int, requestedUserId int, event *models.Event) {

	template := resource.CreateAdminEmailBookingNotificationTemplate()

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		Itinerary        *repository.Itinerary
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		MessageText      string
		MessageRaw       string
	}

	data.Booking = m.BookingRepository.Get(bookingId)
	data.Itinerary = m.BookingItineraryRepository.Get(data.Booking.ItineraryId)
	data.User = m.UserRepository.Get(data.Booking.UserId)
	data.Agency = m.AgencyRepository.Get(data.User.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)

	data.MessageText = event.Message

	{
		messageData, err := json.Marshal(event)

		if err == nil {
			data.MessageRaw = string(messageData)
		}
	}

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)

	emailTos := utils.ConvertToEmailAddresses(utils.GetSupportEmails(data.Booking.ProfileId))

	if !data.Booking.IsConfirmed() {
		emailToAdmins := utils.ConvertToEmailAddresses(utils.GetAdminEmails(data.Booking.ProfileId))

		From(emailTos).Union(From(emailToAdmins)).ToSlice(&emailTos)
	}

	//fmt.Sprintf("admin emails >>%v<< \n", utils.GetAdminEmails(data.Booking.ProfileId))

	subject := fmt.Sprintf("Booking Notification #%d for %s", data.Booking.BookingId, data.Booking.CustomerName)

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
