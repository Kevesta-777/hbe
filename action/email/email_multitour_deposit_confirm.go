package email

import (
	"fmt"
	"roomres/model"
	"sort"
	"time"

	. "github.com/ahmetb/go-linq"

	// . "roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendAgentMultiTourDepositConfirmation(bookingId int, requestedUserId int, bookingStatusBeforeConfirmation int) {
	template := resource.CreateAgentEmailMultiTourDepositConfimationRequestTemplate()

	var data struct {
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		User             *repository.User
		Agency           *repository.Agency
		Booking          *repository.Booking
		CancelDeadLine   string
		ItineraryLink    string
	}

	data.Booking = m.BookingRepository.Get(bookingId)

	multitour, err := model.NewMultiTourBookingDbFromBooking(data.Booking)

	if err != nil {

		m.Context.Log.LogEvent(utils.EventTypeError,
			fmt.Sprintf("SendAgentMultiTourDepositConfirmation Error %v", *data.Booking),
			fmt.Sprintf("%s", err),
		)

		return
	}

	data.User = m.UserRepository.Get(data.Booking.UserId)
	data.Agency = m.AgencyRepository.Get(data.User.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)

	multitourDetails := multitour.Details
	if multitourDetails.ActivityDetail == nil || multitourDetails.ActivityDetail.CancellationPolicy == nil ||
		len(multitourDetails.ActivityDetail.CancellationPolicy.PenaltyRules) == 0 {
		cxlDeadline := utils.GetCurrentLocalCompanyTime().AddDate(0, 0, 1)
		data.CancelDeadLine = cxlDeadline.Format(utils.LayoutDD_MMM_YYYY_HH_MM)
	} else {
		var cxlDeadline time.Time

		penaltyRules := multitourDetails.ActivityDetail.CancellationPolicy.PenaltyRules

		sort.Slice(penaltyRules, func(i, j int) bool {
			return penaltyRules[i].CutoffHours < penaltyRules[j].CutoffHours
		})

		hours := penaltyRules[0].CutoffHours

		cxlDeadline, _ = time.Parse(utils.LayoutYYYYMMDD, multitourDetails.BookingRequest.From)
		cxlDeadline = cxlDeadline.Add(-time.Hour * time.Duration(hours))
		cxlDeadline = cxlDeadline.AddDate(0, 0, -29)

		if cxlDeadline.Before(utils.GetCurrentLocalCompanyTime()) {
			cxlDeadline = utils.GetCurrentLocalCompanyTime().AddDate(0, 0, 1)
		}

		data.CancelDeadLine = cxlDeadline.Format(utils.LayoutDD_MMM_YYYY_HH_MM)
	}
	data.ItineraryLink = fmt.Sprintf("https://www.room-res.com/account/itinerary?id=%d", data.Booking.ItineraryId)

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)

	emailTos := []*utils.EmailAddress{
		&utils.EmailAddress{Email: data.User.Email},
		// &utils.EmailAddress{Email: "polarislee1984@gmail.com"},
	}

	subject := fmt.Sprintf("MultiTour Booking Deposit Confirmation #%d for %s", data.Booking.BookingId, data.Booking.CustomerName)
	m.EmailClient.SendEmailMulti(
		emailFrom,
		emailTos,
		&utils.EmailBody{
			Subject:  subject,
			HtmlBody: output,
			TextBody: subject,
		},
		nil,
	)
}

func (m *EmailAction) SendAdminMultiTourDepositConfirmation(bookingId int, requestedUserId int, message string) {

	template := resource.CreateAdminEmailConfimationRequestTemplate()

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		Itinerary        *repository.Itinerary
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		Provider         *repository.Provider
		ProviderInfo     string
		Coupon           string
		IsAu             bool
		IsAuNonGst       bool
		BookingDate      string
		Message          string
	}

	data.ResourceHelper = resource.ResourceHelperGlobal

	data.Booking = m.BookingRepository.Get(bookingId)
	data.Itinerary = m.BookingItineraryRepository.Get(data.Booking.ItineraryId)
	data.User = m.UserRepository.Get(data.Booking.UserId)
	data.Agency = m.AgencyRepository.Get(data.User.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.Provider = m.ProviderRepository.Get(data.Booking.ProviderId)
	data.ProviderInfo = m.GenerateBookingProviderInfo(data.Booking)
	data.Coupon = "yes"
	data.IsAu = true
	data.IsAuNonGst = !data.Provider.IsAuGst()

	data.Message = message

	data.BookingDate = ""

	if data.Booking.PaidAt.Valid {
		data.BookingDate = utils.GetLocalCompanyTime(data.Booking.PaidAt.Time).Format(utils.LayoutDDMMYYYY)
	}

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)

	emailTos := utils.ConvertToEmailAddresses(utils.GetSupportEmails(data.Booking.ProfileId))

	if !data.Booking.IsConfirmed() {
		emailToAdmins := utils.ConvertToEmailAddresses(utils.GetAdminEmails(data.Booking.ProfileId))

		From(emailTos).Union(From(emailToAdmins)).ToSlice(&emailTos)
	}

	//fmt.Sprintf("admin emails >>%v<< \n", utils.GetAdminEmails(data.Booking.ProfileId))

	subject := fmt.Sprintf("MultiTour Booking Confirmation #%d for %s", data.Booking.BookingId, data.Booking.CustomerName)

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
