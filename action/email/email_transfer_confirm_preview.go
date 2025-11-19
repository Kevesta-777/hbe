package email

import (
	"encoding/json"
	"fmt"
	"roomres/action/deferred"

	//"os"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) PreviewTransferConfirmationEmail(bookingId int, bookingStatusBeforeConfirmation int) string {

	template := resource.CreateTransferEmailConfimationRequestTemplate()

	var data struct {
		Agency             *repository.Agency
		User               *repository.User
		TransferBooking    *repository.TransferBooking
		Booking            *repository.Booking
		Profile            *repository.Profile
		ResourceHelper     *resource.ResourceHelper
		AffiliateProfile   *repository.AffiliateProfile
		Coupon             string
		Email              string
		From               string
		DepartureDateTime  string
		To                 string
		ArrivalDateTime    string
		BookingDate        string
		NumberOfPax        int
		NumberOfSuitcases  int
		Transfers          []*model.Transfer
		CancellationPolicy string

		DisplayPayment   bool
		DeferPaymentDate string

		DisplayGstMessage bool
		GstMessage        string

		DeferredConfirmed bool

		IsPayLater            bool
		IsRequestedPaymentCC  bool
		IsRequestedPaymentPOA bool
		PayByDate             string
		BookingCurrencySign   string
		IsSecondPoaBnplLogic  bool
		BookingFeeInfoText    string
		BookingFeeText        string
	}

	details := &model.TransferDetails{}

	data.ResourceHelper = resource.ResourceHelperGlobal
	data.TransferBooking = m.TransferBookingRepository.Get(bookingId)
	data.Booking = m.BookingRepository.Get(bookingId)
	data.BookingCurrencySign = utils.GetCurrencySignFromCurrencyCode(repository.GetProfileCurrencyCode(data.TransferBooking.ProfileId))

	itinerary := m.BookingItineraryRepository.Get(data.Booking.ItineraryId)

	data.DisplayGstMessage, data.GstMessage = m.GstAction.GenerateGstMessage(data.TransferBooking.GstType, data.TransferBooking.GstValue, data.Booking.ProfileId)

	json.Unmarshal([]byte(data.TransferBooking.DetailsJson), &details)
	if details.BookingRequest.Response == nil {
		data.Transfers = details.BookingRequest.Request.Transfers
	} else {
		data.Transfers = details.BookingRequest.Response.Transfers
	}

	fmt.Printf("email transfer confirmation booking %v", data.Transfers)
	for _, transfer := range data.Transfers {
		fmt.Printf("transfer >>> %v", transfer)
	}
	data.Email = data.TransferBooking.Email
	data.User = m.UserRepository.Get(data.TransferBooking.UserId)
	data.Agency = m.AgencyRepository.Get(data.TransferBooking.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	if data.Profile.CurrencyCode == "INR" {
		data.BookingFeeInfoText = BookingFeeInfoTextINR
	} else {
		data.BookingFeeInfoText = BookingFeeInfoTextUSD
	}
	data.BookingFeeText = BookingFeeText
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.CancellationPolicy = m.TransferBookingRepository.GenerateCancellationPolicyText(data.TransferBooking.PickupOneway)
	data.Coupon = "yes"

	data.DisplayPayment = true

	data.IsSecondPoaBnplLogic = repository.IsSecondPoaBnplLogic(data.Booking.ProfileId)

	data.BookingDate = ""

	//if data.Booking.PaidAt.Valid {
	data.BookingDate = utils.GetLocalCompanyTime(data.TransferBooking.CreatedAt).Format(utils.LayoutDDMMYYYY)
	//	}

	data.NumberOfPax = NumberOfPax(data.Transfers)
	data.NumberOfSuitcases = data.Transfers[0].Luggage

	data.DeferredConfirmed = bookingStatusBeforeConfirmation == repository.BookingStatusDeferredConfirmed ||
		data.Booking.Status == repository.BookingStatusConfirmed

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

func (m *EmailAction) SavePdfTransferConfirmationEmail(bookingId int, requestedUserId int) *model.Coupon {

	output := m.PreviewTransferConfirmationEmail(bookingId, requestedUserId)

	couponPdf, _ := m.PdfClient.HtmlToPdf(&utils.PdfRequest{Html: output})

	if couponPdf != nil {
		return &model.Coupon{Body: couponPdf.Pdf}
	} else {
		return &model.Coupon{}
	}

}
