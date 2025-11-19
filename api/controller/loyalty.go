package controller

import (
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/model"
	"roomres/model/loyalty"
	"roomres/rrcontext"

	"github.com/labstack/echo"
)

type LoyaltyController struct {
	Context    echo.Context
	Controller *rrcontroller.LoyaltyController
}

func NewLoyaltyController(context echo.Context, rrContext *rrcontext.Context) *LoyaltyController {
	return &LoyaltyController{
		Context:    context,
		Controller: rrcontroller.NewLoyaltyController(rrContext),
	}
}

func (m *LoyaltyController) GetUserLoyaltyInfo() error {

	request := &model.LoyaltyInfoRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.GetUserLoyaltyInfo(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *LoyaltyController) GetHotelLoyaltyInfo() error {

	//fmt.Println("0>>>>>> ttttt \n")

	request := &model.LoyaltyHotelRequest{}
	if err := m.Context.Bind(request); err != nil {

		//fmt.Printf("0>>>>>> %s \n", err.Error())

		return err
	}

	//fmt.Printf("0>>>>>> %v \n", *request)

	response := m.Controller.GetHotelLoyaltyInfo(request)
	//fmt.Printf("01>>>>>> %v \n", *response)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *LoyaltyController) GetLoyaltyDashboard() error {

	//fmt.Println("0>>>>>> ttttt \n")

	request := &loyalty.DashboardRequest{}
	if err := m.Context.Bind(request); err != nil {

		//fmt.Printf("0>>>>>> %s \n", err.Error())

		return err
	}

	//fmt.Printf("0>>>>>> %v \n", *request)

	response := m.Controller.GetLoyaltyDashboard(request)
	//fmt.Printf("01>>>>>> %v \n", *response)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *LoyaltyController) GetLoyaltyDashboardByLimit() error {

	request := &loyalty.DashboardRequestByLimit{}
	if err := m.Context.Bind(request); err != nil {

		return err
	}

	response := m.Controller.GetLoyaltyDashboardByLimit(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *LoyaltyController) PreserveBookingScope() error {

	//fmt.Println("0>>>>>> ttttt \n")

	request := &model.SingleBookingScopeRequest{}
	if err := m.Context.Bind(request); err != nil {

		//fmt.Printf("0>>>>>> %s \n", err.Error())

		return err
	}

	//fmt.Printf("0>>>>>> %v \n", *request)

	response := m.Controller.PreserveBookingScope(request)
	//fmt.Printf("01>>>>>> %v \n", *response)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
