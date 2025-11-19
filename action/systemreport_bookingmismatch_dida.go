package action

import (
	"math"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/repository"
	"time"
)

func (m *SystemReportAction) GenerateDidaBookingMismatchReport(toDate time.Time, numDaysBack int) []*model.DidaMismatchReport {

	return m.GenerateCommonDidaBookingMismatchReport(
		repository.DashboardReportType_DidaMismatch,
		toDate,
		numDaysBack,
		models.Dida,
		"Dida",
		func(rrBooking *repository.Booking, booking *models.BookingReport) bool {

			if rrBooking.Status == repository.BookingStatusItineraryTMP || rrBooking.Status == repository.BookingStatusItineraryReadyToAutoCancel {
				return false
			}

			if (booking.StatusRaw == "Confirmed") &&
				(rrBooking.Status == repository.BookingStatusConfirmed ||
					rrBooking.Status == repository.BookingStatusItineraryHold ||
					rrBooking.Status == repository.BookingStatusItineraryHoldNew ||
					rrBooking.Status == repository.BookingStatusDeferredConfirmed) {

				//same status
				return false
			}

			if (booking.StatusRaw == "Canceled") &&
				(rrBooking.Status != repository.BookingStatusConfirmed &&
					rrBooking.Status != repository.BookingStatusItineraryHold &&
					rrBooking.Status != repository.BookingStatusItineraryHoldNew &&
					rrBooking.Status != repository.BookingStatusDeferredConfirmed) {

				return false
			}

			if (booking.StatusRaw == "Confirmed") &&
				(rrBooking.Status == repository.BookingStatusCancelledWithCharges) {

				if math.Abs(float64(rrBooking.ProviderTotal-booking.Total)) < float64(rrBooking.ProviderTotal/100.0) {

					return false
				}
			}

			return true
		},
		func(booking *models.BookingReport) bool {

			if booking.StatusRaw == "Failed" {
				return false
			}

			return true
		},
	)
}
