package controller

import (
	"net/http"
	"roomres/model"
)

func (m *ItineraryController) ItineraryCreateAndConfirm() error {

	request := &model.ItineraryCreateAndConfirmRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ItineraryCreateAndConfirm(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
