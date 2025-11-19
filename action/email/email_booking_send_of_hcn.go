package email

import (
	"fmt"
	// . "roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) SendEmailofHCN(bookingId int, requestedUserId int, hcn string) {

	template := resource.CreateBookingEmailOfHcnRequestTemplate()

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		Provider         *repository.Provider
		Hotel            *repository.Hotel
		Hcn              string
		ProviderInfo     string
		BookingDate      string

		DisplayGstMessage bool
		GstMessage        string
	}

	data.ResourceHelper = resource.ResourceHelperGlobal

	data.Booking = m.BookingRepository.Get(bookingId)

	data.DisplayGstMessage, data.GstMessage = m.GstAction.GenerateGstMessage(data.Booking.GstType, data.Booking.GstValue, data.Booking.ProfileId)

	fmt.Printf("email booking %v", data.Booking)

	data.User = m.UserRepository.Get(data.Booking.UserId)
	data.Agency = m.AgencyRepository.Get(data.User.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.Provider = m.ProviderRepository.Get(data.Booking.ProviderId)
	data.Hotel = m.HotelRepository.Get(data.Booking.HotelId)
	data.Hcn = hcn
	data.ProviderInfo = m.GenerateBookingProviderInfo(data.Booking)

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
	subject := fmt.Sprintf("Hotel Confirmation Number for Room-Res Booking #%d", data.Booking.BookingId)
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
