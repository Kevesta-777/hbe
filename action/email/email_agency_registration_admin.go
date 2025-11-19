package email

import (
	"fmt"
	"html/template"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
	"strings"
)

func (m *EmailAction) SendAgencyRegistrationAdmin(userId int) {

	var data struct {
		AgentName        string
		Agency           *repository.Agency
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
	}

	user := m.UserRepository.Get(userId)
	data.AgentName = user.FirstName
	data.Agency = m.AgencyRepository.Get(user.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)

	var template = &template.Template{}

	//MARKET SPECIFIC LOGIC
	if data.Agency.ProfileId == repository.ProfileIdAuEnum {
		template = resource.CreateAgencyRegistrationAU()
	} else if data.Agency.ProfileId == repository.ProfileIdUsEnum {
		template = resource.CreateAgencyRegistrationUS()
	} else if data.Agency.ProfileId == repository.ProfileIdNzEnum {
		template = resource.CreateAgencyRegistrationNZ()
	} else if data.Agency.ProfileId == repository.ProfileIdInEnum {
		template = resource.CreateAgencyRegistrationIN()
	} else {
		fmt.Println("SendAgencyRegistrationAdmin profile ", data.Agency.ProfileId, " not found")
		return
	}

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		fmt.Println(err)
		return
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)
	emailAdmins := utils.ConvertToEmailAddresses(utils.GetSupportBEmails(data.Agency.ProfileId))

	uniqueEmails := []*utils.EmailAddress{emailFrom}

	for _, adminEmail := range emailAdmins {

		found := false
		for _, uniqueEmail := range uniqueEmails {

			if strings.ToLower(adminEmail.Email) == strings.ToLower(uniqueEmail.Email) {
				found = true
				break
			}
		}

		if !found {
			uniqueEmails = append(uniqueEmails, adminEmail)
		}
	}

	emailTos := uniqueEmails

	subject := "Your Room-Res.com account is being registered"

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
