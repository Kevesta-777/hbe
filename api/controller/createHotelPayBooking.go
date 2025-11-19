package controller

import (
	"net/http"
	"roomres/model"
)

func (m *ItineraryController) CreateHotelPayBooking() error {

	request := &model.HotelPayBookingRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateHotelPayBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
