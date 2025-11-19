package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type PriceChangeLogController struct {
	Context              *rrcontext.Context
	PriceChangeLogAction *action.PriceChangeLogAction
}

func NewPriceChangeLogController(context *rrcontext.Context) *PriceChangeLogController {
	return &PriceChangeLogController{
		Context:              context,
		PriceChangeLogAction: action.NewPriceChangeLogAction(context),
	}
}

func (m *PriceChangeLogController) LogPriceChange(priceLogRequest *model.PriceLogRequest) *JsonResponse {

	err := m.PriceChangeLogAction.LogPriceChange(priceLogRequest)

	return &JsonResponse{
		Body:  nil,
		Error: GenerateJsonError(err),
	}
}
