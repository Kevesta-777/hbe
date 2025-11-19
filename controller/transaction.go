package controller

import (
	"fmt"
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type TransactionController struct {
	Context         *rrcontext.Context
	UserTransactionAction *action.UserTransactionAction
}

func NewTransactionController(context *rrcontext.Context) *TransactionController {
	return &TransactionController{
		Context:         context,
		UserTransactionAction: action.NewUserTransactionAction(context),
	}
}


func(m *TransactionController) ChargeSingleBooking(request *model.UserTransactionBookingRequest) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id || request.UserId != m.Context.User.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	fmt.Printf("ChargeSingleBooking:  %v", *request)


	return &JsonResponse{
		Body:  m.UserTransactionAction.ChargeSingleBooking(request),
		Error: nil,
	}
}


func(m *TransactionController) ActivateTransaction(request *model.UserTransactionResponse) *JsonResponse {

	if request.AgencyId != m.Context.Agency.Id || request.UserId != m.Context.User.Id {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

	fmt.Printf("ActivateTransaction:  %v", *request)

	return &JsonResponse{
		Body:  m.UserTransactionAction.ActivateTransactions(request),
		Error: nil,
	}
}


func (m *TransactionController) Refund(request *model.UserTransactionRefundRequest) *JsonResponse {

	return &JsonResponse{
		Body:  m.UserTransactionAction.Refund(request),
		Error: nil,
	}
}