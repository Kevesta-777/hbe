package email

import (
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendMfaEmail(emailFrom *utils.EmailAddress, mfaCode string, userId int) {

	template := resource.CreateMfaCodeTemplate()

	var data struct {
		MfaCode string
	}
	data.MfaCode = mfaCode
	user := m.UserRepository.Get(userId)
	output, _ := ExecuteTemplate(template, &data)
	emailTos := []*utils.EmailAddress{
		{Email: user.Email},
	}

	subject := "Verification Code to log in to Room-Res.com"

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

func (m *EmailAction) SendMfaActionEmail(emailFrom *utils.EmailAddress, mfaCode string, actionName string, userId int) {

	template := resource.CreateMfaCodeTemplate()

	var data struct {
		MfaCode    string
		ActionName string
	}
	data.MfaCode = mfaCode
	user := m.UserRepository.Get(userId)
	output, _ := ExecuteTemplate(template, &data)
	emailTos := []*utils.EmailAddress{
		{Email: user.Email},
	}

	subject := "Verification code to update agent email in the Admin UI."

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
