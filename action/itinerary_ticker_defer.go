package action

import (
	"fmt"
	"roomres/action/deferred"
	"roomres/repository"
	"time"
)

func (m *ItineraryTickerAction) ProcessDeferredPayments() {

	itineraries := m.BookingItineraryRepository.ListByStatus([]int{repository.ItineraryStatusDeferred})

	currentDate := time.Now().UTC()

	counter := 0

	fmt.Printf("Deferred itineraries = %d\n", len(itineraries))

	for _, itinerary := range itineraries {

		// skip Pay By date itineraries in the old scheduler
		if itinerary.PayByDate.Valid {
			continue
		}

		if counter >= 5 {
			break
		}

		if !itinerary.CancellationDeadline.Valid {

			m.ChargeDeferredPayment(itinerary)
			counter++
			continue
		}

		agency := m.AgencyRepository.Get(itinerary.AgencyId)

		if !deferred.CheckDeferDeadline(currentDate, itinerary.CancellationDeadline.Time, agency.DeferDays) {
			fmt.Printf("Not ready to charge yet = %d\n", itinerary.Id)
			continue
		}

		m.ChargeDeferredPayment(itinerary)
		counter++
		continue
	}
}

func (m *ItineraryTickerAction) ChargeDeferredPayment(itinerary *repository.Itinerary) {
	m.ItineraryAction.ChargeDeferredPayment(itinerary)
}
