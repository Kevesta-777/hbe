package controller

import (
	"roomres/action"
	"roomres/action/email"
	"roomres/rrcontext"
)

type TestController struct {
	Context     *rrcontext.Context
	EmailAction *email.EmailAction
	TestAction  *action.TestAction
}

func NewTestController(context *rrcontext.Context) *TestController {
	return &TestController{
		Context:     context,
		EmailAction: email.NewEmailAction(context),
		TestAction:  action.NewTestAction(context),
	}
}

func (m *TestController) Test() *JsonResponse {

	m.TestAction.Test()

	return &JsonResponse{
		Body: "test ok",
	}
}

func (m *TestController) TestEmail() *JsonResponse {
	m.EmailAction.SendAgentConfirmation(71479, 178, 0) // 59
	return &JsonResponse{
		Body: "test ok",
	}
}

// func (m *TestController) TestTransferEmail() *JsonResponse {
// 	m.EmailAction.SendTransferConfirmation(72458)
// 	return &JsonResponse{
// 		Body: "test ok",
// 	}
// }

func (m *TestController) TestTransferEmail() *JsonResponse {
	m.EmailAction.SendTransCancelationRequest(72450)
	return &JsonResponse{
		Body: "test ok",
	}
}

// func (m *TestController) TestTransferEmail() *JsonResponse {
// 	m.EmailAction.SendTransferBookingHoldConfirmation(72808)
// 	return &JsonResponse{
// 		Body: "test ok",
// 	}
// }
