package email

import (
	"fmt"
	"log"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendArcherActivation(emailFrom *utils.EmailAddress, agencyId int, userId int) {

	template := resource.CreateArcherActivationTemplate()

	var data struct {
		Agency     *repository.Agency
		Agent      *repository.User
		InviteLink string
	}

	data.Agent = m.UserRepository.Get(userId)
	data.Agency = m.AgencyRepository.Get(agencyId)
	data.InviteLink = fmt.Sprintf("https://room-res.com/agent/invite/%s?apt=YHUNTO84", data.Agent.InviteToken)

	if data.Agent.AgencyId != data.Agency.Id {
		panic("Agent does not match agency")
	}

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		log.Fatal(err)
	}

	emailTos := []*utils.EmailAddress{
		&utils.EmailAddress{Email: data.Agent.Email},
	}

	subject := "Your invitation to join Room-Res.com"

	//fmt.Printf("%s", output)

	//return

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
