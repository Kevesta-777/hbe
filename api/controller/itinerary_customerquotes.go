package controller

import (
	"net/http"
	rrmodel "roomres/model"
)

func (m *ItineraryController) FetchCustomerQuotes() error {

	request := &rrmodel.RequestItineraryCustomerQuotes{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetCustomerQuotes(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *ItineraryController) ChangeQuota() error {

	request := &rrmodel.RequestUpdateQuota{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.ChangeQuota(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
