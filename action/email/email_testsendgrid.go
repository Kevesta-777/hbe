package email

import (
	"roomres/utils"
)

func (m *EmailAction) SendTestEmail() {

	emailTos := []*utils.EmailAddress{
		{Email: "sendgridtesting@gmail.com"},
	}

	emailFrom := &utils.EmailAddress{Email: "support@room-res.com"}

	subject := "Send Grid Test email"

	m.EmailClient.SendEmailMulti(
		emailFrom,
		emailTos,
		&utils.EmailBody{
			Subject:  subject,
			HtmlBody: "Test ",
			TextBody: subject,
		},
		[]*utils.EmailAttachment{},
	)

}
