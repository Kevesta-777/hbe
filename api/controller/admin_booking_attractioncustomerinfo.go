package controller

import (
	"net/http"

	"roomres/model"

	"github.com/labstack/echo"
)

func (m *AdminBookingController) UpdateAttractionCustomerInfo() error {

	request := &model.AttractionCustomerInfoUpdateRequest{}

	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateAttractionCustomerInfo(request)

	if response == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Bookings do not match with SupplierBooking.")
	}

	return m.Context.JSON(http.StatusOK, response.Body)
}
