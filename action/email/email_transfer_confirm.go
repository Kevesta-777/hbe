package email

import (
	"encoding/json"
	"fmt"

	//"os"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"

	. "github.com/ahmetb/go-linq"
)

func (m *EmailAction) SendTransferConfirmation(bookingId int, bookingStatusBeforeConfirmation int) {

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

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}
	/*------------ Local test for email  ---------------*/
	/*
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
	*/
	/*--------------------------------------------------*/
	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)

	emailTos := []*utils.EmailAddress{
		&utils.EmailAddress{Email: data.User.Email},
	}

	couponAttachments := []*utils.EmailAttachment{}
	fmt.Println("toemail : ", data.User.Email)
	if data.TransferBooking.Status == repository.TransferBookingStatusConfirmed {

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

	var postFix = ""

	if data.DeferredConfirmed {
		postFix = " : Payment Completed"
	}

	subject := fmt.Sprintf("Transfer Booking Confirmation #%d / %s for %s %s%s", data.TransferBooking.Id, data.Booking.BookingGroupCode, data.TransferBooking.Firstname, data.TransferBooking.Lastname, postFix)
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

func (m *EmailAction) SendAdminTransferConfirmation(bookingId int, requestedUserId int, message string) {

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

	subject := fmt.Sprintf("Transfer Confirmation #%d for %s", data.Booking.BookingId, data.Booking.CustomerName)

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
