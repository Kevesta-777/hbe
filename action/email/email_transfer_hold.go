package email

import (
	"encoding/json"
	"fmt"
	"os"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendTransferBookingHoldConfirmation(bookingId int) {

	template := resource.CreateTransferEmailHoldRequestTemplate()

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
		Transfers          []*model.Transfer
		CancellationPolicy string

		NumberOfPax int

		DisplayGstMessage bool
		GstMessage        string
	}

	details := &model.TransferDetails{}

	data.ResourceHelper = resource.ResourceHelperGlobal
	data.TransferBooking = m.TransferBookingRepository.Get(bookingId)
	data.Booking = m.BookingRepository.Get(bookingId)

	data.DisplayGstMessage, data.GstMessage = m.GstAction.GenerateGstMessage(data.TransferBooking.GstType, data.TransferBooking.GstValue, data.TransferBooking.ProfileId)

	json.Unmarshal([]byte(data.TransferBooking.DetailsJson), &details)
	data.Transfers = details.BookingRequest.Request.Transfers
	fmt.Printf("email transfer booking %v", data.TransferBooking)
	for _, transfer := range data.Transfers {
		fmt.Printf("transfer >>> %v", transfer)
	}
	data.Email = data.TransferBooking.Email
	data.User = m.UserRepository.Get(data.TransferBooking.UserId)
	data.Agency = m.AgencyRepository.Get(data.TransferBooking.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.Coupon = "yes"

	data.BookingDate = ""

	data.NumberOfPax = NumberOfPax(data.Transfers)

	//if data.Booking.PaidAt.Valid {
	data.BookingDate = utils.GetLocalCompanyTime(data.TransferBooking.CreatedAt).Format(utils.LayoutDDMMYYYY)
	//	}
	data.CancellationPolicy = m.TransferBookingRepository.GenerateCancellationPolicyText(data.TransferBooking.PickupOneway)

	data.NumberOfPax = NumberOfPax(data.Transfers)
	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	/*------------ Local test for email  ---------------*/
	email_transfer_f, err := os.OpenFile(
		"../temp/email_transfer_hold.html",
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

	subject := fmt.Sprintf("Confirmation of held transfer #%d / %s for %s %s", data.TransferBooking.Id, data.Booking.BookingGroupCode, data.TransferBooking.Firstname, data.TransferBooking.Lastname)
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
