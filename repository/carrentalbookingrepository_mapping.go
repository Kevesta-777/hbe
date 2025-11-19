package repository

import (
	"fmt"
)

func MapCarRentalBookingToBooking(carrentalBooking *CarRentalBooking, booking *Booking) *Booking {

	if booking == nil {

		booking = &Booking{}
	}

	booking.BookingId = carrentalBooking.Id
	booking.OriginalBookingId = carrentalBooking.OriginalBookingId
	booking.AgencyId = carrentalBooking.AgencyId
	booking.UserId = carrentalBooking.UserId
	booking.ProfileId = carrentalBooking.ProfileId
	booking.AffiliateProfileId = carrentalBooking.AffiliateProfileId
	booking.ItineraryId = carrentalBooking.ItineraryId

	//booking.HotelExternalCode
	booking.Status = carrentalBooking.Status

	booking.Email = "" //agent email
	booking.CustomerName = fmt.Sprintf("%s %s", carrentalBooking.Firstname, carrentalBooking.Lastname)

	booking.ProviderId = 20

	booking.BookingGroupCode = carrentalBooking.ItineraryCode
	booking.ProviderBookingRef = carrentalBooking.BookingReference
	booking.RoomType = "carrental"

	booking.CheckIn = carrentalBooking.From
	booking.CheckOut = carrentalBooking.To

	booking.Details = "{}"

	booking.Total = carrentalBooking.TotalPrice
	booking.ProviderTotal = carrentalBooking.ProviderTotal
	booking.GuestTotalPrice = carrentalBooking.TotalPrice
	booking.Commission = 0
	booking.CommissionPayout = carrentalBooking.CommissionPayout
	booking.CommissionRr = carrentalBooking.CommissionCompany

	booking.PaymentRef = carrentalBooking.PaymentRef
	booking.PaidAt = carrentalBooking.PaidAt

	booking.PaymentType = carrentalBooking.PaymentTypeBooking
	booking.CcProvider = carrentalBooking.CcProvider
	booking.PaidByPoints = carrentalBooking.PaidByPoints

	return booking
}

func MapBookingToCarRentalBooking(booking *Booking, carrentalBooking *CarRentalBooking) *CarRentalBooking {

	carrentalBooking.TotalPrice = booking.Total

	carrentalBooking.ProviderTotal = booking.ProviderTotal
	carrentalBooking.CommissionPayout = booking.CommissionPayout
	carrentalBooking.CommissionCompany = booking.CommissionRr

	carrentalBooking.PaymentRef = booking.PaymentRef
	carrentalBooking.PaidAt = booking.PaidAt

	carrentalBooking.PaymentTypeBooking = booking.PaymentType
	carrentalBooking.CcProvider = booking.CcProvider
	carrentalBooking.PaidByPoints = booking.PaidByPoints

	carrentalBooking.GstType = booking.GstType
	carrentalBooking.GstValue = booking.GstValue

	carrentalBooking.OriginalBookingId = booking.OriginalBookingId

	return carrentalBooking
}
