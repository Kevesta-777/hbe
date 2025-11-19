package controller

import (
	"net/http"
	"roomres/bokun"
	rrcontroller "roomres/controller"
	"roomres/model"
	"roomres/rrcontext"
	"strconv"

	"github.com/labstack/echo"
)

type MultiTourController struct {
	Context    echo.Context
	Controller *rrcontroller.MultiTourController
}

func NewMultiTourController(context echo.Context, rrContext *rrcontext.Context) *MultiTourController {
	return &MultiTourController{
		Context:    context,
		Controller: rrcontroller.NewMultiTourController(rrContext),
	}
}

func (m *MultiTourController) SearchMultiTour() error {

	request := []*bokun.ActivityQuery{}
	if err := m.Context.Bind(&request); err != nil {
		return err
	}

	response := m.Controller.SearchMultiTour(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *MultiTourController) GetTopRecommended() error {

	request := bokun.ActivityTopRecommendedRequest{}
	if err := m.Context.Bind(&request); err != nil {
		return err
	}

	response := m.Controller.GetTopRecommended(&request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *MultiTourController) GetDetail() error {
	request := &model.MultiTourDetailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return m.Context.JSON(http.StatusInternalServerError, err.Error())
	}

	response := m.Controller.GetDetail(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *MultiTourController) GetPrice() error {
	request := &model.MultiTourPriceRequest{}
	if err := m.Context.Bind(request); err != nil {
		return m.Context.JSON(http.StatusInternalServerError, err.Error())
	}

	response := m.Controller.GetPrice(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *MultiTourController) GetAvailabilities() error {
	request := &bokun.AvailabilitiesQuery{}
	if err := m.Context.Bind(&request); err != nil {
		return err
	}

	response := m.Controller.GetAvailabilities(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *MultiTourController) PrepareBooking() error {
	request := []*bokun.ActivityBookingRequest{}
	if err := m.Context.Bind(&request); err != nil {
		return err
	}

	response := m.Controller.PrepareBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *MultiTourController) GetCartDetail() error {
	request := &model.MultiTourCartDetailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return m.Context.JSON(http.StatusInternalServerError, err.Error())
	}

	response := m.Controller.GetCartDetail(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *MultiTourController) GetDestinations() error {
	response := m.Controller.GetDestinations()

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *MultiTourController) ReserveAndPayBooking() error {
	request := &bokun.ReservePayConfirmBookingRequest{}
	if err := m.Context.Bind(&request); err != nil {
		return err
	}

	response := m.Controller.ReserveAndPayBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *MultiTourController) ConfirmBooking() error {
	request := &bokun.ConfirmBookingRequest{}
	if err := m.Context.Bind(&request); err != nil {
		return err
	}

	response := m.Controller.ConfirmBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *MultiTourController) PickupPlaces() error {
	activityIdStr := m.Context.Param("id")
	activityId, _ := strconv.Atoi(activityIdStr)
	response := m.Controller.PickupPlaces(activityId)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *MultiTourController) GetCart() error {
	id := m.Context.Param("id")
	response := m.Controller.GetCart(id)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *MultiTourController) CartAddActivity() error {
	request := &bokun.CartAddActivityRequest{}
	if err := m.Context.Bind(&request); err != nil {
		return err
	}

	response := m.Controller.CartAddActivity(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *MultiTourController) GetCheckoutOptions() error {
	sessionId := m.Context.Param("sessionId")
	response := m.Controller.GetCheckoutOptions(sessionId)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *MultiTourController) GetBookingStatus() error {
	id := m.Context.Param("id")
	response := m.Controller.GetBookingStatus(id)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
