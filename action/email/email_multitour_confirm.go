package email

import (
	"fmt"
	"roomres/model"

	// . "roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"

	. "github.com/ahmetb/go-linq"
)

func (m *EmailAction) SendAgentMultiTourConfirmation(bookingId int, requestedUserId int, bookingStatusBeforeConfirmation int) {

	template := resource.CreateAgentEmailMultiTourConfimationRequestTemplate()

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

		IsPayLater            bool
		IsRequestedPaymentCC  bool
		IsRequestedPaymentPOA bool
		PayByDate             string
		BookingFeeInfoText    string
		BookingFeeText        string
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
	if data.Profile.CurrencyCode == "INR" {
		data.BookingFeeInfoText = BookingFeeInfoTextINR
	} else {
		data.BookingFeeInfoText = BookingFeeInfoTextUSD
	}
	data.BookingFeeText = BookingFeeText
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

	data.DeferredConfirmed = bookingStatusBeforeConfirmation == repository.BookingStatusDeferredConfirmed ||
		data.Booking.Status == repository.BookingStatusConfirmed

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

	if data.Booking.Status == repository.BookingStatusConfirmed {

		var coupon = m.GenerateCustomerMultiTourCoupon(bookingId)

		if coupon != nil {
			couponAttachments = append(couponAttachments,
				&utils.EmailAttachment{
					Type:      "application/pdf",
					Name:      fmt.Sprintf("Voucher%d.pdf", bookingId),
					ContentId: "MultiTour Booking Voucher",
					Payload:   coupon.Body,
				},
			)
		}
	}

	var postFix = ""

	if bookingStatusBeforeConfirmation == repository.BookingStatusDeferredConfirmed && data.Booking.Status == repository.BookingStatusConfirmed {
		postFix = " : Payment Completed"
	}

	subject := fmt.Sprintf("MultiTour Booking Confirmation #%d for %s%s", data.Booking.BookingId, data.Booking.CustomerName, postFix)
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
	/*------------ Local test for email  ---------------*/

	// email_transfer_f, err := os.OpenFile(
	// 	"../../temp/email_confirm_"+fmt.Sprintf("%d_", data.Booking.ProviderId)+time.Now().Format("1504")+".html",
	// 	os.O_WRONLY|os.O_TRUNC|os.O_CREATE,
	// 	0666,
	// )

	// if err != nil {
	// 	// print it out
	// 	fmt.Println("File open fail!")
	// }
	// defer email_transfer_f.Close()

	// byteSlice := []byte(output)
	// _, err = email_transfer_f.Write(byteSlice)
	// if err != nil {
	// 	fmt.Println("File writing fail!")
	// }

	/*--------------------------------------------------*/
}

func (m *EmailAction) SendAdminMultiTourConfirmation(bookingId int, requestedUserId int, message string) {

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
