package email

import (
	"fmt"
	// . "roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendAllQuotaLike(title string, userIds []int, isTemplate bool, itineraryCode, quoteLink, itineraryLink, customerName, customerEmail string) {

	for _, id := range userIds {
		m.SendQuotaLike(title, id, isTemplate, itineraryCode, quoteLink, itineraryLink, customerName, customerEmail)
	}
}

func (m *EmailAction) SendQuotaLike(title string, userId int, isTemplate bool, itineraryCode, quoteLink, itineraryLink, customerName, customerEmail string) {

	template := resource.CreateQuotaLikeEmailTemplate()

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		ItineraryCode    string
		QuoteLink        string
		ItineraryLink    string
		CustomerName     string
		CustomerEmail    string
		IsTemplate       bool
	}

	data.ResourceHelper = resource.ResourceHelperGlobal

	data.User = m.UserRepository.Get(userId)
	data.Agency = m.AgencyRepository.Get(data.User.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)

	data.IsTemplate = isTemplate
	data.ItineraryCode = itineraryCode
	data.QuoteLink = quoteLink
	data.ItineraryLink = itineraryLink
	data.CustomerEmail = customerEmail
	data.CustomerName = customerName

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)

	emailTos := utils.ConvertToEmailAddresses(utils.GetSupportBEmails(data.Profile.Id))
	emailTos = append(emailTos, &utils.EmailAddress{Email: data.User.Email})
	subject := fmt.Sprintf(title)

	// fmt.Println("send email", emailFrom, emailTos, subject, output)

	// for _, email := range emailTos {
	// 	fmt.Println(email.Email)
	// }

	m.EmailClient.SendEmailMulti(
		emailFrom,
		emailTos,
		&utils.EmailBody{
			Subject:  subject,
			HtmlBody: output,
			TextBody: output,
		},
		[]*utils.EmailAttachment{},
	)
}
