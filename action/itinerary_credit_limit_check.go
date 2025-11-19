package action

import (
	"roomres/repository"
)

func (m *ItineraryAction) CheckPoaCreditLimit(itinerary *repository.Itinerary) bool {
	creditLimit := m.GenerateCreditLimit(itinerary)
	return creditLimit.PoaCreditOk

}

func (m *ItineraryAction) CheckDeferredCreditLimit(itinerary *repository.Itinerary) bool {
	creditLimit := m.GenerateCreditLimit(itinerary)
	return creditLimit.DeferCreditOk
}
