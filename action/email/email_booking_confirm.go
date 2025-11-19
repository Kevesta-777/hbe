package email

import (
	"fmt"
	// . "roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"

	. "github.com/ahmetb/go-linq"
)

const BookingFeeInfoTextUSD string = `
	    *) The processing fee charged is 4%   of the booking fee or $5, whichever is greater.<br />
        The 4% is only applied to the booking fee. If no booking fee is added then no processing fee is charged.<br />
        The booking fee, minus the processing charge, is added to the agent commission for the booking and will be paid with the commission at the normal time commission is paid in the month after travel.<br />
        If the booking is cancelled and refunded, the booking fee is also refunded. The processing fee is also refunded.<br />
        If multiple bookings are in an itinerary, the booking fee is divided up between the bookings in the itinerary in proportion to the value of each booking.<br />
        If just one booking in an itinerary of multiple bookings is cancelled and refunded, then the booking fee apportioned to that booking will also be refunded.
`
const BookingFeeInfoTextINR string = `
	    *) The processing fee charged is 4%   of the booking fee or ₹5, whichever is greater.<br />
        The 4% is only applied to the booking fee. If no booking fee is added then no processing fee is charged.<br />
        The booking fee, minus the processing charge, is added to the agent commission for the booking and will be paid with the commission at the normal time commission is paid in the month after travel.<br />
        If the booking is cancelled and refunded, the booking fee is also refunded. The processing fee is also refunded.<br />
        If multiple bookings are in an itinerary, the booking fee is divided up between the bookings in the itinerary in proportion to the value of each booking.<br />
        If just one booking in an itinerary of multiple bookings is cancelled and refunded, then the booking fee apportioned to that booking will also be refunded.
`
const BookingFeeText string = `
	    This booking fee will be added to the amount charged to the card used to pay for the booking. Please note, Room-Res charge a processing fee for this element of the payment. See below for details
`

func (m *EmailAction) SendAgentConfirmation(bookingId int, requestedUserId int, bookingStatusBeforeConfirmation int) {

	template := resource.CreateAgentEmailConfimationRequestTemplate()

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		Provider         *repository.Provider
		Hotel            *repository.Hotel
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

		PayAtHotel            bool
		BillableCurrency      string
		BillablePayNow        float32
		BillablePayAtProperty float32
		BillablePriceMessage  string

		IsPayLater            bool
		IsRequestedPaymentCC  bool
		IsRequestedPaymentPOA bool
		PayByDate             string
		BookingCurrencySign   string
		IsSecondPoaBnplLogic  bool
		BookingFeeInfoText    string
		BookingFeeText        string
	}

	data.ResourceHelper = resource.ResourceHelperGlobal

	data.Booking = m.BookingRepository.Get(bookingId)

	fmt.Printf("email booking %v", data.Booking)

	data.DisplayPayment = true
	data.User = m.UserRepository.Get(data.Booking.UserId)
	data.Agency = m.AgencyRepository.Get(data.User.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)

	bookingCurrencyCode := repository.GetProfileCurrencyCode(data.Booking.ProfileId)
	if bookingCurrencyCode == "INR" {
		data.BookingFeeInfoText = BookingFeeInfoTextINR
	} else {
		data.BookingFeeInfoText = BookingFeeInfoTextUSD
	}

	data.BookingCurrencySign = utils.GetCurrencySignFromCurrencyCode(bookingCurrencyCode)
	data.Booking.DisplayGstMessage, data.Booking.GstMessage = m.GstAction.GenerateGstMessage(data.Booking.GstType, data.Booking.GstValue, data.Booking.ProfileId)
	data.BookingFeeText = BookingFeeText
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.Provider = m.ProviderRepository.Get(data.Booking.ProviderId)
	data.Hotel = m.HotelRepository.Get(data.Booking.HotelId)
	data.ProviderInfo = m.GenerateBookingProviderInfo(data.Booking)
	data.Coupon = "yes"
	data.IsAu = repository.IsAu(data.Provider, data.Hotel)
	data.IsAuNonGst = !data.Provider.IsAuGst()

	data.IsSecondPoaBnplLogic = repository.IsSecondPoaBnplLogic(data.Booking.ProfileId)

	data.BookingDate = ""
	//if data.Booking.PaidAt.Valid {
	data.BookingDate = utils.GetLocalCompanyTime(data.Booking.CreatedAt).Format(utils.LayoutDDMMYYYY)
	//	}

	data.DeferredConfirmed = bookingStatusBeforeConfirmation == repository.BookingStatusDeferredConfirmed ||
		data.Booking.Status == repository.BookingStatusConfirmed

	if data.Booking.ProviderId == 23 {

		data.PayAtHotel = true
		data.BillableCurrency = data.Booking.BookingDetails.BillableCurrency
		data.BillablePriceMessage = utils.BillablePriceMessage(
			repository.GetProfileCurrencyCode(data.Booking.ProfileId), data.Booking.BookingDetails.BillableCurrency)

		if len(data.Booking.BookingDetails.DepositPolicies) > 0 {
			data.BillablePayNow = data.Booking.BookingDetails.DepositPolicies[0].Amount
			data.BillablePayAtProperty = data.Booking.BookingDetails.BillableTotal - data.Booking.BookingDetails.DepositPolicies[0].Amount
		} else {
			data.BillablePayAtProperty = data.Booking.BookingDetails.BillableTotal
		}
	}

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)

	emailTos := []*utils.EmailAddress{
		// &utils.EmailAddress{Email: "polarislee1984@gmail.com"},
		&utils.EmailAddress{Email: data.User.Email},
	}

	couponAttachments := []*utils.EmailAttachment{}

	if data.Booking.Status == repository.BookingStatusConfirmed {

		coupon := m.GenerateCustomerCoupon(bookingId)

		if coupon != nil {
			couponAttachments = append(couponAttachments,
				&utils.EmailAttachment{
					Type:      "application/pdf",
					Name:      fmt.Sprintf("Voucher%d.pdf", bookingId),
					ContentId: "Booking Voucher",
					Payload:   coupon.Body,
				},
			)
		}
	}

	var postFix = ""

	if bookingStatusBeforeConfirmation == repository.BookingStatusDeferredConfirmed && data.Booking.Status == repository.BookingStatusConfirmed {
		postFix = " : Payment Completed"
	}

	subject := fmt.Sprintf("Booking Confirmation #%d / %s for %s%s", data.Booking.BookingId, data.Booking.BookingGroupCode, data.Booking.CustomerName, postFix)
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
	/*
		email_transfer_f, err := os.OpenFile(
			"../temp/email_confirm_"+fmt.Sprintf("%d_", data.Booking.ProviderId)+time.Now().Format("1504")+".html",
			os.O_WRONLY|os.O_TRUNC|os.O_CREATE,
			0666,
		)

		if err != nil {
			// print it out
			fmt.Println("File open fail!")
		}
		defer email_transfer_f.Close()

		byteSlice := []byte(output)
		_, err = email_transfer_f.Write(byteSlice)
		if err != nil {
			fmt.Println("File writing fail!")
		}
	*/
	/*--------------------------------------------------*/
}

func (m *EmailAction) SendAdminConfirmation(bookingId int, requestedUserId int, message string, subjectTemplate string) {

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
		Hotel            *repository.Hotel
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
	data.Hotel = m.HotelRepository.Get(data.Booking.HotelId)
	data.ProviderInfo = m.GenerateBookingProviderInfo(data.Booking)
	data.Coupon = "yes"
	data.IsAu = repository.IsAu(data.Provider, data.Hotel)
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

	subject := fmt.Sprintf("%sBooking Confirmation #%d for %s", subjectTemplate, data.Booking.BookingId, data.Booking.CustomerName)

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
