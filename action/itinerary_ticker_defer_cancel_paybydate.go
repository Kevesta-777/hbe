package action

import (
	"fmt"
	"roomres/action/deferred"
	"roomres/repository"
	"time"
)

func (m *ItineraryTickerAction) ProcessDeferredPaymentsToCancelPyByDate() {

	itineraries := m.BookingItineraryRepository.ListByStatus([]int{repository.ItineraryStatusDeferred})

	//currentDate := time.Now().UTC().Add(-time.Hour * 6)

	currentDate := time.Now().UTC()
	currentDate = time.Date(currentDate.Year(), currentDate.Month(), currentDate.Day(), 0, 0, 0, 0, currentDate.Location())

	counter := 0

	fmt.Printf("ProcessDeferredPaymentsToCancelPyByDate - Deferred itineraries = %d\n", len(itineraries))

	for _, itinerary := range itineraries {

		// skip old deferred record with out Pay By Date and not credit card
		if !itinerary.PayByDate.Valid || !deferred.IsPaymentMethodCreditCard(itinerary.RequestedPaymentMethod) {
			continue
		}

		if counter >= 50 {
			break
		}

		if !deferred.CheckDeferDeadlinePayByDateCreditCard(currentDate, itinerary.PayByDate.Time) {
			fmt.Printf("ProcessDeferredPaymentsToCancelPyByDate - Not ready to charge yet = %d\n", itinerary.Id)
			continue
		}

		m.ChargeDeferredCancel(itinerary)
		fmt.Println("m.ChargeDeferredCancel(itinerary)", itinerary.Id)

		counter++
		continue
	}
}
