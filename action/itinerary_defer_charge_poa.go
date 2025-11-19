package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"

	. "github.com/ahmetb/go-linq"
)

func (m *ItineraryAction) ChargeDeferredPaymentPOA(itinerary *repository.Itinerary) {

	paymentType := repository.PaymentTypePoa

	itinerary = m.LoadItinerary(itinerary.Id)

	// bookings
	From(itinerary.Bookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusDeferredConfirmed

	}).ToSlice(&itinerary.Bookings)

	//transfers
	From(itinerary.TransferBookings).Where(func(i interface{}) bool {

		return i.(*repository.TransferBooking).Status == repository.BookingStatusDeferredConfirmed

	}).ToSlice(&itinerary.TransferBookings)

	//attractions
	From(itinerary.AttractionBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusDeferredConfirmed

	}).ToSlice(&itinerary.AttractionBookings)

	//carrental
	From(itinerary.CarRentalBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusDeferredConfirmed

	}).ToSlice(&itinerary.CarRentalBookings)

	//multi days tours
	From(itinerary.MultiTourBookings).Where(func(i interface{}) bool {

		return i.(*repository.Booking).Status == repository.BookingStatusDeferredConfirmed

	}).ToSlice(&itinerary.MultiTourBookings)

	itinerary = m.RecalculateItinerary(itinerary)
	m.SaveItinerary(itinerary)

	/// insert the charge
	userTransaction := m.UserTransactionAction.Charge(&model.UserTransactionRequest{
		AgencyId: itinerary.AgencyId,
		UserId:   itinerary.UserId,

		TotalAmount: itinerary.TotalChargeAmount,
		PointsToUse: 0.0,

		Items: func() []*model.UserTransactionItem {

			items := []*model.UserTransactionItem{}

			for _, v := range itinerary.Bookings {

				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.BookingId,

					Amount: v.Total,
				})
			}

			for _, v := range itinerary.TransferBookings {

				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.Id,

					Amount: v.TotalPrice,
				})
			}

			for _, v := range itinerary.AttractionBookings {

				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.BookingId,

					Amount: v.Total,
				})
			}

			for _, v := range itinerary.CarRentalBookings {

				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.BookingId,

					Amount: v.Total,
				})
			}

			for _, v := range itinerary.MultiTourBookings {

				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.BookingId,

					Amount: v.Total,
				})
			}
			return items
		}(),
	})

	paidTime := time.Now()

	itinerary.PaymentRef = utils.GeneratePOAPaymentReference(itinerary.Id)

	itinerary.PaidAt.Time = paidTime
	itinerary.PaidAt.Valid = true

	for _, booking := range itinerary.Bookings {

		booking.PaymentRef = itinerary.PaymentRef
		booking.PaymentType = paymentType
		booking.PaidAt.Time = paidTime
		booking.PaidAt.Valid = true

		m.BookingRepository.Save(booking)
	}

	for _, booking := range itinerary.TransferBookings {

		booking.PaymentRef = itinerary.PaymentRef
		booking.PaymentTypeBooking = paymentType
		booking.PaidAt.Time = paidTime
		booking.PaidAt.Valid = true

		m.TransferBookingRepository.Save(booking)
	}

	for _, booking := range itinerary.AttractionBookings {

		booking.PaymentRef = itinerary.PaymentRef
		booking.PaymentType = paymentType
		booking.PaidAt.Time = paidTime
		booking.PaidAt.Valid = true

		m.BookingRepository.Save(booking)
	}

	for _, booking := range itinerary.CarRentalBookings {

		booking.PaymentRef = itinerary.PaymentRef
		booking.PaymentType = paymentType
		booking.PaidAt.Time = paidTime
		booking.PaidAt.Valid = true

		m.BookingRepository.Save(booking)
	}

	for _, booking := range itinerary.MultiTourBookings {

		booking.PaymentRef = itinerary.PaymentRef
		booking.PaymentType = paymentType
		booking.PaidAt.Time = paidTime
		booking.PaidAt.Valid = true

		m.BookingRepository.Save(booking)
	}

	m.SaveItinerary(itinerary)

	m.UserTransactionAction.ActivateTransactions(userTransaction)
}
