package getaroom

import (
	"roomres/hbemodels/models"
	"roomres/utils"
	"strconv"
	"time"
)

func mapping_bookingreportitem_to_hbe(bookingReportItem *BookingReportItem, hbeBookingReportItem *models.BookingReport) {

	hbeBookingReportItem.Ref = bookingReportItem.Token
	hbeBookingReportItem.BookingDate, _ = time.Parse(utils.LayoutYYYY_MM_DD_T_HH_MM_SSZ, bookingReportItem.BookedAt)
	hbeBookingReportItem.InternalRef = bookingReportItem.BookingRequestCode
	hbeBookingReportItem.CheckIn, _ = time.Parse(utils.LayoutYYYYMMDD, bookingReportItem.CheckIn)
	hbeBookingReportItem.CheckOut, _ = time.Parse(utils.LayoutYYYYMMDD, bookingReportItem.CheckOut)
	hbeBookingReportItem.HotelName = bookingReportItem.PropertyName
	hbeBookingReportItem.NoRooms = bookingReportItem.RoomCount
	hbeBookingReportItem.StatusRaw = bookingReportItem.ReservationState

	if bookingReportItem.ReservationState == "cancelled" {
		hbeBookingReportItem.Status = models.BookingReportStatusNotConfirmed
	} else if bookingReportItem.ReservationState == "confirmed" {
		hbeBookingReportItem.Status = models.BookingReportStatusConfirmed
	} else {
		hbeBookingReportItem.Status = models.BookingReportStatusUndefined
	}

	{
		value, _ := strconv.ParseFloat(bookingReportItem.SellRateTotal, 64)
		hbeBookingReportItem.Total = float32(value)
	}

	hbeBookingReportItem.Currency = bookingReportItem.SellRateCurrency

	hbeBookingReportItem.SupplierBookingUrl = GenerateBookingUrl(hbeBookingReportItem.Ref)
}
