package controller

import (
	"roomres/action"
	"roomres/action/auth"
	"roomres/model"
	"roomres/rrcontext"
)

type RefundController struct {
	Context               *rrcontext.Context
	RefundAction          *action.RefundAction
	PaymentAction         *action.PaymentAction
	BookingAction         *action.BookingAction
	AuthAction            *auth.AuthAction
	UserTransactionAction *action.UserTransactionAction
}

func NewRefundController(context *rrcontext.Context) *RefundController {
	return &RefundController{
		Context:       context,
		RefundAction:  action.NewRefundAction(context),
		BookingAction: action.NewBookingAction(context),
		PaymentAction: action.NewPaymentAction(context),
	}
}

func (m *RefundController) GetPageList(searchRequest *model.RefundSearch) *JsonResponse {

	refundPage := m.RefundAction.GetRefundPage(searchRequest)

	return &JsonResponse{
		Body: refundPage,
	}
}

func (m *RefundController) GetRefundsByBookingId(id int) *JsonResponse {

	refundPage := m.RefundAction.GetRefundsByBookingId(id)

	return &JsonResponse{
		Body: refundPage,
	}
}

func (m *RefundController) GetRefundById(id int64) *JsonResponse {

	refundPage := m.RefundAction.GetRefundById(id)

	return &JsonResponse{
		Body: refundPage,
	}
}

func (m *RefundController) RefundExecute(id int64, amount float32) *JsonResponse {

	//res := m.PaymentAction.StripeOrEnettRefundExecute(id, amount)
	res := m.RefundAction.ExecuteRefund(id, amount)

	if res != nil {
		return &JsonResponse{
			Body: res,
		}
	} else {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Refund is failed!"},
		}
	}

}

func (m *RefundController) CreateOrUpdate(pureRefund *model.PureRefund) *JsonResponse {

	refund := m.RefundAction.CreateOrUpdate(pureRefund)

	return &JsonResponse{
		Body: refund,
	}
}
func (m *RefundController) ToManualRefund(id int) *JsonResponse {

	pureRefund := m.RefundAction.ToManualRefund(id)

	return &JsonResponse{
		Body: pureRefund,
	}
}
