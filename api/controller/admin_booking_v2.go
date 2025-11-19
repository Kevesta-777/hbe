package controller

import (
	"net/http"
	"roomres/model"
	"strconv"

	"github.com/labstack/echo"
)

func (m *AdminBookingController) UpdateBookingV2() error {

	request := &model.BookingUpdateRequest{}

	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateBooking(request)

	if response == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Bookings do not match with SupplierBooking.")
	}

	var err error

	response.Body.(*model.BookingUpdateResponse).Booking, err = m.BookingAction.GetBooking(request.BookingId)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "could not load booking by id.")
	}

	return m.Context.JSON(http.StatusOK, response.Body)
}

func (m *AdminBookingController) UpdateHcnSentAt() error {

	request := &model.BookingUpdateHcnSentAtRequest{}

	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateHcnSentAt(request)

	if response == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Booking hcn sent at update fail!")
	}

	return m.Context.JSON(http.StatusOK, response.Body)
}

func (m *AdminBookingController) UpdatePayDateAndType() error {

	request := &model.UpdatePayDateAndTypeRequest{}

	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdatePayDateAndType(request)

	if response == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Booking hcn sent at update fail!")
	}

	return m.Context.JSON(http.StatusOK, response.Body)
}

func (m *AdminBookingController) GetPayLaterBookings() error {

	request := &model.GetPayLaterBookingsRequest{}

	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetPayLaterBookings(request)

	if response == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Booking hcn sent at update fail!")
	}

	return m.Context.JSON(http.StatusOK, response.Body)
}

func (m *AdminBookingController) UpdateBookingRoomDetails() error {

	request := &model.BookingUpdateRoomDetailsRequest{}

	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.UpdateBookingRoomDetails(request)

	if response == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Bookings do not match with SupplierBooking.")
	}

	var err error

	response.Body.(*model.BookingUpdateRoomDetailsResponse).Booking, err = m.BookingAction.GetBooking(request.BookingId)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "could not load booking by id.")
	}

	return m.Context.JSON(http.StatusOK, response.Body)
}

func (m *AdminBookingController) DeleteBookingRoom() error {

	roomId, err := strconv.Atoi(m.Context.Param("roomId"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Room Id must be int")
	}

	request := &model.BookingUpdateRoomDetailsRequest{}

	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.DeleteBookingRoom(roomId, request)

	if response == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Bookings do not match with SupplierBooking.")
	}

	response.Body.(*model.BookingUpdateRoomDetailsResponse).Booking, err = m.BookingAction.GetBooking(request.BookingId)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "could not load booking by id.")
	}

	return m.Context.JSON(http.StatusOK, response.Body)
}

func (m *AdminBookingController) AddBookingNote() error {

	request := &model.BookingAddNoteRequest{}

	if err := m.Context.Bind(request); err != nil {
		return err
	}

	var response = m.Controller.AddBookingNote(request)

	if response == nil {
		return echo.NewHTTPError(http.StatusNotFound, "failed to add note")
	}

	var err error

	response.Body.(*model.BookingAddNoteResponse).Booking, err = m.BookingAction.GetBooking(request.BookingId)

	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "could not load booking by id.")
	}

	return m.Context.JSON(http.StatusOK, response.Body)
}
