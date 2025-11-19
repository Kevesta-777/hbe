package email

import (
	"fmt"
	"os"
	"strings"

	// . "roomres/model"

	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendQuotaCustomizeHoldSuccess(userId int, customerName, email, mobileNumber, guid string, itinerary *repository.Itinerary, customerQuota *model.ItineraryQuota) {

	template := resource.CreateCustomizeQuotaHoldSuccessEmailTemplate()
	itineraryTemplateId := itinerary.OriginalItineraryId.Int64

	itineraryTemplate := m.BookingItineraryRepository.Get(int(itineraryTemplateId))

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		CustomerName     string
		FirstName        string
		TemplateCode     string
		TemplateName     string
		FirstCheckIn     string

		TemplateUrl    string
		EmailAddress   string
		PhoneNumber    string
		CustomQuoteUrl string
		QuotePrice     string
		ItineraryUrl   string
	}

	data.User = m.UserRepository.Get(userId)
	data.Agency = m.AgencyRepository.Get(data.User.AgencyId)
	data.CustomerName = customerName
	data.FirstName = customerQuota.CustomerFirstName
	data.TemplateCode = itineraryTemplate.Code
	data.TemplateName = itineraryTemplate.Name
	if itinerary.FirstCheckIn.Valid {
		data.FirstCheckIn = itinerary.FirstCheckIn.Time.Format(utils.LayoutYYYYMMDD)
	}
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.TemplateUrl = fmt.Sprintf("https://room-res.com/account/itinerary?id=%d", itineraryTemplateId)
	data.EmailAddress = email
	data.PhoneNumber = mobileNumber

	agency := m.AgencyRepository.Get(customerQuota.AgencyId)
	data.CustomQuoteUrl = fmt.Sprintf("https://room-res.com/CustomerQuote/%s?id=%s", strings.Replace(agency.Name, " ", "_", -1), guid)
	data.QuotePrice = customerQuota.Total
	data.ItineraryUrl = fmt.Sprintf("https://room-res.com/account/itinerary?id=%d", itinerary.Id)

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
		return
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)

	emailTos := []*utils.EmailAddress{}
	emailTos = append(emailTos, &utils.EmailAddress{Email: data.User.Email})
	//emailTos = append(emailTos, &utils.EmailAddress{Email: "polarislee1984@gmail.com"})
	subject := "Great News! A customer has created their own itinerary from one of your templates"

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

func (m *EmailAction) SendQuotaCustomizeHoldFailure(userId int, customerName, email, mobileNumber, guid string, itinerary *repository.Itinerary, customerQuota *model.ItineraryQuota, bookingStatusList []string) {

	template := resource.CreateCustomizeQuotaHoldFailureEmailTemplate()
	itineraryTemplateId := itinerary.OriginalItineraryId.Int64

	itineraryTemplate := m.BookingItineraryRepository.Get(int(itineraryTemplateId))

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		CustomerName     string
		FirstName        string
		TemplateCode     string
		TemplateName     string
		FirstCheckIn     string

		TemplateUrl       string
		EmailAddress      string
		PhoneNumber       string
		CustomQuoteUrl    string
		QuotePrice        string
		ItineraryUrl      string
		BookingStatusList []string
	}

	data.User = m.UserRepository.Get(userId)
	data.Agency = m.AgencyRepository.Get(data.User.AgencyId)
	data.CustomerName = customerName
	data.FirstName = customerQuota.CustomerFirstName
	data.TemplateCode = itineraryTemplate.Code
	data.TemplateName = itineraryTemplate.Name
	if itinerary.FirstCheckIn.Valid {
		data.FirstCheckIn = itinerary.FirstCheckIn.Time.Format(utils.LayoutYYYYMMDD)
	}
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.TemplateUrl = fmt.Sprintf("https://room-res.com/account/itinerary?id=%d", itineraryTemplateId)
	data.EmailAddress = email
	data.PhoneNumber = mobileNumber
	data.BookingStatusList = bookingStatusList

	agency := m.AgencyRepository.Get(customerQuota.AgencyId)
	data.CustomQuoteUrl = fmt.Sprintf("https://room-res.com/CustomerQuote/%s?id=%s", strings.Replace(agency.Name, " ", "_", -1), guid)
	data.QuotePrice = customerQuota.Total
	data.ItineraryUrl = fmt.Sprintf("https://room-res.com/account/itinerary?id=%d", itinerary.Id)

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
		return
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)

	emailTos := []*utils.EmailAddress{}
	emailTos = append(emailTos, &utils.EmailAddress{Email: data.User.Email})
	//emailTos = append(emailTos, &utils.EmailAddress{Email: "polarislee1984@gmail.com"})
	subject := "Great News! A customer has created their own itinerary from one of your templates"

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

	emailTos = []*utils.EmailAddress{}
	emailTos = append(emailTos, &utils.EmailAddress{Email: os.Getenv("ROOMRES_AU_SUPPORT_EMAIL")})
	//emailTos = append(emailTos, &utils.EmailAddress{Email: "polarislee1984@gmail.com"})
	subject = "Customer Quote Failed To Hold"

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
