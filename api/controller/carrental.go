package controller

import (
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/model"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type CarRentalController struct {
	Context    echo.Context
	Controller *rrcontroller.CarRentalController
}

func NewCarRentalController(context echo.Context, rrContext *rrcontext.Context) *CarRentalController {
	return &CarRentalController{
		Context:    context,
		Controller: rrcontroller.NewCarRentalController(rrContext),
	}
}

func (m *CarRentalController) SearchCarRental() error {

	request := &model.CarRentalSearchRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SearchCarRental(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *CarRentalController) RateRule() error {

	request := &model.CarRentalRateRuleRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.RateRule(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

// func (m *CarRentalController) GetDetail() error {

// 	request := &model.CarRentalDetailRequest{}
// 	if err := m.Context.Bind(request); err != nil {
// 		return err
// 	}

// 	response := m.Controller.GetDetail(request)

// 	if response.Error == nil {
// 		return m.Context.JSON(http.StatusOK, response.Body)
// 	} else {
// 		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
// 	}
// }

/*
func (m *CarRentalController) MakeBooking() error {

	request := &model.CarRentalBookingRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.MakeBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

*/

func (m *CarRentalController) SearchDestinations() error {

	request := &model.CarRentalLocationSearchRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SearchCarRentalLocation(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *CarRentalController) GetLocation() error {

	request := &model.CarRentalGetLocationRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetCarRentalLocation(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

// func (m *CarRentalController) SearchNames() error {

// 	request := &carrentalModel.CarRentalSearchIndexRequest{}
// 	if err := m.Context.Bind(request); err != nil {
// 		return err
// 	}

// 	response := m.Controller.SearchCarRentalNames(request)

// 	if response.Error == nil {
// 		return m.Context.JSON(http.StatusOK, response.Body)
// 	} else {
// 		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
// 	}
// }
