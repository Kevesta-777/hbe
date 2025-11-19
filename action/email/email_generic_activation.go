package email

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendGenericActivation(emailFrom *utils.EmailAddress, agencyId int, userId int) {

	agent := m.UserRepository.Get(userId)
	agency := m.AgencyRepository.Get(agencyId)

	var emailObj = m.GenerateGenericActivationEmail(agency, agent)

	if emailObj == nil {
		return
	}

	emailTos := []*utils.EmailAddress{
		&utils.EmailAddress{Email: agent.Email},
	}

	//fmt.Printf("%s", output)

	//return

	m.EmailClient.SendEmailMulti(
		emailFrom,
		emailTos,
		&utils.EmailBody{
			Subject:  emailObj.Subject,
			HtmlBody: emailObj.Body,
			TextBody: emailObj.Body,
		},
		[]*utils.EmailAttachment{},
	)
}

func (m *EmailAction) GenerateGenericActivationEmail(agency *repository.Agency, user *repository.User) *model.Email {

	template := resource.CreateGenericActivationTemplate()

	var data struct {
		Agency           *repository.Agency
		Agent            *repository.User
		AffiliateProfile *repository.AffiliateProfile
		Profile          *repository.Profile
		InviteLink       string
	}

	data.Agent = user
	data.Agency = agency
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)

	apt := ""

	if data.AffiliateProfile.AffiliateProfileDetails != nil {
		apt = data.AffiliateProfile.AffiliateProfileDetails.Apt
	}

	data.InviteLink = fmt.Sprintf("https://room-res.com/agent/invite/%s?apt=%s", data.Agent.InviteToken, apt)

	if data.Agent.AgencyId != data.Agency.Id {
		fmt.Println("Agent does not match agency")

		return nil
	}

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)

		return nil
	}

	subject := fmt.Sprintf("Room-Res.com Account Activation for %s", data.Agency.Name)

	return &model.Email{
		Subject: subject,
		Body:    output,
	}
}
