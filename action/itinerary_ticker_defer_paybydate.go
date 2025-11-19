package action

import (
	"fmt"
	"roomres/action/deferred"
	"roomres/repository"
	"time"
)

func (m *ItineraryTickerAction) ProcessDeferredPaymentsPayByDate() {

	itineraries := m.BookingItineraryRepository.ListByStatus([]int{repository.ItineraryStatusDeferred})

	currentDate := time.Now()

	counter := 0

	fmt.Printf("Deferred Pay BY date itineraries = %d\n", len(itineraries))

	for _, itinerary := range itineraries {

		// skip old itineraries in the new scheduler - keep only new itineraries with a Pay By Date here
		if !itinerary.PayByDate.Valid || !deferred.IsPaymentMethodPaymentOnAccount(itinerary.RequestedPaymentMethod) {
			continue
		}

		if counter >= 5 {
			break
		}

		if !deferred.CheckDeferDeadlinePayByDatePOA(currentDate, itinerary.PayByDate.Time) {
			fmt.Printf("Deferred Pay BY date , Not ready to charge yet = %d\n", itinerary.Id)
			continue
		}

		m.ChargeDeferredPaymentPOA(itinerary)
		counter++
		continue
	}
}

func (m *ItineraryTickerAction) ChargeDeferredPaymentPOA(itinerary *repository.Itinerary) {
	m.ItineraryAction.ChargeDeferredPaymentPOA(itinerary)
}
