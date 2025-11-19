package controller

import (
	"net/http"
	"roomres/model/loyalty"
)

func (m *AdminLoyaltyController) ListLoyaltyEarning() error {

	request := &loyalty.LoyaltyReportSearch{}

	if err := m.Context.Bind(request); err != nil {

		return err
	}

	response := m.Controller.ListLoyaltyEarning(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AdminLoyaltyController) CreateLoyaltyEarning() error {
	request := &loyalty.LoyaltyEarning{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.CreateLoyaltyEarning(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *AdminLoyaltyController) UpdateLoyaltyEarning() error {
	request := &loyalty.LoyaltyEarning{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateLoyaltyEarning(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
