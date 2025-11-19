package controller

import (
	"net/http"

	rrcontroller "roomres/controller"
	rrmodel "roomres/model/unicaapi"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type VerificationBookingController struct {
	Context    echo.Context
	Controller *rrcontroller.VerificationBookingController
}

func NewVerificationBookingController(context echo.Context, rrContext *rrcontext.Context) *VerificationBookingController {
	return &VerificationBookingController{
		Context:    context,
		Controller: rrcontroller.NewVerificationBookingController(rrContext),
	}
}

func (m *VerificationBookingController) GetVerificationBookings() error {
	searchItem := &rrmodel.VerificationBookingSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	response := m.Controller.GetVerificationBookings(searchItem)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *VerificationBookingController) GetVerificationBooking() error {
	request := &rrmodel.VerifiedBooking{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetVerificationBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *VerificationBookingController) CreateVerificationBooking() error {
	request := &rrmodel.VerifiedBooking{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateVerificationBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *VerificationBookingController) UpdateVerificationBooking() error {
	request := &rrmodel.VerifiedBooking{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateVerificationBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
