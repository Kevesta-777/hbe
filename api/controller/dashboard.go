package controller

import (
	"net/http"

	"roomres/model"
)

func (m *DashboardController) GetContentBlock() error {

	request := &model.ContentBlockRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetContentBlock(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
