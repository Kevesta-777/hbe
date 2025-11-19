package email

import (
	"fmt"
	"os"
	"time"

	// . "roomres/model"

	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendBookingChanged(userId int, bookingId int, changedContents []string, title, statusText string, needSendEmail bool) {

	template := resource.CreateBookingChangedEmailTemplate()

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile

		BookingId       int
		ChangedContents []string
		StatusText      string
	}

	data.User = m.UserRepository.Get(userId)
	data.Agency = m.AgencyRepository.Get(data.User.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.BookingId = bookingId
	data.ChangedContents = changedContents
	data.StatusText = statusText

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
		return
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)

	emailTos := []*utils.EmailAddress{}
	emailTos = append(emailTos, &utils.EmailAddress{Email: os.Getenv("ROOMRES_AU_SUPPORT_EMAIL")})
	//emailTos = append(emailTos, &utils.EmailAddress{Email: "polarislee1984@gmail.com"})
	subject := title

	if needSendEmail {
		m.EmailClient.SendEmailMulti(
			emailFrom,
			emailTos,
			&utils.EmailBody{
				Subject:  subject,
				HtmlBody: output,
				TextBody: output,
			},
			[]*utils.EmailAttachment{},
		)
	}

	//add comment to booking
	booking := m.BookingRepository.Get(bookingId)
	userName := fmt.Sprintf("%s %s", m.Context.User.FirstName, m.Context.User.LastName)
	note := utils.GenerateBookingNote(utils.GetLocalCompanyTime(time.Now().UTC()), userName, output)
	booking.BookingDetails.Notes = utils.AppendBookingNote(booking.BookingDetails.Notes, []string{note})
	m.BookingRepository.UpdateBookingDetails(repository.BookingDetailsUpdateFlagNotes, booking.BookingId, booking.BookingDetails)
}
