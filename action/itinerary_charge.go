package action

import (
	"fmt"
	"roomres/repository"
	"roomres/utils"
	"strconv"
	"time"
)

func (m *ItineraryAction) ChargeByItineraryId(agencyId, itineraryId int) {

	//itinerary := m.LoadItinerary(itineraryId)

	itinerary := m.LoadItineraryByStatus(itineraryId, []int{
		repository.BookingStatusConfirmed,
	})

	if itinerary.AgencyId != agencyId {
		return
	}

	for _, booking := range itinerary.Bookings {

		booking.PaymentType = repository.EnettCode

		m.BookingRepository.Save(booking)
	}

	for _, booking := range itinerary.TransferBookings {

		booking.PaymentTypeBooking = repository.EnettCode

		m.TransferBookingRepository.Save(booking)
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
	}

	preparedItineraryCode := utils.PrepareStatementText(itinerary.Code, strconv.Itoa(itinerary.Id))

	/// charge ennet
	response := m.PaymentAction.EnettProcessDebitRequest(&utils.EnettDebitRequest{
		TransId:       strconv.Itoa(itinerary.Id),
		PrimaryRef:    preparedItineraryCode,
		SecondaryRef:  preparedItineraryCode,
		PassengerName: customerName,
		DepartureDate: departureDate,
		Notes:         "",
		Amount:        itinerary.TotalChargeAmount, //itinerary.TotalChargeAmount,
		Currency:      itinerary.ProfileCurrency,   //"AUD",
		PaymentDate:   time.Now().Format(utils.LayoutYYYYMMDD),
		AgentId:       agencySettings.EnettEcn,
		Payer:         agencySettings.EnettEcn,
	})

	if response.Successful {

		paidTime := time.Now()

		itinerary.PaymentRef = response.TransactionId

		itinerary.PaidAt.Time = paidTime
		itinerary.PaidAt.Valid = true

		for _, booking := range itinerary.Bookings {

			booking.PaymentRef = response.TransactionId

			booking.PaidAt.Time = paidTime
			booking.PaidAt.Valid = true

			m.BookingRepository.Save(booking)
		}

		for _, booking := range itinerary.TransferBookings {

			booking.PaymentRef = response.TransactionId

			booking.PaidAt.Time = paidTime
			booking.PaidAt.Valid = true

			m.TransferBookingRepository.Save(booking)
		}

		m.SaveItinerary(itinerary)
	}
}
