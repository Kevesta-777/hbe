package controller

import (
	"net/http"
	rrcontroller "roomres/controller"
	rrmodel "roomres/model"

	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type StripeController struct {
	Context    echo.Context
	Controller *rrcontroller.StripeController
}

func NewStripeController(context echo.Context, rrContext *rrcontext.Context) *StripeController {
	return &StripeController{
		Context:    context,
		Controller: rrcontroller.NewStripeController(rrContext),
	}
}

func (m *StripeController) CreateStripeIndent() error {
	request := &rrmodel.StripePaymentRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateStripeIndent(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *StripeController) CreateStripeIndentPublic() error {
	request := &rrmodel.StripePaymentRequestPublic{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateStripeIndentPublic(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
