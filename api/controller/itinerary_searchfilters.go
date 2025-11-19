package controller

import (
	"net/http"
	rrmodel "roomres/model"
)

func (m *ItineraryController) SearchFilters() error {

	request := &rrmodel.FilterRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SearchFilters(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
