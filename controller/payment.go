package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)


type PaymentController struct {
	Context *rrcontext.Context

	PaymentAction *action.PaymentAction
}

func NewPaymentController(context *rrcontext.Context) *PaymentController {
	return &PaymentController{
		Context:         context,
		PaymentAction: action.NewPaymentAction(context),
	}
}


func (m *PaymentController) GetPaymentMethods(request *model.PaymentMethodRequest) *JsonResponse {

	return &JsonResponse{
		Body:  m.PaymentAction.GetPaymentMethods(request),
		Error: nil,
	}
}