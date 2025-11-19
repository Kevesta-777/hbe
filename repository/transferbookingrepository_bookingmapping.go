package repository

import (
	"fmt"
	"roomres/utils"
)

func MapTransferBookingToBooking(transferBooking *TransferBooking, booking *Booking) *Booking {

	if booking == nil {

		booking = &Booking{}
		booking.Details = "{}"
	}

	booking.BookingId = transferBooking.Id
	booking.OriginalBookingId = transferBooking.OriginalBookingId
	booking.AgencyId = transferBooking.AgencyId
	booking.UserId = transferBooking.UserId
	booking.ProfileId = transferBooking.ProfileId
	booking.AffiliateProfileId = transferBooking.AffiliateProfileId
	booking.ItineraryId = transferBooking.ItineraryId

	booking.HotelId = HotelId_Transfer // 263088
	//booking.HotelExternalCode
	booking.Status = transferBooking.Status

	booking.Email = "" //agent email
	booking.CustomerName = fmt.Sprintf("%s %s", transferBooking.Firstname, transferBooking.Lastname)

	booking.ProviderId = 16 // holidays taxi

	booking.BookingGroupCode = transferBooking.ItineraryCode
	booking.ProviderBookingRef = transferBooking.BookingReference
	booking.RoomType = "transfer"
	booking.CheckIn = utils.AdjustDateYMD(transferBooking.PickupOneway)
	booking.CheckOut = utils.AdjustDateYMD(transferBooking.PickupOneway.AddDate(0, 0, 1))

	booking.Total = transferBooking.TotalPrice
	booking.ProviderTotal = transferBooking.ProviderTotal
	booking.GuestTotalPrice = transferBooking.GuestTotalPrice
	booking.Commission = 0
	booking.CommissionPayout = transferBooking.CommissionPayout
	booking.CommissionRr = transferBooking.CommissionCompany

	booking.PaymentRef = transferBooking.PaymentRef
	booking.PaidAt = transferBooking.PaidAt

	booking.PaymentType = transferBooking.PaymentTypeBooking
	booking.CcProvider = transferBooking.CcProvider
	booking.PaidByPoints = transferBooking.PaidByPoints

	booking.AgentBookingFee = transferBooking.AgentBookingFee

	booking.ProductTypeId = ProductTypeIdTransfer

	return booking
}

func MapBookingToTranferBooking(booking *Booking, transferBooking *TransferBooking) *TransferBooking {

	/*
		no reason why not to add it here -just never tested
		transferBooking.AgencyId = booking.AgencyId
		transferBooking.UserId = booking.UserId
		transferBooking.Status = booking.Status
	*/

	transferBooking.Status = booking.Status

	transferBooking.TotalPrice = booking.Total

	transferBooking.ProviderTotal = booking.ProviderTotal
	transferBooking.CommissionPayout = booking.CommissionPayout
	transferBooking.CommissionCompany = booking.CommissionRr

	transferBooking.GuestTotalPrice = booking.GuestTotalPrice

	transferBooking.PaymentRef = booking.PaymentRef
	transferBooking.PaidAt = booking.PaidAt

	transferBooking.PaymentTypeBooking = booking.PaymentType
	transferBooking.CcProvider = booking.CcProvider
	transferBooking.PaidByPoints = booking.PaidByPoints
	transferBooking.PointsEarned = booking.PointsEarned

	transferBooking.GstType = booking.GstType
	transferBooking.GstValue = booking.GstValue

	transferBooking.OriginalBookingId = booking.OriginalBookingId
	transferBooking.PayByDate = booking.PayByDate
	transferBooking.ProviderId = booking.ProviderId

	transferBooking.AgentBookingFee = booking.AgentBookingFee

	return transferBooking
}
