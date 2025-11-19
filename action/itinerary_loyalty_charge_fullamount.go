package action

import (
	"roomres/action/utils"
	"roomres/model"
	"roomres/repository"
	"time"
)

func (m *ItineraryAction) LoyaltyFinalizeChargeFullAmount(itineraryAgency *repository.Agency, itinerary *repository.Itinerary, userTransaction *model.UserTransactionResponse) {

	const (
		paymentRefLoyalty  string = "loyalty"
		loyaltyPaymentType string = "cc"
	)

	paidAt := time.Now()

	itinerary.PaymentRef = paymentRefLoyalty
	itinerary.PaidAt.Valid = true
	itinerary.PaidAt.Time = paidAt

	indexedBookings := userTransaction.GetIndexedItems()

	for _, booking := range itinerary.Bookings {

		booking.PaymentRef = utils.GetPaymentReference(itineraryAgency, booking.ProviderId, paymentRefLoyalty)
		booking.PaymentType = loyaltyPaymentType
		booking.CcProvider = "stripe"
		//booking.PaidByPoints = userTransaction.PointsAmount

		booking.PaidAt.Valid = true
		booking.PaidAt.Time = paidAt

		if item, ok := indexedBookings[booking.BookingId]; ok {

			booking.PaidByPoints = item.PointsAmount
		}

		m.BookingRepository.Save(booking)
	}

	for _, booking := range itinerary.TransferBookings {

		booking.PaymentRef = paymentRefLoyalty
		booking.PaymentType = loyaltyPaymentType
		booking.CcProvider = "stripe"
		//booking.PaidByPoints = userTransaction.PointsAmount

		booking.PaidAt.Valid = true
		booking.PaidAt.Time = paidAt

		if item, ok := indexedBookings[booking.Id]; ok {

			booking.PaidByPoints = item.PointsAmount
		}

		m.TransferBookingRepository.Save(booking)
	}

	for _, booking := range itinerary.AttractionBookings {

		booking.PaymentRef = paymentRefLoyalty
		booking.PaymentType = loyaltyPaymentType
		booking.CcProvider = "stripe"
		//booking.PaidByPoints = userTransaction.PointsAmount

		booking.PaidAt.Valid = true
		booking.PaidAt.Time = paidAt

		if item, ok := indexedBookings[booking.BookingId]; ok {

			booking.PaidByPoints = item.PointsAmount
		}

		m.BookingRepository.Save(booking)
	}

	for _, booking := range itinerary.CarRentalBookings {

		booking.PaymentRef = paymentRefLoyalty
		booking.PaymentType = loyaltyPaymentType
		booking.CcProvider = "stripe"
		//booking.PaidByPoints = userTransaction.PointsAmount

		booking.PaidAt.Valid = true
		booking.PaidAt.Time = paidAt

		if item, ok := indexedBookings[booking.BookingId]; ok {

			booking.PaidByPoints = item.PointsAmount
		}

		m.BookingRepository.Save(booking)
	}

	m.SaveItinerary(itinerary)

}
