package email

import (
	"fmt"
	"roomres/action/deferred"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendAgentAttractionBookingDeferConfirmation(bookingId int, requestedUserId int) {

	template := resource.CreateAgentEmailAttractionConfimationRequestTemplate()

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		Attraction       *model.AttractionDetails
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		Provider         *repository.Provider
		ProviderInfo     string
		Coupon           string
		IsAu             bool
		IsAuNonGst       bool
		BookingDate      string

		DisplayGstMessage bool
		GstMessage        string

		DeferredConfirmed bool
		DisplayPayment    bool
		DeferPaymentDate  string

		IsPayLater            bool
		IsRequestedPaymentCC  bool
		IsRequestedPaymentPOA bool
		PayByDate             string
	}

	data.ResourceHelper = resource.ResourceHelperGlobal

	data.Booking = m.BookingRepository.Get(bookingId)

	attraction, err := model.NewAttractionBookingDbFromBooking(data.Booking)

	if err != nil {

		m.Context.Log.LogEvent(utils.EventTypeError,
			fmt.Sprintf("SendAgentAttractionBookingDeferConfirmation Error %v", *data.Booking),
			fmt.Sprintf("%s", err),
		)

		return
	}

	data.Attraction = attraction.Details

	data.DisplayGstMessage, data.GstMessage = m.GstAction.GenerateGstMessage(data.Booking.GstType, data.Booking.GstValue, data.Booking.ProfileId)

	itinerary := m.BookingItineraryRepository.Get(data.Booking.ItineraryId)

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
	//	}
	data.DeferredConfirmed = false
	data.DisplayPayment = false
	data.DeferPaymentDate = deferred.DeferPaymentMessage(itinerary.CancellationDeadline, data.Agency.DeferDays)

	data.IsPayLater = deferred.IsPayLater(itinerary.RequestedPaymentMethod)
	data.IsRequestedPaymentCC = deferred.IsPaymentMethodCreditCard(itinerary.RequestedPaymentMethod)
	data.IsRequestedPaymentPOA = deferred.IsPaymentMethodPaymentOnAccount(itinerary.RequestedPaymentMethod)
	data.PayByDate = deferred.PayByDateToDisplay(itinerary.PayByDate)
	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)

	emailTos := []*utils.EmailAddress{
		&utils.EmailAddress{Email: data.User.Email},
	}

	couponAttachments := []*utils.EmailAttachment{}

	if data.Booking.Status == repository.BookingStatusDeferredConfirmed {
		var coupon = m.GenerateCustomerAttractionCoupon(bookingId)
		if coupon != nil {
			couponAttachments = append(couponAttachments,
				&utils.EmailAttachment{
					Type:      "application/pdf",
					Name:      fmt.Sprintf("Voucher%d.pdf", bookingId),
					ContentId: "Attraction Booking Voucher",
					Payload:   coupon.Body,
				},
			)
		}
	}

	subject := fmt.Sprintf("Attraction Booking Confirmation - Book Now Pay Later Booking #%d / %s for %s", data.Booking.BookingId, data.Booking.BookingGroupCode, data.Booking.CustomerName)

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

func (m *EmailAction) SendAgentAttractionBookingDeferConfirmation_old(bookingId int, requestedUserId int) {

	template := resource.CreateAgentEmailAttractionBookingHoldConfimationRequestTemplate()

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		Attraction       *model.AttractionDetails
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		Provider         *repository.Provider
		ProviderInfo     string
		Coupon           string
		IsAu             bool
		IsAuNonGst       bool
		BookingDate      string

		DisplayGstMessage bool
		GstMessage        string
	}

	data.ResourceHelper = resource.ResourceHelperGlobal

	data.Booking = m.BookingRepository.Get(bookingId)

	attraction, err := model.NewAttractionBookingDbFromBooking(data.Booking)

	if err != nil {

		m.Context.Log.LogEvent(utils.EventTypeError,
			fmt.Sprintf("SendAgentAttractionBookingDeferConfirmation Error %v", *data.Booking),
			fmt.Sprintf("%s", err),
		)

		return
	}

	data.Attraction = attraction.Details

	data.DisplayGstMessage, data.GstMessage = m.GstAction.GenerateGstMessage(data.Booking.GstType, data.Booking.GstValue, data.Booking.ProfileId)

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
	//	}

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)

	emailTos := []*utils.EmailAddress{
		&utils.EmailAddress{Email: data.User.Email},
	}

	couponAttachments := []*utils.EmailAttachment{}

	if data.Booking.Status == repository.BookingStatusDeferredConfirmed {

		var coupon = m.GenerateCustomerAttractionCoupon(bookingId)

		if coupon != nil {
			couponAttachments = append(couponAttachments,
				&utils.EmailAttachment{
					Type:      "application/pdf",
					Name:      fmt.Sprintf("Voucher%d.pdf", bookingId),
					ContentId: "Attraction Booking Voucher",
					Payload:   coupon.Body,
				},
			)
		}
	}

	subject := fmt.Sprintf("Attraction Booking Confirmation Deferred Payment #%d / %s for %s", data.Booking.BookingId, data.Booking.BookingGroupCode, data.Booking.CustomerName)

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
