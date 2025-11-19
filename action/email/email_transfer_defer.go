package email

import (
	"encoding/json"
	"fmt"
	"os"
	"roomres/action/deferred"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendAgentTransferDeferConfirmation(bookingId int) {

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
	}

	details := &model.TransferDetails{}

	data.ResourceHelper = resource.ResourceHelperGlobal
	data.TransferBooking = m.TransferBookingRepository.Get(bookingId)
	data.Booking = m.BookingRepository.Get(bookingId)
	data.BookingCurrencySign = utils.GetCurrencySignFromCurrencyCode(repository.GetProfileCurrencyCode(data.TransferBooking.ProfileId))

	itinerary := m.BookingItineraryRepository.Get(data.TransferBooking.ItineraryId)

	data.DisplayGstMessage, data.GstMessage = m.GstAction.GenerateGstMessage(data.TransferBooking.GstType, data.TransferBooking.GstValue, data.TransferBooking.ProfileId)

	json.Unmarshal([]byte(data.TransferBooking.DetailsJson), &details)
	data.Transfers = details.BookingRequest.Request.Transfers
	fmt.Printf("email transfer confirmation booking %v", data.Transfers)
	for _, transfer := range data.Transfers {
		fmt.Printf("transfer >>> %v", transfer)
	}
	data.Email = data.TransferBooking.Email
	data.User = m.UserRepository.Get(data.TransferBooking.UserId)
	data.Agency = m.AgencyRepository.Get(data.TransferBooking.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.CancellationPolicy = m.TransferBookingRepository.GenerateCancellationPolicyText(data.TransferBooking.PickupOneway)
	data.Coupon = "yes"

	data.DisplayPayment = false
	data.DeferPaymentDate = deferred.DeferPaymentMessage(itinerary.CancellationDeadline, data.Agency.DeferDays)

	data.IsSecondPoaBnplLogic = repository.IsSecondPoaBnplLogic(data.Booking.ProfileId)

	data.BookingDate = ""

	//if data.Booking.PaidAt.Valid {
	data.BookingDate = utils.GetLocalCompanyTime(data.TransferBooking.CreatedAt).Format(utils.LayoutDDMMYYYY)
	//	}

	data.NumberOfPax = NumberOfPax(data.Transfers)
	data.NumberOfSuitcases = data.Transfers[0].Luggage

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
	/*------------ Local test for email  ---------------*/
	email_transfer_f, err := os.OpenFile(
		"../temp/email_transfer.html",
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
	/*--------------------------------------------------*/
	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)

	emailTos := []*utils.EmailAddress{
		&utils.EmailAddress{Email: data.User.Email},
	}

	couponAttachments := []*utils.EmailAttachment{}
	fmt.Println("toemail : ", data.User.Email)
	if data.TransferBooking.Status == repository.BookingStatusItineraryDeferred {

		transfer_coupon := m.GenerateCustomerTransferCoupon(bookingId)

		if transfer_coupon != nil {
			couponAttachments = append(couponAttachments,
				&utils.EmailAttachment{
					Type:      "application/pdf",
					Name:      fmt.Sprintf("Voucher%d.pdf", bookingId),
					ContentId: "Booking Voucher",
					Payload:   transfer_coupon.Body,
				},
			)
		}
	}

	subject := fmt.Sprintf("Transfer Booking Confirmation - Book Now Pay Later Booking #%d / %s for %s %s", data.TransferBooking.Id, data.Booking.BookingGroupCode, data.TransferBooking.Firstname, data.TransferBooking.Lastname)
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
