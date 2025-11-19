package action

import (
	"fmt"
	"roomres/action/deferred"
	"roomres/repository"
	"time"
)

func (m *ItineraryTickerAction) ProcessDeferredPaymentsToCancel() {

	itineraries := m.BookingItineraryRepository.ListByStatus([]int{repository.ItineraryStatusDeferred})

	currentDate := time.Now().UTC()

	counter := 0

	fmt.Printf("ProcessDeferredPaymentsToCancel - Deferred itineraries = %d\n", len(itineraries))

	for _, itinerary := range itineraries {

		// skip new deferred records with Pay By Date
		if itinerary.PayByDate.Valid {
			continue
		}

		if counter >= 20 {
			break
		}

		if !itinerary.CancellationDeadline.Valid {

			m.ChargeDeferredCancel(itinerary)
			counter++
			continue
		}

		agency := m.AgencyRepository.Get(itinerary.AgencyId)

		if !deferred.CheckDeferDeadline(currentDate, itinerary.CancellationDeadline.Time, agency.DeferDays) {
			fmt.Printf("ProcessDeferredPaymentsToCancel - Not ready to charge yet = %d\n", itinerary.Id)
			continue
		}

		m.ChargeDeferredCancel(itinerary)
		counter++
		continue
	}
}

func (m *ItineraryTickerAction) ChargeDeferredCancel(itinerary *repository.Itinerary) {
	m.ItineraryAction.ChargeDeferredCancel(itinerary)
}
