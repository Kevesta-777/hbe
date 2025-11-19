package action

import (
	"fmt"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *PayableInvoiceGroupAction) GetPoaDateList() []*repository.PayableInvoicePoa {
	return m.PayableInvoicePoaRepository.List()
}

func (m *PayableInvoiceGroupAction) ReportByPoa(groupIds []int) ([][]*repository.PayableInvoiceGroupBookingView, string) {

	now := time.Now()
	fileName := fmt.Sprintf("Sales invoice upload %s.csv", now.Format(utils.LayoutYYYYMMDD))

	invoicePoaList := [][]*repository.PayableInvoiceGroupBookingView{}

	for _, groupId := range groupIds {
		invoiceList := m.PayableInvoiceGroupBookingRepository.GetByGroupId(groupId)
		invoicePoaList = append(invoicePoaList, invoiceList)
	}
	return invoicePoaList, fileName
}
