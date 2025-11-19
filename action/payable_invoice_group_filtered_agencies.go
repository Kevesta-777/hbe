package action

import (
	"roomres/repository"
	"time"
)

func (m *PayableInvoiceGroupAction) GeneratePOAInvoices(invoiceBy time.Time) {
	agencies := m.AgencyRepository.ListByAgencySettingMask(repository.AgencySettingsPaymentOnAccount)

	for _, agency := range agencies {
		m.PreparePOAInvoiceGroup(agency.Id, invoiceBy)
	}
}
