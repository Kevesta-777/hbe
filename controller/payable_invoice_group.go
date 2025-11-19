package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
)

type PayableInvoiceGroupController struct {
	Context *rrcontext.Context

	PayableInvoiceGroupAction *action.PayableInvoiceGroupAction
}

func NewPayableInvoiceGroupController(context *rrcontext.Context) *PayableInvoiceGroupController {
	return &PayableInvoiceGroupController{
		Context:                   context,
		PayableInvoiceGroupAction: action.NewPayableInvoiceGroupAction(context),
	}
}

func (m *PayableInvoiceGroupController) List(paid bool) *JsonResponse {

	return &JsonResponse{
		Body:  m.PayableInvoiceGroupAction.List(paid),
		Error: nil,
	}
}

func (m *PayableInvoiceGroupController) PaginatedList(paid bool, limit int64, offset int64) *JsonResponse {

	poaInvoices, totalCount := m.PayableInvoiceGroupAction.PaginatedList(paid, limit, offset)
	return &JsonResponse{
		// Body:  m.PayableInvoiceGroupAction.List(paid),
		Body: &model.PoaInvoicePage{
			Total:    totalCount,
			PageSize: limit,
			PoaList:  poaInvoices,
		},
		Error: nil,
	}
}

func (m *PayableInvoiceGroupController) Filter(poaInvoiceFilterRequest *model.PoaInvoiceFilterRequest) *JsonResponse {

	poaInvoices, totalCount := m.PayableInvoiceGroupAction.Filter(poaInvoiceFilterRequest)
	return &JsonResponse{
		Body: &model.PoaInvoicePage{
			Total:    totalCount,
			PageSize: int64(poaInvoiceFilterRequest.PageSize),
			PoaList:  poaInvoices,
		},
		Error: nil,
	}
}

func (m *PayableInvoiceGroupController) GetByGroupId(groupId int) *JsonResponse {

	poaInvoicesFromGroup := m.PayableInvoiceGroupAction.GetByGroupId(groupId)
	return &JsonResponse{
		// Body:  m.PayableInvoiceGroupAction.List(paid),
		Body:  poaInvoicesFromGroup,
		Error: nil,
	}
}

func (m *PayableInvoiceGroupController) ReportByGroupId(groupId int) ([]*repository.PayableInvoiceGroupBookingView, string) {

	finalInvoiceList, fileName := m.PayableInvoiceGroupAction.GetInvoiceList(groupId)
	return finalInvoiceList, fileName
}

func (m *PayableInvoiceGroupController) ExcelReportByGroupId(groupId int) ([]byte, error) {

	err, content := m.PayableInvoiceGroupAction.GetInvoiceListForExcel(groupId)
	return content, err
}

func (m *PayableInvoiceGroupController) PdfReportByGroupId(groupId int) ([]byte, error) {

	err, content := m.PayableInvoiceGroupAction.GetInvoiceListForPdf(groupId)
	return content, err
}

func (m *PayableInvoiceGroupController) SetPaid(payableInvoiceId int, paid bool) *JsonResponse {

	return &JsonResponse{
		Body:  m.PayableInvoiceGroupAction.SetPaid(payableInvoiceId, paid),
		Error: nil,
	}
}

func (m *PayableInvoiceGroupController) SendPdfInvoice(request *model.AgencySendPdfInvoice) *JsonResponse {

	response := m.PayableInvoiceGroupAction.SendPdfInvoice(request)

	return &JsonResponse{
		Body: response,
	}
}
