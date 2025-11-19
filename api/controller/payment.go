package controller

import (
	"net/http"
	"roomres/model"

	rrcontroller "roomres/controller"

	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type PaymentController struct {
	Context    echo.Context
	Controller *rrcontroller.PaymentController
}

func NewPaymentController(context echo.Context, rrContext *rrcontext.Context) *PaymentController {
	return &PaymentController{
		Context:    context,
		Controller: rrcontroller.NewPaymentController(rrContext),
	}
}

func (m *PaymentController) GetPaymentMethods() error {

	request := &model.PaymentMethodRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetPaymentMethods(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}