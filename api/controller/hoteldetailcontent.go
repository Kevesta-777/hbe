package controller

import (
	"net/http"

	"roomres/model"
)

func (m *HotelDetailController) GetHotelDetailContent() error {
	request := &model.HotelDetailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	return m.Context.JSON(http.StatusOK, m.HotelDetailController.GetHotelDetailContent(request))
}

func (m *HotelDetailController) GetHotelDetailRooms() error {
	request := &model.HotelDetailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	return m.Context.JSON(http.StatusOK, m.HotelDetailController.GetHotelDetailRooms(request))
}
