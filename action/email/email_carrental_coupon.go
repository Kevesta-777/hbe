package email

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) GenerateCustomerCarRentalCoupon(bookingId int) *model.Coupon {

	template := resource.CreateCarRentalCouponTemplate()

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		CarRental        *model.CarRentalDetails
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		Provider         *repository.Provider
		AgencySetting    *repository.AgencySettings
		ProviderInfo     string
		Coupon           string
		NumberOfBooking  int
	}

	data.ResourceHelper = resource.ResourceHelperGlobal

	data.Booking = m.BookingRepository.Get(bookingId)

	carrental, err := model.NewCarRentalBookingDbFromBooking(data.Booking)

	if err != nil {

		m.Context.Log.LogEvent(utils.EventTypeError,
			fmt.Sprintf("GenerateCustomerCarRentalCoupon Error %v", *data.Booking),
			fmt.Sprintf("%s", err),
		)

		return nil
	}

	data.CarRental = carrental.Details

	data.User = m.UserRepository.Get(data.Booking.UserId)
	data.Agency = m.AgencyRepository.Get(data.Booking.AgencyId)
	data.AgencySetting = m.AgencyRepository.GetSettings(data.Booking.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.Provider = m.ProviderRepository.Get(data.Booking.ProviderId)
	data.ProviderInfo = m.GenerateBookingProviderInfo(data.Booking)
	data.Coupon = ""
	data.NumberOfBooking = 0
	output, err := ExecuteTemplate(template, &data)
	if err != nil {
		//log.Fatal(err)
		fmt.Println("Error on GenerateCustomerCarRentalCoupon", err)
	}
	// fmt.Println("output", output)
	couponPdf, _ := m.PdfClient.HtmlToPdf(&utils.PdfRequest{Html: output})

	return &model.Coupon{Body: couponPdf.Pdf}
}
