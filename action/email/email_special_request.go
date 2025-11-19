package email

import (
	"fmt"
	"strconv"

	// . "roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendSpecialrequest(bookingId int, text string) {

	template := resource.CreateAdminEmailSpecialRequestTemplate()

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		Itinerary        *repository.Itinerary
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		Provider         *repository.Provider
		Hotel            *repository.Hotel
		NumOfRoomDisplay int
		ProviderInfo     string
		Coupon           string
		IsAu             bool
		IsAuNonGst       bool
		BookingDate      string
		Text             string
	}

	data.ResourceHelper = resource.ResourceHelperGlobal

	data.Booking = m.BookingRepository.Get(bookingId)
	data.Itinerary = m.BookingItineraryRepository.Get(data.Booking.ItineraryId)
	data.User = m.UserRepository.Get(data.Booking.UserId)
	data.Agency = m.AgencyRepository.Get(data.User.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.Provider = m.ProviderRepository.Get(data.Booking.ProviderId)
	data.Hotel = m.HotelRepository.Get(data.Booking.HotelId)
	data.ProviderInfo = m.GenerateBookingProviderInfo(data.Booking)
	data.Coupon = "yes"
	data.IsAu = repository.IsAu(data.Provider, data.Hotel)
	data.IsAuNonGst = !data.Provider.IsAuGst()
	data.NumOfRoomDisplay = data.Booking.GetNumRooms()
	data.Text = text

	data.BookingDate = ""

	if data.Booking.PaidAt.Valid {
		data.BookingDate = utils.GetLocalCompanyTime(data.Booking.PaidAt.Time).Format(utils.LayoutDDMMYYYY)
	}

	output, err := ExecuteTemplate(template, &data)
	// fmt.Println("output--->", output)
	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)
	emailTos := utils.ConvertToEmailAddresses(utils.GetSupportBEmails(data.Booking.ProfileId))

	subject := fmt.Sprintf("Special Request for %s with %s", data.Booking.ProviderBookingRef, data.Provider.Name)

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

func (m *EmailAction) SendSpecialrequestWithOption(specialRequestId int, bookingId int, text string, requestType int) {

	template := resource.CreateAdminEmailSpecialRequestTemplate()
	templateByType := resource.CreateAdminEmailSpecialRequestByTypeTemplate()

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		Itinerary        *repository.Itinerary
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		Provider         *repository.Provider
		Hotel            *repository.Hotel
		NumOfRoomDisplay int
		ProviderInfo     string
		Coupon           string
		IsAu             bool
		IsAuNonGst       bool
		BookingDate      string
		Text             string
	}

	data.ResourceHelper = resource.ResourceHelperGlobal

	data.Booking = m.BookingRepository.Get(bookingId)
	data.Itinerary = m.BookingItineraryRepository.Get(data.Booking.ItineraryId)
	data.User = m.UserRepository.Get(data.Booking.UserId)
	data.Agency = m.AgencyRepository.Get(data.User.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.Provider = m.ProviderRepository.Get(data.Booking.ProviderId)
	data.Hotel = m.HotelRepository.Get(data.Booking.HotelId)
	data.ProviderInfo = m.GenerateBookingProviderInfo(data.Booking)
	data.Coupon = "yes"
	data.IsAu = repository.IsAu(data.Provider, data.Hotel)
	data.IsAuNonGst = !data.Provider.IsAuGst()
	data.NumOfRoomDisplay = data.Booking.GetNumRooms()
	specialRequest := m.BookingRepository.GetBookingAgentRequest(specialRequestId)
	data.Text = specialRequest.RequestMessage

	data.BookingDate = ""

	if data.Booking.PaidAt.Valid {
		data.BookingDate = utils.GetLocalCompanyTime(data.Booking.PaidAt.Time).Format(utils.LayoutDDMMYYYY)
	}

	output, err := ExecuteTemplate(template, &data)
	outputByType, errByType := ExecuteTemplate(templateByType, &data)

	if errByType != nil {
		fmt.Println("error by type: -->", errByType)
	}

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)
	emailTos := utils.ConvertToEmailAddresses(utils.GetSupportBEmails(data.Booking.ProfileId))

	// subject := fmt.Sprintf("Special Request for %s with %s", data.Booking.ProviderBookingRef, data.Provider.Name)
	subject := ""
	if requestType == 1 {

		// subject := fmt.Sprintf("Special Request for %s with %s", data.Booking.ProviderBookingRef, data.Provider.Name)
		subject = fmt.Sprintf("%s | %s | %s | Special Request For %s with %s", data.Booking.CheckIn.Format("02-Jan-2006"), strconv.Itoa(data.Booking.BookingId), data.Booking.CustomerName, data.Booking.ProviderBookingRef, data.Provider.Name)
	} else {

		requestName := ""
		if requestType == 2 {
			requestName = "Amendment Request"
		}
		if requestType == 3 {
			requestName = "Additional Information"
		}
		if requestType == 4 {
			requestName = "Refund Request"
		}
		if requestType == 5 {
			requestName = "Post Travel Complaint"
		}
		subject = fmt.Sprintf("%s | %s | %s | %s ", data.Booking.CheckIn.Format("02-Jan-2006"), strconv.Itoa(data.Booking.BookingId), data.Booking.CustomerName, requestName)
	}

	finalOutput := output
	if requestType != 1 {
		fmt.Println("request type is ----> ", requestType)
		finalOutput = outputByType
	}
	m.EmailClient.SendEmailMulti(
		emailFrom,
		emailTos,
		&utils.EmailBody{
			Subject:  subject,
			HtmlBody: finalOutput,
			TextBody: subject,
		},
		[]*utils.EmailAttachment{},
	)

}

func (m *EmailAction) SendSpecialrequestWithOptionToAgent(specialRequestId int, bookingId int, text string, requestType int) {

	// template := resource.CreateAdminEmailSpecialRequestTemplate()
	templateByType := resource.CreateAdminEmailSpecialRequestByTypeTemplateForAgent()

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		Itinerary        *repository.Itinerary
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		Provider         *repository.Provider
		Hotel            *repository.Hotel
		NumOfRoomDisplay int
		ProviderInfo     string
		Coupon           string
		IsAu             bool
		IsAuNonGst       bool
		BookingDate      string
		Text             string
		EnquiryType      string
		Phone            string
	}

	data.ResourceHelper = resource.ResourceHelperGlobal

	data.Booking = m.BookingRepository.Get(bookingId)
	data.Itinerary = m.BookingItineraryRepository.Get(data.Booking.ItineraryId)
	data.User = m.UserRepository.Get(data.Booking.UserId)
	data.Agency = m.AgencyRepository.Get(data.User.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.Provider = m.ProviderRepository.Get(data.Booking.ProviderId)
	data.Hotel = m.HotelRepository.Get(data.Booking.HotelId)
	data.ProviderInfo = m.GenerateBookingProviderInfo(data.Booking)
	data.Coupon = "yes"
	data.IsAu = repository.IsAu(data.Provider, data.Hotel)
	data.IsAuNonGst = !data.Provider.IsAuGst()
	data.NumOfRoomDisplay = data.Booking.GetNumRooms()
	specialRequest := m.BookingRepository.GetBookingAgentRequest(specialRequestId)
	data.Text = specialRequest.RequestMessage
	data.Phone = utils.GeneratePhoneNumberFromCountryCode(data.Profile.Id)
	requestName := "Special Request"
	if requestType == 2 {
		requestName = "Amendment Request"
	}
	if requestType == 3 {
		requestName = "Additional Information"
	}
	if requestType == 4 {
		requestName = "Refund Request"
	}
	if requestType == 5 {
		requestName = "Post Travel Complaint"
	}

	data.EnquiryType = requestName

	data.BookingDate = ""

	if data.Booking.PaidAt.Valid {
		data.BookingDate = utils.GetLocalCompanyTime(data.Booking.PaidAt.Time).Format(utils.LayoutDDMMYYYY)
	}

	outputByType, errByType := ExecuteTemplate(templateByType, &data)
	if errByType != nil {
		fmt.Println("error by type: -->", errByType)
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)
	emailTos := []*utils.EmailAddress{}
	emailTos = append(emailTos, &utils.EmailAddress{Email: data.User.Email})

	subject := fmt.Sprintf("Your booking enquiry for %d", data.Booking.BookingId)

	finalOutput := outputByType

	m.EmailClient.SendEmailMulti(
		emailFrom,
		emailTos,
		&utils.EmailBody{
			Subject:  subject,
			HtmlBody: finalOutput,
			TextBody: subject,
		},
		[]*utils.EmailAttachment{},
	)

}
