package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type CommissionController struct {
	Context *rrcontext.Context

	CommissionAction *action.CommissionAction
}

func NewCommissionController(context *rrcontext.Context) *CommissionController {
	return &CommissionController{
		Context: context,

		CommissionAction: action.NewCommissionAction(context),
	}
}

func (m *CommissionController) GetCommissions(searchItem *model.CommissionSearch) *JsonResponse {

	commissions, totalCount, err := m.CommissionAction.GetCommissions(searchItem)

	if err == nil {
		return &JsonResponse{
			Body: &model.CommissionPage{
				Total:          totalCount,
				Offset:         searchItem.Offset,
				PageSize:       searchItem.Limit,
				CommissionList: commissions,
			},
			Error: nil,
		}
	} else {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

}

func (m *CommissionController) GetCommission(commission *model.Commission) *JsonResponse {

	commission = m.CommissionAction.GetCommission(commission)

	return &JsonResponse{
		Body: commission,
	}
}

func (m *CommissionController) CreateCommission(commission *model.Commission) *JsonResponse {

	res := m.CommissionAction.CreateCommission(commission)

	return &JsonResponse{
		Body: res,
	}
}

func (m *CommissionController) UpdateCommission(commission *model.Commission) *JsonResponse {

	commission = m.CommissionAction.UpdateCommission(commission)

	return &JsonResponse{
		Body: commission,
	}
}
