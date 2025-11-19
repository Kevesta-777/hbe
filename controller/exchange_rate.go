package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type ExchangeRateController struct {
	Context *rrcontext.Context

	ExchangeRateAction *action.ExchangeRateAction
}

func NewExchangeRateController(context *rrcontext.Context) *ExchangeRateController {
	return &ExchangeRateController{
		Context: context,

		ExchangeRateAction: action.NewExchangeRateAction(context),
	}
}

func (m *ExchangeRateController) GetExchangeRates() *JsonResponse {
	return &JsonResponse{
		Body:  m.ExchangeRateAction.GetExchangeRates(),
		Error: nil,
	}
}

func (m *ExchangeRateController) GetExchangeRate(id int) *JsonResponse {

	return &JsonResponse{
		Body: m.ExchangeRateAction.GetExchangeRate(id),
	}
}

func (m *ExchangeRateController) CreateExchangeRate(data *model.ExchangeRate) *JsonResponse {

	res := m.ExchangeRateAction.SaveExchangeRate(data)

	return &JsonResponse{
		Body: res,
	}
}

func (m *ExchangeRateController) UpdateExchangeRate(data *model.ExchangeRate) *JsonResponse {

	data = m.ExchangeRateAction.SaveExchangeRate(data)

	return &JsonResponse{
		Body: data,
	}
}

func (m *ExchangeRateController) DeleteExchangeRate(id int) error {

	err := m.ExchangeRateAction.DeleteExchangeRate(id)

	return err
}
