package email

import (
	"fmt"
	"roomres/action/deferred"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendAgentDeferConfirmation(bookingId int, requestedUserId int) {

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
	}

	data.ResourceHelper = resource.ResourceHelperGlobal

	data.Booking = m.BookingRepository.Get(bookingId)

	data.DisplayGstMessage, data.GstMessage = m.GstAction.GenerateGstMessage(data.Booking.GstType, data.Booking.GstValue, data.Booking.ProfileId)

	fmt.Printf("email booking %v", data.Booking)

	itinerary := m.BookingItineraryRepository.Get(data.Booking.ItineraryId)

	data.User = m.UserRepository.Get(data.Booking.UserId)
	data.Agency = m.AgencyRepository.Get(data.User.AgencyId)

	data.DisplayPayment = false
	data.DeferPaymentDate = deferred.DeferPaymentMessage(itinerary.CancellationDeadline, data.Agency.DeferDays)

	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)

	bookingCurrencyCode := repository.GetProfileCurrencyCode(data.Booking.ProfileId)
	data.BookingCurrencySign = utils.GetCurrencySignFromCurrencyCode(bookingCurrencyCode)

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

	data.DeferredConfirmed = false

	data.IsPayLater = deferred.IsPayLater(itinerary.RequestedPaymentMethod)
	data.IsRequestedPaymentCC = deferred.IsPaymentMethodCreditCard(itinerary.RequestedPaymentMethod)
	data.IsRequestedPaymentPOA = deferred.IsPaymentMethodPaymentOnAccount(itinerary.RequestedPaymentMethod)
	data.PayByDate = deferred.PayByDateToDisplay(itinerary.PayByDate)

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	//fmt.Println(">>>>>>", data.Profile, data.AffiliateProfile, data.AffiliateProfile.AffiliateProfileDetails)
	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)
	//fmt.Println(">>>>>>", emailFrom)

	emailTos := []*utils.EmailAddress{
		&utils.EmailAddress{Email: data.User.Email},
	}

	couponAttachments := []*utils.EmailAttachment{}

	if data.Booking.Status == repository.BookingStatusItineraryDeferred {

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

	subject := fmt.Sprintf("Booking Confirmation - Book Now Pay Later Booking #%d / %s for %s", data.Booking.BookingId, data.Booking.BookingGroupCode, data.Booking.CustomerName)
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
