package action

import (
	"roomres/repository"
	"roomres/utils"
)

func (m *ItineraryAction) AdjustItineraryBookingTotalPerPaymentIntentAmount(
	itinerary *repository.Itinerary,
	itineraryRequest *repository.ItineraryRequest,
	paymentIntentAmount int64,
) {

	// do not update 0 payment intent amount - it means something went wrong before this function call
	if paymentIntentAmount == 0 {
		return
	}

	// adjust totals only in case of a single hotel booking
	if len(itinerary.Bookings) != 1 || len(itinerary.Bookings) == 0 ||
		len(itinerary.TransferBookings) > 0 ||
		len(itinerary.AttractionBookings) > 0 ||
		len(itinerary.CarRentalBookings) > 0 ||
		len(itinerary.MultiTourBookings) > 0 {

		return
	}

	itinerary.Bookings[0].Total = utils.StripeAmountToSystemAmount(paymentIntentAmount) + itinerary.Bookings[0].PaidByPoints
	itinerary.TotalChargeAmount = utils.StripeAmountToSystemAmount(paymentIntentAmount) + itinerary.Bookings[0].PaidByPoints
}
