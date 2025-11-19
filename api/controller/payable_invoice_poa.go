package controller

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"roomres/model"
	"roomres/utils"
	"time"
)

const profileIdForUTC int = 1

func (m *PayableInvoiceGroupController) GetPoaDateList() error {

	// request := &model.PaymentMethodRequest{}
	// if err := m.Context.Bind(request); err != nil {
	// 	return err
	// }

	response := m.Controller.GetPoaDateList()

	if response.Error == nil {
		return m.Context.JSON(http.StatusOK, response.Body)
	} else {
		return m.Context.JSON(http.StatusInternalServerError, response.Error.Message)
	}
}

func (m *PayableInvoiceGroupController) ReportByPoa() error {

	request := &model.PoaInvoiceFilterRequest{}
	if err := m.Context.Bind(request); err != nil {
		return err
	}

	startDate := utils.ConvertLocalToUTC(profileIdForUTC, request.StartDate)
	endDate := utils.ConvertLocalToUTC(profileIdForUTC, request.EndDate)
	paid := request.Paid
	agencyId := request.AgencyId
	poaDateId := request.PoaDateId
	searchType := request.SearchType

	payableInvoiceGroups := []*model.PayableInvoiceGroup{}

	res, total := m.Controller.Context.RepositoryFactory.CreatePayableInvoiceGroupRepository().Filter(paid, 10, 0, startDate, endDate, agencyId, poaDateId, searchType)
	for _, item := range res {
		payableInvoiceGroup := &model.PayableInvoiceGroup{}
		payableInvoiceGroup.Id = item.Id
		payableInvoiceGroup.AgencyId = item.AgencyId
		payableInvoiceGroup.AgencyName = item.AgencyName
		payableInvoiceGroup.TotalAmount = item.TotalAmount
		payableInvoiceGroup.PoaDateValue = item.PoaDateValue
		payableInvoiceGroup.PaidAt = func() string {
			if item.PaidAt.Valid {
				return item.PaidAt.Time.Format(utils.LayoutDD_Month_YYYY)
			}
			return ""
		}()
		payableInvoiceGroup.CreatedAt = item.CreatedAt
		payableInvoiceGroup.ReportAt = item.ReportAt
		payableInvoiceGroups = append(payableInvoiceGroups, payableInvoiceGroup)
	}

	now := time.Now()
	fileName := fmt.Sprintf("Sales invoice upload %s.csv", now.Format(utils.LayoutYYYYMMDD))
	fmt.Println("total:", total)
	writer := m.Context.Response().Writer
	writer.WriteHeader(http.StatusOK)
	writer.Header().Set("Content-Type", "text/csv")
	writer.Header().Set("Content-Type", "text/csv")
	writer.Header().Set("Content-Disposition", "attachment; filename="+fileName)
	w := csv.NewWriter(m.Context.Response().Writer)
	defer w.Flush()

	// header := []string{"Invoice Number", "Invoice Date", "Due Date", "Description", "Hotel Name", "Booking ID", "Customer", "Agent", "Quantity", "UnitAmount", "AccountCode", "TaxType"}
	header := []string{"*ContactName", "EmailAddress", "POAddressLine1", "POAddressLine2", "POAddressLine3", "POAddressLine4", "POCity", "PORegion", "POPostalCode", "POCountry", "*InvoiceNumber", "Reference", "*InvoiceDate", "*DueDate", "InventoryItemCode", "*Description", "*Quantity", "*UnitAmount", "Discount", "*AccountCode", "*TaxType", "TrackingName1", "TrackingOption1", "TrackingName2", "TrackingOption2", "Currency", "BrandingTheme"}
	w.Write(header)

	for _, record := range payableInvoiceGroups {
		invoiceNumber := fmt.Sprintf("%s Room-Res Booking - %s", record.AgencyName, time.Now().Format("2006-01-02"))
		invoiceDate := fmt.Sprintf("%s", time.Now().Format("2006-01-02"))
		// taxType:= record.GstType == 1 ? "GST on Income" :"GST Free Income"
		// taxType := "GST Free Income"
		// if record.GstType == 1 {
		taxType := "BAS Excluded"
		// }
		dueDate := fmt.Sprintf("%s", (time.Now().AddDate(0, 0, 7)).Format("2006-01-02"))

		row := []string{record.AgencyName, "", "", "", "", "", "", "", "", "", invoiceNumber, "", invoiceDate, dueDate, "", invoiceNumber /*record.HotelName, ConvertIntToString(record.BookingId), record.CustomerName, record.AgencyName,*/, "1", ConvertFloat32ToString(record.TotalAmount), "", "730", taxType, "", "", "", "", "", ""}

		if err := w.Write(row); err != nil {
			fmt.Println(err)
		}
	}
	return nil
}
