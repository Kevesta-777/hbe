package controller

import "roomres/repository"

func (m *PayableInvoiceGroupController) GetPoaDateList() *JsonResponse {

	return &JsonResponse{
		Body:  m.PayableInvoiceGroupAction.GetPoaDateList(),
		Error: nil,
	}
}

func (m *PayableInvoiceGroupController) ReportByPoa(groupIds []int) ([][]*repository.PayableInvoiceGroupBookingView, string) {

	finalInvoiceList, fileName := m.PayableInvoiceGroupAction.ReportByPoa(groupIds)

	return finalInvoiceList, fileName
}
