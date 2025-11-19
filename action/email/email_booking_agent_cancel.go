package email

import (
	"fmt"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
	"time"
)

func (m *EmailAction) SendAgentCancelationRequest(bookingId int, requestedUserId int) {

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		Checksum         string
	}

	data.ResourceHelper = resource.ResourceHelperGlobal

	data.Booking = m.BookingRepository.Get(bookingId)
	data.User = m.UserRepository.Get(data.Booking.UserId)
	data.Agency = m.AgencyRepository.Get(data.User.AgencyId)

	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)

	//requestedByUser := m.UserRepository.Get(requestedUserId)
	subject := fmt.Sprintf("Booking #%d Cancellation for %s has been requested", data.Booking.BookingId, data.Booking.CustomerName)
	checksum, checksumErr := utils.EncryptText(subject + "|" + data.User.Email + "|" + time.Now().String())
	data.Checksum = utils.Ternary(checksumErr == nil, checksum, "")

	template := resource.CreateEmailCancellationRequestTemplate(data.Agency.ProfileId)

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)

	/*emailTos := []*utils.EmailAddress{
		&utils.EmailAddress{Email: data.User.Email},
	}

	if data.User.Id != requestedByUser.Id {
		emailTos = append(emailTos, &utils.EmailAddress{Email: requestedByUser.Email})
	}*/

	//emailTos := utils.ConvertToEmailAddresses(utils.GetSupportEmails(data.Booking.ProfileId))
	emailTos := utils.ConvertToEmailAddresses(utils.GetSupportBEmails(data.Booking.ProfileId))
	emailTos = append(emailTos, &utils.EmailAddress{Email: data.User.Email})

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
