package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"strconv"
	"time"

	. "github.com/ahmetb/go-linq"
)

func (m *ItineraryAction) ChargeDeferredPayment(itinerary *repository.Itinerary) {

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

			return items
		}(),
	})

	for _, booking := range itinerary.Bookings {

		booking.PaymentType = repository.EnettCode

		m.BookingRepository.Save(booking)
	}

	for _, booking := range itinerary.TransferBookings {

		booking.PaymentType = repository.EnettCode

		m.TransferBookingRepository.Save(booking)
	}

	for _, booking := range itinerary.AttractionBookings {

		booking.PaymentType = repository.EnettCode

		m.BookingRepository.Save(booking)
	}

	for _, booking := range itinerary.CarRentalBookings {

		booking.PaymentType = repository.EnettCode

		m.BookingRepository.Save(booking)
	}

	agencySettings := m.AgencyRepository.GetSettings(itinerary.AgencyId)

	customerName := "tbd"
	departureDate := utils.GetCurrentLocalCompanyTime().Format(utils.LayoutYYYYMMDD)

	if len(itinerary.Bookings) > 0 {

		firstBooking := itinerary.Bookings[0]

		customerName = firstBooking.CustomerName
		departureDate = firstBooking.CheckIn.Format(utils.LayoutYYYYMMDD)
	} else if len(itinerary.TransferBookings) > 0 {

		firstTransferBooking := itinerary.TransferBookings[0]

		customerName = fmt.Sprintf("%s %s", firstTransferBooking.Firstname, firstTransferBooking.Lastname)
		departureDate = firstTransferBooking.PickupOneway.Format(utils.LayoutYYYYMMDD)
	} else if len(itinerary.AttractionBookings) > 0 {

		firstBooking := itinerary.AttractionBookings[0]

		customerName = firstBooking.CustomerName
		departureDate = firstBooking.CheckIn.Format(utils.LayoutYYYYMMDD)
	} else if len(itinerary.CarRentalBookings) > 0 {

		firstBooking := itinerary.CarRentalBookings[0]

		customerName = firstBooking.CustomerName
		departureDate = firstBooking.CheckIn.Format(utils.LayoutYYYYMMDD)
	}

	response := m.PaymentAction.EnettProcessDebitRequest(&utils.EnettDebitRequest{
		TransId:       strconv.Itoa(itinerary.Id),
		PrimaryRef:    itinerary.Code,
		SecondaryRef:  itinerary.Code,
		PassengerName: customerName,
		DepartureDate: departureDate,
		Notes:         "",
		Amount:        userTransaction.ChargeAmount,
		Currency:      itinerary.ProfileCurrency,
		PaymentDate:   time.Now().Format(utils.LayoutYYYYMMDD),
		AgentId:       agencySettings.EnettEcn,
		Payer:         agencySettings.EnettEcn,
	})

	if response.Successful {

		paidTime := time.Now()

		itinerary.PaymentRef = response.TransactionId

		itinerary.PaidAt.Time = paidTime
		itinerary.PaidAt.Valid = true

		itinerary.Status = repository.ItineraryStatusConfirmed

		indexedBookings := userTransaction.GetIndexedItems()

		for _, booking := range itinerary.Bookings {

			booking.PaymentRef = response.TransactionId

			booking.PaidAt.Time = paidTime
			booking.PaidAt.Valid = true

			booking.Status = repository.BookingStatusConfirmed

			if item, ok := indexedBookings[booking.BookingId]; ok {

				booking.PaidByPoints = item.PointsAmount
			}

			m.BookingRepository.Save(booking)
		}

		for _, booking := range itinerary.TransferBookings {

			booking.PaymentRef = response.TransactionId

			booking.PaidAt.Time = paidTime
			booking.PaidAt.Valid = true

			booking.Status = repository.BookingStatusConfirmed

			if item, ok := indexedBookings[booking.Id]; ok {

				booking.PaidByPoints = item.PointsAmount
			}

			m.TransferBookingRepository.Save(booking)
		}

		for _, booking := range itinerary.AttractionBookings {

			booking.PaymentRef = response.TransactionId

			booking.PaidAt.Time = paidTime
			booking.PaidAt.Valid = true

			booking.Status = repository.BookingStatusConfirmed

			if item, ok := indexedBookings[booking.BookingId]; ok {

				booking.PaidByPoints = item.PointsAmount
			}

			m.BookingRepository.Save(booking)
		}

		for _, booking := range itinerary.CarRentalBookings {

			booking.PaymentRef = response.TransactionId

			booking.PaidAt.Time = paidTime
			booking.PaidAt.Valid = true

			booking.Status = repository.BookingStatusConfirmed

			if item, ok := indexedBookings[booking.BookingId]; ok {

				booking.PaidByPoints = item.PointsAmount
			}

			m.BookingRepository.Save(booking)
		}

		m.SaveItinerary(itinerary)
	}
}
