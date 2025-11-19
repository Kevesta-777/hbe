package controller

import (
	"fmt"
	"github.com/labstack/echo"
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/model"
	"roomres/rrcontext"
)

type TransactionController struct {
	Context    echo.Context
	Controller *rrcontroller.TransactionController
}

func NewTransactionController(context echo.Context, rrContext *rrcontext.Context) *TransactionController {
	return &TransactionController{
		Context:    context,
		Controller: rrcontroller.NewTransactionController(rrContext),
	}
}


func (m *TransactionController) ChargeSingleBooking() error {

	//fmt.Printf("TESTETS \n")

	request := &model.UserTransactionBookingRequest{}
	if err := m.Context.Bind(request); err != nil {

		//fmt.Printf("error %s", err.Error())

		return err
	}


	//fmt.Printf("RRR111 %v \n", *request)

	response := m.Controller.ChargeSingleBooking(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}


func (m *TransactionController) ActivateTransaction() error {

	//fmt.Printf("TESTETS \n")

	request := &model.UserTransactionResponse{}
	if err := m.Context.Bind(request); err != nil {

		//fmt.Printf("error %s", err.Error())

		return err
	}


	//fmt.Printf("RRR111 %v \n", *request)

	response := m.Controller.ActivateTransaction(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}


func (m *TransactionController) Refund() error {

	fmt.Printf("Refund Test \n")

	request := &model.UserTransactionRefundRequest{}
	if err := m.Context.Bind(request); err != nil {

		fmt.Printf("error %s", err.Error())

		return err
	}

	fmt.Printf("Refund  Request Test %v \n", *request)

	response := m.Controller.Refund(request)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
