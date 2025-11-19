package hoteldo

import (
	"encoding/json"
	"roomres/hbemodels/models"
	"roomres/utils"
	"strings"
)

func mapping_bookingreport_to_hbe(responseData *BookingListResponse, request *models.BookingReportRequest, bookingReportResponse *models.BookingReportResponse) {
	bookings := []*models.BookingReport{}

	for _, booking := range responseData.BookingItems {
		var status models.BookingReportStatus
		if booking.BookingState == "CO" {
			status = models.BookingReportStatusConfirmed
		} else {
			status = models.BookingReportStatusNotConfirmed
		}

		detail, _ := json.Marshal(booking)
		bookings = append(bookings, &models.BookingReport{
			Ref:         strings.Split(booking.BookingId, "-")[0],
			CheckIn:     utils.ConvertStringToTimeWithFormat(booking.LeavingDate, "1/2/2006 3:04:05 PM"),
			CheckOut:    utils.ConvertStringToTimeWithFormat(booking.ReturnDate, "1/2/2006 3:04:05 PM"),
			BookingDate: utils.ConvertStringToTimeWithFormat(booking.BookingDate, "1/2/2006 3:04:05 PM"),
			StatusRaw:   booking.BookingState,
			Status:      status,
			Total:       booking.BookingAmmount,
			Currency:    booking.Currency,
			Detail:      string(detail),
		})
	}

	bookingReportResponse.Bookings = bookings
}
