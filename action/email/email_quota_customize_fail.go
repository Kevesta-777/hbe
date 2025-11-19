package email

import (
	"fmt"

	// . "roomres/model"

	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendQuotaCustomizeFail(itineraryTemplateId int, request *model.RequestCustomizeQuoteErrorReport) {

	template := resource.CreateCustomizeQuotaFailureEmailTemplate()
	itineraryTemplate := m.BookingItineraryRepository.Get(itineraryTemplateId)

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile

		UserName     string
		TemplateCode string
		TemplateName string
		StartDate    string
		EmailAddress string
	}

	data.User = m.UserRepository.Get(itineraryTemplate.UserId)
	data.Agency = m.AgencyRepository.Get(data.User.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)

	data.UserName = request.UserName
	data.TemplateCode = itineraryTemplate.Code
	data.TemplateName = itineraryTemplate.Name
	data.StartDate = utils.ConvertStringToTimeWithFormat(request.StartDate, utils.LayoutYYYYMMDD).Format(utils.LayoutDD_Month_YYYY)
	data.EmailAddress = request.Email

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
		return
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)

	emailTos := []*utils.EmailAddress{}
	fmt.Println("data.User.Email", data.User.Email)
	emailTos = append(emailTos, &utils.EmailAddress{Email: data.User.Email})
	//emailTos = append(emailTos, &utils.EmailAddress{Email: "polarislee1984@gmail.com"})
	subject := "Customer couldn't duplicate an itinerary on their chosen date"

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
