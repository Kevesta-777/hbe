package action

import (
	"fmt"
	"roomres/repository"
)

func (m *AgencyAction) ResetStripeByIds(agencyIds []int) {

	for _, v := range agencyIds {

		m.ResetStripeById(v)
	}
}

func (m *AgencyAction) ResetStripeById(agencyId int) {

	agencySettings := m.AgencyRepository.GetSettings(agencyId)

	m.ResetStripe(agencySettings)
}

func (m *AgencyAction) ResetStripe(agencySettings *repository.AgencySettings) {

	// disable enabled payment methods
	m.PaymentMethodRepository.DisablePaymentsByAgencyId(agencySettings.Id)

	// reset stripe settings
	agencySettings.AgencyStripe = nil
	m.AgencyRepository.SaveSettings(agencySettings)

	fmt.Printf("Agency Stripe %d reset \n", agencySettings.Id)
}
