package repository

import (
	"fmt"
)

func MapAttractionBookingToBooking(attractionBooking *AttractionBooking, booking *Booking) *Booking {

	if booking == nil {

		booking = &Booking{}
	}

	booking.BookingId = attractionBooking.Id
	booking.OriginalBookingId = attractionBooking.OriginalBookingId
	booking.AgencyId = attractionBooking.AgencyId
	booking.UserId = attractionBooking.UserId
	booking.ProfileId = attractionBooking.ProfileId
	booking.AffiliateProfileId = attractionBooking.AffiliateProfileId
	booking.ItineraryId = attractionBooking.ItineraryId

	//booking.HotelExternalCode
	booking.Status = attractionBooking.Status

	booking.Email = "" //agent email
	booking.CustomerName = fmt.Sprintf("%s %s", attractionBooking.Firstname, attractionBooking.Lastname)

	booking.ProviderId = 20

	booking.BookingGroupCode = attractionBooking.ItineraryCode
	booking.ProviderBookingRef = attractionBooking.BookingReference
	booking.RoomType = "attraction"

	booking.CheckIn = attractionBooking.From
	booking.CheckOut = attractionBooking.To

	booking.Details = "{}"

	booking.Total = attractionBooking.TotalPrice
	booking.ProviderTotal = attractionBooking.ProviderTotal
	booking.GuestTotalPrice = attractionBooking.TotalPrice
	booking.Commission = 0
	booking.CommissionPayout = attractionBooking.CommissionPayout
	booking.CommissionRr = attractionBooking.CommissionCompany

	booking.PaymentRef = attractionBooking.PaymentRef
	booking.PaidAt = attractionBooking.PaidAt

	booking.PaymentType = attractionBooking.PaymentTypeBooking
	booking.CcProvider = attractionBooking.CcProvider
	booking.PaidByPoints = attractionBooking.PaidByPoints

	return booking
}

func MapBookingToAttractionBooking(booking *Booking, attractionBooking *AttractionBooking) *AttractionBooking {

	attractionBooking.TotalPrice = booking.Total

	attractionBooking.ProviderTotal = booking.ProviderTotal
	attractionBooking.CommissionPayout = booking.CommissionPayout
	attractionBooking.CommissionCompany = booking.CommissionRr

	attractionBooking.PaymentRef = booking.PaymentRef
	attractionBooking.PaidAt = booking.PaidAt

	attractionBooking.PaymentTypeBooking = booking.PaymentType
	attractionBooking.CcProvider = booking.CcProvider
	attractionBooking.PaidByPoints = booking.PaidByPoints

	attractionBooking.GstType = booking.GstType
	attractionBooking.GstValue = booking.GstValue

	attractionBooking.OriginalBookingId = booking.OriginalBookingId

	return attractionBooking
}
