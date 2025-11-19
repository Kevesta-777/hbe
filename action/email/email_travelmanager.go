package email

import (
	"fmt"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendTravelManagerActivation(emailFrom *utils.EmailAddress, agencyId int, userId int) {

	template := resource.CreateTravelManagerActivationTemplate()

	var data struct {
		Agency     *repository.Agency
		Agent      *repository.User
		InviteLink string
	}

	data.Agent = m.UserRepository.Get(userId)
	data.Agency = m.AgencyRepository.Get(agencyId)
	data.InviteLink = fmt.Sprintf("https://room-res.com/agent/invite/%s?apt=GHKL8977HJ", data.Agent.InviteToken)

	if data.Agent.AgencyId != data.Agency.Id {
		panic("Agent does not match agency")
	}

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	emailTos := []*utils.EmailAddress{
		&utils.EmailAddress{Email: data.Agent.Email},
	}

	/*
		emailTos := []*utils.EmailAddress{
			&utils.EmailAddress{Email: "dmitry@room-res.com"},
		}

	*/

	subject := fmt.Sprintf("Room-Res.com Account Activation for %s", data.Agency.Name)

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
