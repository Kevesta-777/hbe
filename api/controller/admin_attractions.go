package controller

import (
	"net/http"

	. "roomres/api/model"

	"github.com/labstack/echo"
)

func (m *AdminBookingController) GetAttractions() error {
	bookings := []*Booking{}
	searchItem := &BookingAllSearch{}
	searchItem.Offset = 0
	searchItem.Limit = 10

	if err := m.Context.Bind(searchItem); err != nil {
		return err
	}

	bookings, totalCount, err := m.BookingAction.GetBookingsAll(searchItem)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Bookings do not exist.")
	}

	return m.Context.JSON(http.StatusOK, &BookingPage{
		Total:       totalCount,
		Offset:      searchItem.Offset,
		PageSize:    searchItem.Limit,
		BookingList: bookings,
	})
}
