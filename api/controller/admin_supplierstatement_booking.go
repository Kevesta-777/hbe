package controller

import (
	"net/http"

	rrcontroller "roomres/controller"
	rrmodel "roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type SupplierStatementBookingController struct {
	Context    echo.Context
	Controller *rrcontroller.SupplierStatementBookingController
}

func NewSupplierStatementBookingController(context echo.Context, rrContext *rrcontext.Context) *SupplierStatementBookingController {
	return &SupplierStatementBookingController{
		Context:    context,
		Controller: rrcontroller.NewSupplierStatementBookingController(rrContext),
	}
}

func (m *SupplierStatementBookingController) GetSupplierStatementBookings() error {
	searchItem := &rrmodel.SupplierStatementBookingSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	response := m.Controller.GetSupplierStatementBookings(searchItem)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *SupplierStatementBookingController) GetSupplierStatementBooking() error {
	request := &rrmodel.SupplierStatementBooking{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetSupplierStatementBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *SupplierStatementBookingController) CreateSupplierStatementBooking() error {
	request := &rrmodel.SupplierStatementBooking{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateSupplierStatementBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *SupplierStatementBookingController) UpdateSupplierStatementBooking() error {
	request := &rrmodel.SupplierStatementBooking{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateSupplierStatementBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *SupplierStatementBookingController) DeleteSupplierStatementBooking() error {
	request := &rrmodel.SupplierStatementBooking{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.DeleteSupplierStatementBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
