package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type StripeController struct {
	Context *rrcontext.Context

	PaymentAction *action.PaymentAction
}

func NewStripeController(context *rrcontext.Context) *StripeController {
	return &StripeController{
		Context:       context,
		PaymentAction: action.NewPaymentAction(context),
	}
}

func (m *StripeController) CreateStripeIndent(request *model.StripePaymentRequest) *JsonResponse {
	ret, err := m.PaymentAction.CreatePaymentIndent(request)
	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{
				Message: err.Error(),
			},
		}
	}

	return &JsonResponse{
		Body:  ret,
		Error: nil,
	}
}

func (m *StripeController) CreateStripeIndentPublic(request *model.StripePaymentRequestPublic) *JsonResponse {
	ret, err := m.PaymentAction.CreatePaymentIndentPublic(request)
	if err != nil {
		return &JsonResponse{
			Error: &JsonResponseError{
				Message: err.Error(),
			},
		}
	}

	return &JsonResponse{
		Body:  ret,
		Error: nil,
	}
}
