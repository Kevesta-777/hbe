package controller

import (
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/model"
	"roomres/rrcontext"
	"strconv"

	"github.com/labstack/echo"
)

type DsHotelController struct {
	Context    echo.Context
	Controller *rrcontroller.DsHotelController
}

func NewDsHotelController(context echo.Context, rrContext *rrcontext.Context) *DsHotelController {
	return &DsHotelController{
		Context:    context,
		Controller: rrcontroller.NewDsHotelController(rrContext),
	}
}

func (m *DsHotelController) GetRooms() error {

	request := &model.DsRoomsRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	return m.Context.JSON(http.StatusOK, m.Controller.GetRooms(request.HotelId))

}

func (m *DsHotelController) GetBookings() error {

	return m.Context.JSON(http.StatusOK, m.Controller.GetBookings())

}

func (m *DsHotelController) UpdateHcn() error {

	request := &model.UpdatHcnRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	return m.Context.JSON(http.StatusOK, m.Controller.UpdateHcn(request))
}

func (m *DsHotelController) BatchUpdate() error {

	request := &model.DsAvailabilityBatchUpdateRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	return m.Context.JSON(http.StatusOK, m.Controller.BatchUpdate(request))

}

func (m *DsHotelController) GetDsHotels() error {

	request := &model.DsHotelsSearchRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	return m.Context.JSON(http.StatusOK, m.Controller.GetDsHotels(request.SearchWord))

}

func (m *DsHotelController) GetDsHotel() error {

	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		return err
	}
	return m.Context.JSON(http.StatusOK, m.Controller.GetDsHotel(id))

}

func (m *DsHotelController) CreateUpdateRoom() error {

	request := &model.DsRoomRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	return m.Context.JSON(http.StatusOK, m.Controller.CreateRoom(request))

}

func (m *DsHotelController) GetRoomDetail() error {

	request := &model.DsRoomDetailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	return m.Context.JSON(http.StatusOK, m.Controller.GetRoomDetail(request))

}

func (m *DsHotelController) GetMonthList() error {

	return m.Context.JSON(http.StatusOK, m.Controller.GetMonthList())

}

func (m *DsHotelController) ExportDsExcel() error {

	request := &model.DsRoomDetailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	content, _ := m.Controller.ExportDsExcel(request)
	return m.Context.JSONBlob(http.StatusOK, content)

}
func (m *DsHotelController) ExportConfirmedBookings() error {

	request := &model.DsRoomDetailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	content, _ := m.Controller.ExportConfirmedBookings(request)
	return m.Context.JSONBlob(http.StatusOK, content)

}

func (m *DsHotelController) UpdateRate() error {

	request := &model.DsRateUpdateRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	return m.Context.JSON(http.StatusOK, m.Controller.UpdateRate(request))

}
