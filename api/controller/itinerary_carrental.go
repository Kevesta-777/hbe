package controller

import (
	"net/http"
	rrmodel "roomres/model"
	"roomres/repository"
)

func (m *ItineraryController) CreateCarRentalItinerary() error {

	request := &rrmodel.CarRentalItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	request.UseTemplate = request.BookingRequest.UseTemplate
	response := m.Controller.CreateCarRentalItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) CreateItineraryCarRentalHold() error {

	request := &rrmodel.CarRentalHoldRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateItineraryCarRentalHold(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) AddCarRentalBookingToItinerary() error {

	request := &rrmodel.CarRentalItineraryRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	request.UseTemplate = request.BookingRequest.UseTemplate
	response := m.Controller.AddCarRentalBookingToItinerary(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response)
	}
}

func (m *ItineraryController) CancelCarRental() error {

	request := &repository.ItineraryBookingRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CancelItineraryBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) DeleteCarRental() error {

	request := &repository.ItineraryBookingRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.DeleteItineraryBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
