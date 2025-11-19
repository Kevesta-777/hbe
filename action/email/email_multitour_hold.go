package email

import (
	"fmt"
	"roomres/model"

	// . "roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendAgentMultiTourBookingHoldConfirmation(bookingId int, requestedUserId int) {

	template := resource.CreateAgentEmailMultiTourBookingHoldConfimationRequestTemplate()

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		MultiTour        *model.MultiTourDetails
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		Provider         *repository.Provider
		ProviderInfo     string
		Coupon           string
		IsAu             bool
		IsAuNonGst       bool
		BookingDate      string
		DisplayPayment   bool

		DeferPaymentDate string

		DisplayGstMessage bool
		GstMessage        string

		DeferredConfirmed bool
	}

	data.ResourceHelper = resource.ResourceHelperGlobal

	data.Booking = m.BookingRepository.Get(bookingId)

	multitour, err := model.NewMultiTourBookingDbFromBooking(data.Booking)

	if err != nil {

		m.Context.Log.LogEvent(utils.EventTypeError,
			fmt.Sprintf("SendAgentMultiTourConfirmation Error %v", *data.Booking),
			fmt.Sprintf("%s", err),
		)

		return
	}

	data.MultiTour = multitour.Details

	data.DisplayGstMessage, data.GstMessage = m.GstAction.GenerateGstMessage(data.Booking.GstType, data.Booking.GstValue, data.Booking.ProfileId)

	fmt.Printf("email booking %v", data.Booking)

	data.DisplayPayment = true
	data.User = m.UserRepository.Get(data.Booking.UserId)
	data.Agency = m.AgencyRepository.Get(data.User.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.Provider = m.ProviderRepository.Get(data.Booking.ProviderId)
	data.ProviderInfo = m.GenerateBookingProviderInfo(data.Booking)
	data.Coupon = "yes"
	data.IsAu = true
	data.IsAuNonGst = !data.Provider.IsAuGst()

	data.BookingDate = ""
	//if data.Booking.PaidAt.Valid {
	data.BookingDate = utils.GetLocalCompanyTime(data.Booking.CreatedAt).Format(utils.LayoutDDMMYYYY)
	//  }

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

	couponAttachments := []*utils.EmailAttachment{}

	subject := fmt.Sprintf("Confirmation of held Tour booking #%d for %s", data.Booking.BookingId, data.Booking.CustomerName)
	m.EmailClient.SendEmailMulti(
		emailFrom,
		emailTos,
		&utils.EmailBody{
			Subject:  subject,
			HtmlBody: output,
			TextBody: subject,
		},
		couponAttachments,
	)
}
