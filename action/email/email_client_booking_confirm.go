package email

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendAttractionConfirmationEmailToClient(bookingId int) {

	template := resource.CreateClientBookingConfirmationTemplate()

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
		DisplayPayment   bool

		DeferPaymentDate string

		DisplayGstMessage bool
		GstMessage        string

		DeferredConfirmed bool

		CancellationPolicyText string
	}

	data.ResourceHelper = resource.ResourceHelperGlobal

	data.Booking = m.BookingRepository.Get(bookingId)

	attraction, err := model.NewAttractionBookingDbFromBooking(data.Booking)

	if err != nil {

		m.Context.Log.LogEvent(utils.EventTypeError,
			fmt.Sprintf("SendAttractionConfirmationEmailToClient Error %v", *data.Booking),
			fmt.Sprintf("%s", err),
		)

		return
	}

	data.Attraction = attraction.Details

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
	//	}

	data.DeferredConfirmed = false

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	emailFrom := m.GenerateEmailFrom(data.Profile, data.AffiliateProfile)
	emailTos := []*utils.EmailAddress{}
	emailTos = append(emailTos, &utils.EmailAddress{
		Email: attraction.Details.BookingRequest.Email,
	})

	couponAttachments := []*utils.EmailAttachment{}

	if data.Booking.Status == repository.BookingStatusConfirmed {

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

	var postFix = ""

	if data.DeferredConfirmed {
		postFix = " : Payment Completed"
	}

	subject := fmt.Sprintf("Attraction Booking Confirmation #%d / %s for %s%s", data.Booking.BookingId, data.Booking.BookingGroupCode, data.Booking.CustomerName, postFix)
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
