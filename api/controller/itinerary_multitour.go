package controller

import (
	"net/http"
	rrmodel "roomres/model"
)

func (m *ItineraryController) CreateMultiTourItinerary() error {

	request := &rrmodel.MultiTourItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {
		return m.Context.JSON(http.StatusInternalServerError, err.Error())
	}

	request.UseTemplate = request.BookingRequest.UseTemplate
	response := m.Controller.CreateMultiTourItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) AddMultiTourBookingToItinerary() error {

	request := &rrmodel.MultiTourItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {
		return m.Context.JSON(http.StatusInternalServerError, err.Error())
	}
	request.UseTemplate = request.BookingRequest.UseTemplate
	response := m.Controller.AddMultiTourBookingToItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response)
	}
}

func (m *ItineraryController) CreateItineraryMultiTourHold() error {

	request := &rrmodel.MultiTourHoldRequest{}
	if err := m.Context.Bind(request); err != nil {
		return m.Context.JSON(http.StatusInternalServerError, err.Error())
	}

	response := m.Controller.CreateItineraryMultiTourHold(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

// func (m *ItineraryController) CancelMultiTour() error {

// 	request := &repository.ItineraryBookingRequest{}
// 	if err := m.Context.Bind(request); err != nil {
// 		return m.Context.JSON(http.StatusInternalServerError, err.Error())
// 	}

// 	response := m.Controller.CancelMultiTour(request)

// 	if response.Error == nil {
// 		return m.Context.JSON(http.StatusOK, response.Body)
// 	} else {
// 		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
// 	}
// }

// func (m *ItineraryController) DeleteMultiTour() error {

// 	request := &repository.ItineraryBookingRequest{}
// 	if err := m.Context.Bind(request); err != nil {
// 		return m.Context.JSON(http.StatusInternalServerError, err.Error())
// 	}

// 	response := m.Controller.DeleteMultiTour(request)

// 	if response.Error == nil {
// 		return m.Context.JSON(http.StatusOK, response.Body)
// 	} else {
// 		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
// 	}
// }
