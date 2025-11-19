package controller

import (
	"net/http"
	"roomres/model"

	rrcontroller "roomres/controller"

	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type GstController struct {
	Context    echo.Context
	Controller *rrcontroller.GstController
}

func NewGstController(context echo.Context, rrContext *rrcontext.Context) *GstController {
	return &GstController{
		Context:    context,
		Controller: rrcontroller.NewGstController(rrContext),
	}
}

func (m *GstController) GenerateGstMessageByProviderAndHotel() error {

	request := &model.GstRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GenerateGstMessageByProviderAndHotel(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}


func (m *GstController) GenerateGstMessageByBooking() error {

	request := &model.GstBookingRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GenerateGstMessageByBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
