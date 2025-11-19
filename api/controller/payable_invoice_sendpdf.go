package controller

import (
	"net/http"
	"roomres/model"
)

func (m *PayableInvoiceGroupController) SendPdfInvoice() error {

	request := &model.AgencySendPdfInvoice{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.SendPdfInvoice(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
