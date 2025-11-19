package utils

import (
	"encoding/base64"
	"fmt"
	"log"
	"os"

	sendgrid "github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

type EmailAddress struct {
	Name  string
	Email string
}

type EmailBody struct {
	Subject string

	HtmlBody string
	TextBody string

	Attachments []*EmailAttachment
}

type EmailAttachment struct {
	ContentId string
	Type      string
	Name      string
	Payload   []byte
}

type EmailClient struct {
	ApiKey string
}

func NewEmailClient() *EmailClient {
	return &EmailClient{
		ApiKey: os.Getenv("SENDGRID_API_KEY"),
	}
}

func (m *EmailClient) SendEmail(from *EmailAddress, to *EmailAddress, body *EmailBody, attachments []*EmailAttachment) {

	fromAddr := mail.NewEmail(from.Name, from.Email)
	toAddr := mail.NewEmail(to.Name, to.Email)
	message := mail.NewSingleEmail(fromAddr, body.Subject, toAddr, body.TextBody, body.HtmlBody)

	for _, attachment := range attachments {

		a := mail.NewAttachment()
		a.SetContent(base64.StdEncoding.EncodeToString(attachment.Payload))
		a.SetType(attachment.Type)
		a.SetFilename(attachment.Name)
		a.SetDisposition("attachment")
		a.SetContentID(attachment.ContentId)
		message.AddAttachment(a)
	}
	// m.ApiKey = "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"
	client := sendgrid.NewSendClient(m.ApiKey)
	response, err := client.Send(message)

	if err != nil {
		log.Println(err)
	} else {
		fmt.Println(response.StatusCode)
		fmt.Println(response.Body)
		fmt.Println(response.Headers)
	}
}

func (m *EmailClient) SendEmailMulti(from *EmailAddress, tos []*EmailAddress, body *EmailBody, attachments []*EmailAttachment) {

	for _, to := range tos {

		m.SendEmail(from, to, body, attachments)
	}
}
