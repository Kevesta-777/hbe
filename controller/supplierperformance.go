package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"

	rrmodel "roomres/model"
)

type SupplierPerformanceController struct {
	Context *rrcontext.Context

	SupplierPerformanceAction *action.SupplierPerformanceAction
}

func NewSupplierPerformanceController(context *rrcontext.Context) *SupplierPerformanceController {
	return &SupplierPerformanceController{
		Context: context,

		SupplierPerformanceAction: action.NewSupplierPerformanceAction(context),
	}
}

func (m *SupplierPerformanceController) ListAll(request *rrmodel.SupplierPerformanceSearch) *JsonResponse {

	supplierperformances, totalCount, err := m.SupplierPerformanceAction.ListAll(request)

	if err == nil {
		return &JsonResponse{
			Body: &model.SupplierPerformancePage{
				Total:                   totalCount,
				Offset:                  request.Offset,
				PageSize:                request.Limit,
				SupplierPerformanceList: supplierperformances,
			},
			Error: nil,
		}
	} else {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}
}

func (m *SupplierPerformanceController) ExcelSupplierPerformanceReport(name string, request *rrmodel.SupplierPerformanceRequest) (error, []byte) {

	return m.SupplierPerformanceAction.ExcelSupplierPerformanceReport(name, request)
}
