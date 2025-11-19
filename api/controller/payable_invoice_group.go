package controller

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	rrcontroller "roomres/controller"
	"roomres/model"
	"roomres/rrcontext"
	"roomres/utils"
	"strconv"
	"time"

	"github.com/labstack/echo"
)

type PayableInvoiceGroupController struct {
	Context    echo.Context
	Controller *rrcontroller.PayableInvoiceGroupController
}

func NewPayableInvoiceGroupController(context echo.Context, rrContext *rrcontext.Context) *PayableInvoiceGroupController {
	return &PayableInvoiceGroupController{
		Context:    context,
		Controller: rrcontroller.NewPayableInvoiceGroupController(rrContext),
	}
}

func (m *PayableInvoiceGroupController) List() error {

	// request := &model.PaymentMethodRequest{}
	// if err := m.Context.Bind(request); err != nil {
	// 	return err
	// }
	paid := m.Context.QueryParam("paid")
	paidRes := false
	if paid == "yes" {
		paidRes = true
	}
	response := m.Controller.List(paidRes)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *PayableInvoiceGroupController) ReportByGroupId() error {

	groupId := m.Context.QueryParam("groupId")
	parsedGroupId, _ := strconv.ParseInt(groupId, 10, 64)

	payableInvoiceGroup := m.Controller.Context.RepositoryFactory.CreatePayableInvoiceGroupRepository().Get(int(parsedGroupId))
	invoiceAgency := m.Controller.Context.RepositoryFactory.CreateAgencyRepository().Get(payableInvoiceGroup.AgencyId)

	finalInvoiceList, fileName := m.Controller.ReportByGroupId(int(parsedGroupId))
	writer := m.Context.Response().Writer
	writer.WriteHeader(http.StatusOK)
	writer.Header().Set("Content-Type", "text/csv")
	writer.Header().Set("Content-Type", "text/csv")
	writer.Header().Set("Content-Disposition", "attachment; filename="+fileName)
	w := csv.NewWriter(m.Context.Response().Writer)
	defer w.Flush()

	header := []string{"Invoice Number", "Invoice Date", "Due Date", "Description", "Hotel Name", "Booking ID", "Customer", "Agent", "Quantity", "UnitAmount", "AccountCode", "TaxType"}

	if invoiceAgency.SettingsGuestSellPrice() {
		header = append(header, "Guest Price")
	}

	w.Write(header)

	for _, record := range finalInvoiceList {
		invoiceNumber := fmt.Sprintf("%s Room-Res Booking - %s", record.AgencyName, time.Now().Format("2006-01-02"))
		invoiceDate := fmt.Sprintf("%s", time.Now().Format("2006-01-02"))
		// taxType:= record.GstType == 1 ? "GST on Income" :"GST Free Income"
		taxType := "GST Free Income"
		if record.GstType == 1 {
			taxType = "GST on Income"
		}
		dueDate := fmt.Sprintf("%s", (time.Now().AddDate(0, 0, 14)).Format("2006-01-02"))
		//fmt.Println("record from invoice list---->", record)
		row := []string{invoiceNumber, invoiceDate, dueDate, "Description", record.HotelName, ConvertIntToString(record.BookingId), record.CustomerName, record.AgencyName, "1", ConvertFloat32ToString(record.Amount), "730", taxType}

		if invoiceAgency.SettingsGuestSellPrice() {
			row = append(row, utils.FormatMoneyStd(record.GuestTotalPrice))
		}

		if err := w.Write(row); err != nil {
			fmt.Println(err)
		}
	}
	return nil
}

func (m *PayableInvoiceGroupController) ExcelReportByGroupId() error {

	groupId := m.Context.QueryParam("groupId")
	parsedGroupId, _ := strconv.ParseInt(groupId, 10, 64)
	content, err := m.Controller.ExcelReportByGroupId(int(parsedGroupId))

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSONBlob(http.StatusOK, content)
}

func (m *PayableInvoiceGroupController) PdfReportByGroupId() error {

	groupId := m.Context.QueryParam("groupId")
	parsedGroupId, _ := strconv.ParseInt(groupId, 10, 64)
	content, err := m.Controller.PdfReportByGroupId(int(parsedGroupId))

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Report can not create.")
	}

	return m.Context.JSONBlob(http.StatusOK, content)
}

func ConvertIntToString(s int) string {
	return strconv.Itoa(s)
}

func ConvertFloat32ToString(s float32) string {
	return fmt.Sprintf("%f", s)
}

func (m *PayableInvoiceGroupController) GetByGroupId() error {
	groupId := m.Context.QueryParam("groupId")
	parsedGroupId, _ := strconv.ParseInt(groupId, 10, 64)
	response := m.Controller.GetByGroupId(int(parsedGroupId))
	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *PayableInvoiceGroupController) PaginatedList() error {

	// request := &model.PaymentMethodRequest{}
	// if err := m.Context.Bind(request); err != nil {
	// 	return err
	// }
	paid := m.Context.QueryParam("paid")
	limit := m.Context.QueryParam("limit")
	offset := m.Context.QueryParam("offset")
	paidRes := false
	if paid == "yes" {
		paidRes = true
	}
	parsedLimit, _ := strconv.ParseInt(limit, 10, 64)
	parsedOffset, _ := strconv.ParseInt(offset, 10, 64)
	response := m.Controller.PaginatedList(paidRes, parsedLimit, parsedOffset)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *PayableInvoiceGroupController) Filter() error {

	request := &model.PoaInvoiceFilterRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	response := m.Controller.Filter(request)
	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *PayableInvoiceGroupController) ConfirmPayment() error {

	request := &model.PoaConfirmRequest{}
	if err := m.Context.Bind(request); err != nil {
		errJson, _ := json.Marshal(err)
		fmt.Printf("errJson%s\n", errJson)
		return err
	}
	// requestJson, _ := json.Marshal(request)
	response := m.Controller.SetPaid(request.PoaGroupId, true)
	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *PayableInvoiceGroupController) SetPaid(payableInvoiceId int, paid bool) error {

	// request := &model.PaymentMethodRequest{}
	// if err := m.Context.Bind(request); err != nil {
	// 	return err
	// }

	response := m.Controller.SetPaid(payableInvoiceId, paid)

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}
