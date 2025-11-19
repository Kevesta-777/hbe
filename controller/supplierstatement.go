package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type SupplierStatementController struct {
	Context *rrcontext.Context

	SupplierStatementAction *action.SupplierStatementAction
}

func NewSupplierStatementController(context *rrcontext.Context) *SupplierStatementController {
	return &SupplierStatementController{
		Context: context,

		SupplierStatementAction: action.NewSupplierStatementAction(context),
	}
}

func (m *SupplierStatementController) GetSupplierStatements(searchItem *model.SupplierStatementSearch) *JsonResponse {

	supplierstatements, totalCount, err := m.SupplierStatementAction.GetSupplierStatements(searchItem)

	if err == nil {
		return &JsonResponse{
			Body: &model.SupplierStatementPage{
				Total:                 totalCount,
				Offset:                searchItem.Offset,
				PageSize:              searchItem.Limit,
				SupplierStatementList: supplierstatements,
			},
			Error: nil,
		}
	} else {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

}

func (m *SupplierStatementController) GetSupplierStatement(supplierStatement *model.SupplierStatement) *JsonResponse {

	supplierStatement = m.SupplierStatementAction.GetSupplierStatement(supplierStatement)

	return &JsonResponse{
		Body: supplierStatement,
	}
}

func (m *SupplierStatementController) CreateSupplierStatement(supplierStatement *model.SupplierStatement) *JsonResponse {

	supplierStatement = m.SupplierStatementAction.CreateSupplierStatement(supplierStatement)

	return &JsonResponse{
		Body: supplierStatement,
	}
}

func (m *SupplierStatementController) UpdateSupplierStatement(supplierStatement *model.SupplierStatement) *JsonResponse {

	supplierStatement = m.SupplierStatementAction.UpdateSupplierStatement(supplierStatement)

	return &JsonResponse{
		Body: supplierStatement,
	}
}
