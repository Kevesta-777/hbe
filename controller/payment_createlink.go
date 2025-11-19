package controller

import (
	"roomres/model"
)

func (m *AgentController) GeneratePaymentLink(request *model.PaymentLinkRequest) *JsonResponse {

	return &JsonResponse{
		Body:  m.AgentAction.GeneratePaymentLink(request),
		Error: nil,
	}
}
