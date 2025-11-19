package controller

import (
	"fmt"
	"net/http"
	rrcontroller "roomres/controller"
	rrmodel "roomres/model"
	"roomres/rrcontext"
	"strconv"

	"github.com/labstack/echo"
)

type RefundController struct {
	Context    echo.Context
	Controller *rrcontroller.RefundController
}

func NewRefundController(context echo.Context, rrContext *rrcontext.Context) *RefundController {
	return &RefundController{
		Context:    context,
		Controller: rrcontroller.NewRefundController(rrContext),
	}
}
func (m *RefundController) GetList() error {
	request := &rrmodel.RefundSearch{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}
	response := m.Controller.GetPageList(request)
	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}

}

func (m *RefundController) GetRefundsByBookingId() error {

	fmt.Printf("\n\nget refund.... getRefunds.....\n\n")
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		return err
	}
	fmt.Printf("arrived error for getRefunds.....%d ", id)
	response := m.Controller.GetRefundsByBookingId(id)
	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}

}

func (m *RefundController) GetRefundById() error {

	fmt.Printf("\n\nget refund.... getRefunds.....\n\n")
	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		return err
	}
	fmt.Printf("arrived error for getRefunds.....%d ", id)
	response := m.Controller.GetRefundById(int64(id))
	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}

}

func (m *RefundController) RefundExecute() error {

	id, err := strconv.Atoi(m.Context.Param("id"))
	amount, amErr := strconv.ParseFloat(m.Context.Param("amount"), 32)
	if amErr != nil {
		return err
	}
	response := m.Controller.RefundExecute(int64(id), float32(amount))
	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}

}

func (m *RefundController) CreateOrUpdate() error {

	pureRefund := &rrmodel.PureRefund{}
	if err := m.Context.Bind(pureRefund); err != nil {
		return err
	}
	response := m.Controller.CreateOrUpdate(pureRefund)
	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}

}

func (m *RefundController) ToManualRefund() error {

	id, err := strconv.Atoi(m.Context.Param("id"))
	if err != nil {
		return err
	}
	response := m.Controller.ToManualRefund(id)
	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}

}
