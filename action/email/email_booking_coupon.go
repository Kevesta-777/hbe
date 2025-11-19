package email

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
)

func (m *EmailAction) GenerateCustomerCoupon(bookingId int) *model.Coupon {

	template := resource.CreateCouponTemplate()

	var data struct {
		Agency                *repository.Agency
		User                  *repository.User
		Booking               *repository.Booking
		Profile               *repository.Profile
		AffiliateProfile      *repository.AffiliateProfile
		ResourceHelper        *resource.ResourceHelper
		Provider              *repository.Provider
		Hotel                 *repository.Hotel
		HotelAddress          string
		AgencySetting         *repository.AgencySettings
		ProviderInfo          string
		Coupon                string
		NumberOfBooking       int
		DisplayPayment        bool
		BillableCurrency      string
		BillablePayNow        float32
		BillablePayAtProperty float32
	}

	data.ResourceHelper = resource.ResourceHelperGlobal

	data.Booking = m.BookingRepository.Get(bookingId)
	data.User = m.UserRepository.Get(data.Booking.UserId)
	data.Agency = m.AgencyRepository.Get(data.Booking.AgencyId)
	data.AgencySetting = m.AgencyRepository.GetSettings(data.Booking.AgencyId)
	data.Profile = m.ProfileRepository.Get(data.Agency.ProfileId, false)
	data.AffiliateProfile = m.AffiliateProfileRepository.Get(data.Agency.AffiliateProfileId)
	data.Provider = m.ProviderRepository.Get(data.Booking.ProviderId)
	data.Hotel = m.HotelRepository.Get(data.Booking.HotelId)
	data.HotelAddress = data.Booking.BookingDetails.HotelAddress
	data.ProviderInfo = m.GenerateBookingProviderInfo(data.Booking)
	data.Coupon = ""
	data.NumberOfBooking = 0

	if data.Booking.HotelPhoneNumber == "" {

		var websiteHotelContent = m.HotelProviderContentAction.GetWebsiteContentByHotelId(data.Booking.HotelId)

		if websiteHotelContent != nil {
			
			data.Booking.HotelPhoneNumber = websiteHotelContent.Phone
		}
	}

	if data.Booking.ProviderId == repository.HotelCollectProviderId {
		data.DisplayPayment = true
		data.BillableCurrency = data.Booking.BookingDetails.BillableCurrency

		if len(data.Booking.BookingDetails.DepositPolicies) > 0 {
			data.BillablePayNow = data.Booking.BookingDetails.DepositPolicies[0].Amount
			data.BillablePayAtProperty = data.Booking.BookingDetails.BillableTotal - data.Booking.BookingDetails.DepositPolicies[0].Amount
		} else {
			data.BillablePayAtProperty = data.Booking.BookingDetails.BillableTotal
		}
	}

	output, err := ExecuteTemplate(template, &data)

	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	couponPdf, _ := m.PdfClient.HtmlToPdf(&utils.PdfRequest{Html: output})

	if couponPdf != nil {
		return &model.Coupon{Body: couponPdf.Pdf}
	} else {
		return &model.Coupon{}
	}
}
