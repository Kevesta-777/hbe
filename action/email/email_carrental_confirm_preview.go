package email

import (
	"fmt"
	"roomres/action/deferred"
	"roomres/model"

	// . "roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) PreviewAgentCarRentalConfirmation(bookingId int, requestedUserId int, bookingStatusBeforeConfirmation int) string {

	template := resource.CreateAgentEmailCarRentalConfimationRequestTemplate()

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		CarRental        *model.CarRentalDetails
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

	itinerary := m.BookingItineraryRepository.Get(data.Booking.ItineraryId)

	carrental, err := model.NewCarRentalBookingDbFromBooking(data.Booking)

	if err != nil {

		m.Context.Log.LogEvent(utils.EventTypeError,
			fmt.Sprintf("SendAgentCarRentalConfirmation Error %v", *data.Booking),
			fmt.Sprintf("%s", err),
		)
	}

	data.CarRental = carrental.Details

	data.DisplayGstMessage, data.GstMessage = m.GstAction.GenerateGstMessage(data.Booking.GstType, data.Booking.GstValue, data.Booking.ProfileId)

	//fmt.Printf("email booking %v", data.Booking)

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
	//	}

	data.DeferredConfirmed = bookingStatusBeforeConfirmation == repository.BookingStatusDeferredConfirmed ||
		data.Booking.Status == repository.BookingStatusConfirmed

	data.IsPayLater = deferred.IsPayLater(itinerary.RequestedPaymentMethod) && data.Booking.Status != repository.BookingStatusConfirmed
	data.IsRequestedPaymentCC = deferred.IsPaymentMethodCreditCard(itinerary.RequestedPaymentMethod)
	data.IsRequestedPaymentPOA = deferred.IsPaymentMethodPaymentOnAccount(itinerary.RequestedPaymentMethod)
	data.PayByDate = deferred.PayByDateToDisplay(itinerary.PayByDate)

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println("Error in ExecuteTemplate", err, output)
	}

	return output
}

func (m *EmailAction) SavePdfAgentCarRentalConfirmation(bookingId int, requestedUserId int, bookingStatusBeforeConfirmation int) *model.Coupon {

	output := m.PreviewAgentCarRentalConfirmation(bookingId, requestedUserId, bookingStatusBeforeConfirmation)

	couponPdf, _ := m.PdfClient.HtmlToPdf(&utils.PdfRequest{Html: output})

	if couponPdf != nil {
		return &model.Coupon{Body: couponPdf.Pdf}
	} else {
		return &model.Coupon{}
	}
}
