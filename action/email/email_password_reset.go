package email

import (
	"errors"
	"fmt"
	"net/url"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendPasswordReset(frontEnd int, passwordReset *repository.PasswordReset) error {

	var data struct {
		Link string
	}

	websiteUrl := m.Context.Profile.GetVariableValueOrEmpty(repository.WebSiteUrlEnum)

	if websiteUrl == "" {
		fmt.Println("SendPasswordReset empty website url ", websiteUrl)
		return errors.New("")
	}

	if frontEnd == 1 {
		data.Link = fmt.Sprintf("%s/password/reset/%s?email=%s&frontend=1", websiteUrl, passwordReset.Token, url.QueryEscape(passwordReset.Email))
	} else {
		fmt.Println("SendPasswordReset not a website ", frontEnd)
		return errors.New("")
	}

	profileId := 1
	if m.Context.Profile != nil && m.Context.Profile.Id > 0 {
		profileId = m.Context.Profile.Id
	}

	profile := m.ProfileRepository.Get(profileId, false)
	affiliateProfile := m.AffiliateProfileRepository.Get(1)

	template := resource.CreatePasswordResetTemplate()

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		fmt.Println(err)
		return err
	}

	emailFrom := m.GenerateEmailFrom(profile, affiliateProfile)

	emailTos := []*utils.EmailAddress{
		{Email: passwordReset.Email},
	}

	subject := "Your Password Reset Link"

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

	return nil
}
