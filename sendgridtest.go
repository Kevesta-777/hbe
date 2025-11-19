package main

import (
	"fmt"
	"log"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

func main() {
	from := mail.NewEmail("Test Test ", "dmitry@room-res.com")
	subject := "Test email "
	to := mail.NewEmail("Example User", "dmitry@room-res.com")
	plainTextContent := "Go Test "
	htmlContent := "<strong>Go Test</strong>"

	message := mail.NewSingleEmail(from, subject, to, plainTextContent, htmlContent)
	client := sendgrid.NewSendClient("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")
	response, err := client.Send(message)
	if err != nil {
		log.Println(err)
	} else {
		fmt.Println(response.StatusCode)
		fmt.Println(response.Body)
		fmt.Println(response.Headers)
	}
}
