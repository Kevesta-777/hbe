package action

import (
	"math"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/repository"
	"time"
)

func (m *SystemReportAction) GenerateGetARoomBookingMismatchReport(toDate time.Time, numDaysBack int) []*model.AgodaMismatchReport {

	return m.GenerateCommonBookingMismatchReport(
		repository.DashboardReportType_GetARoomMismatch,
		toDate,
		numDaysBack,
		5,
		models.GetARoom,
		"GetARoom",
		func(rrBooking *repository.Booking, booking *models.BookingReport) bool {

			if rrBooking.Status == repository.BookingStatusItineraryTMP || rrBooking.Status == repository.BookingStatusItineraryReadyToAutoCancel {
				return false
			}

			if (booking.StatusRaw == "confirmed") &&
				(rrBooking.Status == repository.BookingStatusConfirmed ||
					rrBooking.Status == repository.BookingStatusItineraryHold ||
					rrBooking.Status == repository.BookingStatusItineraryHoldNew ||
					rrBooking.Status == repository.BookingStatusDeferredConfirmed) {
				//same status
				return false
			}

			if (booking.StatusRaw == "cancelled") &&
				(rrBooking.Status != repository.BookingStatusConfirmed &&
					rrBooking.Status != repository.BookingStatusItineraryHold &&
					rrBooking.Status != repository.BookingStatusItineraryHoldNew &&
					rrBooking.Status != repository.BookingStatusDeferredConfirmed) {

				return false
			}

			if (booking.StatusRaw == "confirmed") &&
				(rrBooking.Status == repository.BookingStatusCancelledWithCharges) {

				if math.Abs(float64(rrBooking.ProviderTotal-booking.Total)) < float64(rrBooking.ProviderTotal/100.0) {

					return false
				}
			}

			return true
		},
		func(booking *models.BookingReport) bool {

			return true
		},
	)
}
