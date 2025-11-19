package email

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) GenerateCustomerMultiTourCoupon(bookingId int) *model.Coupon {

	template := resource.CreateMultiTourCouponTemplate()

	var data struct {
		Agency           *repository.Agency
		User             *repository.User
		Booking          *repository.Booking
		MultiTour        *model.MultiTourDetails
		Profile          *repository.Profile
		AffiliateProfile *repository.AffiliateProfile
		ResourceHelper   *resource.ResourceHelper
		Provider         *repository.Provider
		AgencySetting    *repository.AgencySettings
		Photos           []string
		ProviderInfo     string
		Coupon           string
		NumberOfBooking  int
	}

	data.ResourceHelper = resource.ResourceHelperGlobal

	data.Booking = m.BookingRepository.Get(bookingId)

	multitour, err := model.NewMultiTourBookingDbFromBooking(data.Booking)

	if err != nil {

		m.Context.Log.LogEvent(utils.EventTypeError,
			fmt.Sprintf("GenerateCustomerMultiTourCoupon Error %v", *data.Booking),
			fmt.Sprintf("%s", err),
		)

		return nil
	}

	data.MultiTour = multitour.Details

	if multitour.Details.ActivityDetail != nil {
		if multitour.Details.ActivityDetail.Photos != nil {
			for _, photo := range multitour.Details.ActivityDetail.Photos {
				data.Photos = append(data.Photos, "https://imgcdn.bokun.tools"+photo.FileName)
			}
		}
	}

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
		fmt.Println(err)
	}

	couponPdf, _ := m.PdfClient.HtmlToPdf(&utils.PdfRequest{Html: output})

	return &model.Coupon{Body: couponPdf.Pdf}
}
