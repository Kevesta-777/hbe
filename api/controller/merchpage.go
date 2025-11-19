package controller

import (
	"fmt"
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/model"
	"roomres/rrcontext"
	"strconv"

	"github.com/labstack/echo"
)

type MerchpageController struct {
	Context    echo.Context
	Controller *rrcontroller.MerchpageController
}

func NewMerchpageController(context echo.Context, rrContext *rrcontext.Context) *MerchpageController {
	return &MerchpageController{
		Context:    context,
		Controller: rrcontroller.NewMerchpageController(rrContext),
	}
}

// func (m *MerchpageController) GetMerchpageById() error {

// 	id, err := strconv.Atoi(m.Context.Param("id"))
// 	if err != nil {
// 		return err
// 	}
// 	response := m.Controller.GetMerchpageById(id)
// 	if response.Error == nil {
// 		return m.Context.JSON(http.StatusOK, response.Body)
// 	} else {
// 		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
// 	}

// }

func (m *MerchpageController) GetMerchpage() error {

	request := &model.MerchPageRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	return m.Context.JSON(http.StatusOK, m.Controller.GetMerchpage(request))

}

func (m *MerchpageController) GetMerchpageList() error {

	request := &model.MerchPageRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	return m.Context.JSON(http.StatusOK, m.Controller.GetMerchpageList())

}

func (m *MerchpageController) GetMerchpageByGuid() error {

	id := m.Context.Param("id")
	// if err != nil {
	// 	return err
	// }
	request := &model.MerchPageRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	return m.Context.JSON(http.StatusOK, m.Controller.GetMerchpageByGuid(id))

}

func (m *MerchpageController) GetMerchpageById() error {

	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		return err
	}
	request := &model.MerchPageRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	return m.Context.JSON(http.StatusOK, m.Controller.GetMerchpageById(id))

}

func (m *MerchpageController) CreateMerchpage() error {

	request := &model.NewMerchPageRequest{}
	if err := m.Context.Bind(request); err != nil {
		fmt.Println("error shows-", err)
		return err
	}
	return m.Context.JSON(http.StatusOK, m.Controller.CreateMerchpage(request))

}

func (m *MerchpageController) DeleteMerchpage() error {

	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		echo.NewHTTPError(http.StatusBadRequest, "Merchpage Id must be int")
	}

	return m.Context.JSON(http.StatusOK, m.Controller.DeleteMerchpage(id))

}

func (m *MerchpageController) SearchMerchHotels() error {

	request := &model.SearchMerchHotelsRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	return m.Context.JSON(http.StatusOK, m.Controller.SearchMerchHotels(request))

}

func (m *MerchpageController) SearchMerchHotelsWithAddress() error {

	request := &model.SearchMerchHotelsRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	return m.Context.JSON(http.StatusOK, m.Controller.SearchMerchHotelsWithAddress(request))

}

func (m *MerchpageController) SearchAttractions() error {

	request := &model.SearchAttractionsRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	return m.Context.JSON(http.StatusOK, m.Controller.SearchAttractions(request))

}
