package email

import (
	"fmt"
	"html/template"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendProfileActivation(agencyId int) {

	var data struct {
		AgentName        string
		Agency           *repository.Agency
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
	}

	data.Agency = m.AgencyRepository.Get(agencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	leadAgents := m.UserRepository.ListByAgencyIdAndRole(agencyId, []string{repository.ROLE_ADMIN, repository.ROLE_AGENT_ADMIN})
	data.AgentName = leadAgents[0].FirstName

	var template = &template.Template{}
	//MARKET SPECIFIC LOGIC
	if data.Agency.ProfileId == 1 {
		template = resource.CreateAUProfileActivationTemplate()
	} else if data.Agency.ProfileId == 2 {
		template = resource.CreateUSProfileActivationTemplate()
	} else if data.Agency.ProfileId == 3 {
		template = resource.CreateNZProfileActivationTemplate()
	} else if data.Agency.ProfileId == 4 {
		template = resource.CreateINProfileActivationTemplate()
	}
	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		fmt.Println(err)
		return
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)

	if len(leadAgents) == 0 {
		fmt.Println("Lead agent doesn't exist!")
	}
	fmt.Println("leadAgent:", leadAgents[0])

	emailTos := []*utils.EmailAddress{
		&utils.EmailAddress{Email: leadAgents[0].Email},
	}

	subject := "You are ready to go with Room-Res.com"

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
