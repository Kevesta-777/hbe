package action

import (
	"roomres/repository"
)

func (m *ItineraryAction) GenerateCreditLimit(itinerary *repository.Itinerary) *repository.CreditLimit {

	agency := m.AgencyRepository.Get(itinerary.AgencyId)
	creditAllowed := agency.SettingsCheckCreditLimit()
	if creditAllowed == false {
		return &repository.CreditLimit{PoaCreditOk: true, DeferCreditOk: true}
	}
	notBilledTotal := m.AgencyRepository.GetNotBilledAmount(agency.Id)
	unpaid_total := m.AgencyRepository.GetUnpaidAmount(agency.Id)
	poaCurrent := float32(notBilledTotal) + float32(unpaid_total)
	poaCurrentWithItinerary := poaCurrent + itinerary.TotalChargeAmount
	deferCurrent := m.AgencyRepository.GetDeferrdTotal(agency.Id)
	deferCurrentWithItinerary := deferCurrent + itinerary.TotalChargeAmount
	poaCreditOk := false
	deferCreditOk := false
	if poaCurrentWithItinerary < float32(agency.CreditLimit) {
		poaCreditOk = true
	}
	if deferCurrentWithItinerary < float32(agency.CreditDeferLimit) {
		deferCreditOk = true
	}

	creditimit := &repository.CreditLimit{
		PoaCreditLimit:            float32(agency.CreditLimit),
		PoaCurrent:                poaCurrent,
		PoaCurrentWithItinerary:   poaCurrentWithItinerary,
		PoaCreditOk:               poaCreditOk,
		DeferCreditLimit:          float32(agency.CreditDeferLimit),
		DeferCurrent:              float32(deferCurrent),
		DeferCurrentWithItinerary: deferCurrentWithItinerary,
		DeferCreditOk:             deferCreditOk,
	}
	return creditimit

}
