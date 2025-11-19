package email

import (
	"fmt"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendAgentInvite(userId int) {

	template := resource.CreateAgentInviteEmailTemplate()

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		InviteLink       string
	}

	data.ResourceHelper = resource.ResourceHelperGlobal

	data.User = m.UserRepository.Get(userId)
	data.Agency = m.AgencyRepository.Get(data.User.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)

	apt := ""

	if data.AffiliateProfile.AffiliateProfileDetails != nil {
		apt = data.AffiliateProfile.AffiliateProfileDetails.Apt
	}

	data.InviteLink = fmt.Sprintf("https://room-res.com/agent/invite/%s?apt=%s", data.User.InviteToken, apt)

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		fmt.Println("SendAgentInvite ", err)
		return
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)
	emailTos := []*utils.EmailAddress{&utils.EmailAddress{Email: data.User.Email}}

	subject := "You have been invited to Room-Res.com"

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
