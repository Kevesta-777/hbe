package email

import (
	"fmt"
	"roomres/action/deferred"

	// . "roomres/model"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) PreviewAgentConfirmationEmail(bookingId int, requestedUserId int, bookingStatusBeforeConfirmation int) string {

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

	data.DisplayGstMessage, data.GstMessage = m.GstAction.GenerateGstMessage(data.Booking.GstType, data.Booking.GstValue, data.Booking.ProfileId)

	fmt.Printf("email booking %v", data.Booking)

	itinerary := m.BookingItineraryRepository.Get(data.Booking.ItineraryId)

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

	data.IsPayLater = deferred.IsPayLater(itinerary.RequestedPaymentMethod) && data.Booking.Status != repository.BookingStatusConfirmed
	data.IsRequestedPaymentCC = deferred.IsPaymentMethodCreditCard(itinerary.RequestedPaymentMethod)
	data.IsRequestedPaymentPOA = deferred.IsPaymentMethodPaymentOnAccount(itinerary.RequestedPaymentMethod)
	data.PayByDate = deferred.PayByDateToDisplay(itinerary.PayByDate)

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	return output

}

func (m *EmailAction) SavePdfAgentConfirmationEmail(bookingId int, requestedUserId int, bookingStatusBeforeConfirmation int) *model.Coupon {

	output := m.PreviewAgentConfirmationEmail(bookingId, requestedUserId, bookingStatusBeforeConfirmation)

	couponPdf, _ := m.PdfClient.HtmlToPdf(&utils.PdfRequest{Html: output})

	if couponPdf != nil {
		return &model.Coupon{Body: couponPdf.Pdf}
	} else {
		return &model.Coupon{}
	}
}
