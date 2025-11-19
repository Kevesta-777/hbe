package controller

import (
	"net/http"
	rrmodel "roomres/model"
)

func (m *ItineraryController) UpdateGuestTotalPrice() error {

	request := &rrmodel.RequestItineraryUpdateGuestTotalPrice{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateGuestTotalPrice(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
