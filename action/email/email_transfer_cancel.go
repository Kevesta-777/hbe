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

func (m *EmailAction) SendTransCancelationRequest(bookingId int) {

	template := resource.CreateTransferEmailCancelationRequestTemplate()

	var data struct {
		Agency            *repository.Agency
		User              *repository.User
		TransferBooking   *repository.TransferBooking
		Profile           *repository.Profile
		ResourceHelper    *resource.ResourceHelper
		AffiliateProfile  *repository.AffiliateProfile
		Coupon            string
		Email             string
		From              string
		DepartureDateTime string
		To                string
		ArrivalDateTime   string
		BookingDate       string
		NumberOfPax       int
		Transfers         []*model.Transfer
	}

	details := &model.TransferDetails{}

	data.ResourceHelper = resource.ResourceHelperGlobal
	data.TransferBooking = m.TransferBookingRepository.Get(bookingId)
	json.Unmarshal([]byte(data.TransferBooking.DetailsJson), &details)
	data.Transfers = details.BookingRequest.Request.Transfers
	fmt.Printf("email transfer cancelation booking %v", data.Transfers)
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

	//if data.Booking.PaidAt.Valid {
	data.BookingDate = utils.GetLocalCompanyTime(data.TransferBooking.CreatedAt).Format(utils.LayoutDDMMYYYY)
	//	}

	data.NumberOfPax = NumberOfPax(data.Transfers)

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	/*------------ Local test for email  ---------------*/
	email_transfer_f, err := os.OpenFile(
		"../temp/email_transfer_cancel.html",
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

	subject := fmt.Sprintf("Transfer Booking Confirmation #%d for %s %s", data.TransferBooking.Id, data.TransferBooking.Firstname, data.TransferBooking.Lastname)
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
