package controller

import (
	"fmt"
	"net/http"
	"strconv"

	rrcontroller "roomres/controller"
	"roomres/model"

	"roomres/rrcontext"

	"github.com/labstack/echo"
)

const (
	MaxNumberOfRoooms int = 8
)

type HotelDetailController struct {
	Context               echo.Context
	HotelDetailController *rrcontroller.HotelDetailController
}

func NewHotelDetailController(context echo.Context, rrContext *rrcontext.Context) *HotelDetailController {
	return &HotelDetailController{
		Context:               context,
		HotelDetailController: rrcontroller.NewHotelDetailController(rrContext),
	}
}

func (m *HotelDetailController) GetCountryList() error {

	// request := &model.SearchRequest{}
	// if err := m.Context.Bind(request); err != nil {
	// 	return err
	// }

	return m.Context.JSON(http.StatusOK, m.HotelDetailController.GetCountryList())
}

func (m *HotelDetailController) GetPaymentMethods() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		return err
	}

	// request := &model.SearchRequest{}
	return m.Context.JSON(http.StatusOK, m.HotelDetailController.GetPaymentMethods(id))
}

func (m *HotelDetailController) GetCreditLimitInfo() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	fmt.Println("id---->", id)
	if err != nil {
		return err
	}

	// request := &model.SearchRequest{}
	return m.Context.JSON(http.StatusOK, m.HotelDetailController.GetCreditLimitInfo(id))
}

func (m *HotelDetailController) GetUserSetting() error {
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		return err
	}

	// request := &model.SearchRequest{}
	return m.Context.JSON(http.StatusOK, m.HotelDetailController.GetUserSetting(id))
}
func (m *HotelDetailController) GetHotelDetail() error {
	request := &model.HotelDetailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	return m.Context.JSON(http.StatusOK, m.HotelDetailController.GetHotelDetail(request))
}
func (m *HotelDetailController) GetHotelDetailForBooking() error {
	request := &model.HotelDetailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	return m.Context.JSON(http.StatusOK, m.HotelDetailController.GetHotelDetailForBooking(request))
}
func (m *HotelDetailController) GetInventory() error {
	request := &model.HotelDetailRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	return m.Context.JSON(http.StatusOK, m.HotelDetailController.GetInventory(request))
}

func (m *HotelDetailController) GetRoomCxlPolicy() error {
	request := &model.RoomCxlPolicyRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	return m.Context.JSON(http.StatusOK, m.HotelDetailController.GetRoomCxlPolicy(request).Body)
}
