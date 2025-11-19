package action

import (
	"encoding/json"
	"fmt"
	_ "image/png"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"strings"

	"github.com/xuri/excelize/v2"
)

func (m *PayableInvoiceGroupAction) GetBookingStatus(bookingStatus int) string {

	if bookingStatus == repository.BookingStatusConfirmed {
		return "Booking Confirmed"
	}

	return "Booking Cancelled"
}

func (m *PayableInvoiceGroupAction) GetInvoiceListForExcel(payableInvoiceGroupId int) (error, []byte) {

	payableInvoiceGroup := m.PayableInvoiceGroupRepository.Get(payableInvoiceGroupId)
	agency := m.AgencyRepository.Get(payableInvoiceGroup.AgencyId)
	settingJson := m.Context.Profiles[agency.ProfileId].GetVariableValueOrEmpty(repository.PoaCompanyInfoEnum)

	var basicDataResult model.BasicData
	json.Unmarshal([]byte(settingJson), &basicDataResult)

	invoiceGroup := m.PayableInvoiceGroupRepository.Get(payableInvoiceGroupId)

	invoiceList := m.PayableInvoiceGroupBookingRepository.GetByGroupId(payableInvoiceGroupId)
	positiveInvoices := m.PayableInvoiceGroupBookingRepository.GetPositiveInvoicesByGroupId(payableInvoiceGroupId)
	negativeInvoices := m.PayableInvoiceGroupBookingRepository.GetNegativeInvoicesByGroupId(payableInvoiceGroupId)

	reportFile := excelize.NewFile()

	headerStyle, headerErr := reportFile.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   true,
			Family: "Calibri",
			Size:   11,
		},
	})

	fontRight, _ := reportFile.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			Horizontal: "right",
			WrapText:   true,
		},
	})

	// Create a new sheet.
	reportFile.NewSheet("Invoice")

	borderStyle, _ := reportFile.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   true,
			Family: "Calibri",
			Size:   11,
		},
		Border: []excelize.Border{
			{
				Type:  "bottom",
				Color: "#000000",
				Style: 2,
			},
		},
	})

	contentBorderStyle, _ := reportFile.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   false,
			Family: "Calibri",
			Size:   11,
		},
		Border: []excelize.Border{
			{
				Type:  "bottom",
				Color: "#000000",
				Style: 1,
			},
		},
	})

	contentCornerBorderStyle, _ := reportFile.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   false,
			Family: "Calibri",
			Size:   11,
		},
		Border: []excelize.Border{
			{
				Type:  "bottom",
				Color: "#000000",
				Style: 1,
			},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "right",
			WrapText:   true,
		},
	})

	bookingTotalTitleStyle, _ := reportFile.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			Horizontal: "right",
		},
		Font: &excelize.Font{
			Bold:   true,
			Family: "Calibri",
			Size:   11,
		},
		Border: []excelize.Border{
			{
				Type:  "bottom",
				Color: "#000000",
				Style: 2,
			},
		},
	})

	bookingTotalStyle, _ := reportFile.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			Horizontal: "right",
		},
	})

	// reportFile.SetCellStyle("Invoice", "C12", "I12", headerStyle)
	reportFile.SetCellStyle("Invoice", "C12", "I12", borderStyle)
	reportFile.SetCellValue("Invoice", "C12", "Booking ID")
	reportFile.SetCellValue("Invoice", "D12", "Agent")
	reportFile.SetCellValue("Invoice", "E12", "Hotel Name")
	reportFile.SetCellValue("Invoice", "F12", "Customer")
	if agency.SettingsGuestPOAGSTon() {
		reportFile.SetCellValue("Invoice", "G12", "GST")
		reportFile.SetCellValue("Invoice", "H12", "GST Amount")
	}
	reportFile.SetCellStyle("Invoice", "I12", "I12", bookingTotalTitleStyle)
	reportFile.SetCellValue("Invoice", "I12", "Booking Totals")

	fmt.Printf("\nParsin error=====>%s\n", headerErr)
	reportFile.SetCellStyle("Invoice", "G4", "G6", headerStyle)
	reportFile.SetCellStyle("Invoice", "I4", "I4", headerStyle)
	reportFile.SetCellStyle("Invoice", "I8", "I8", headerStyle)
	reportFile.SetCellStyle("Invoice", "G6", "G6", headerStyle)
	reportFile.SetCellStyle("Invoice", "I9", "I9", headerStyle)
	reportFile.SetCellValue("Invoice", "G4", "Statement Date")
	reportFile.SetCellValue("Invoice", "G6", "Statement Number")
	reportFile.SetCellValue("Invoice", "I4", "Room-Res.com")
	reportFile.SetCellValue("Invoice", "I8", "ABN:")

	contentStyle, contentErr := reportFile.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   false,
			Family: "Calibri",
			Size:   11,
		},
	})
	fmt.Printf("\nParsin error=====>%s\n", contentErr)
	reportFile.SetCellStyle("Invoice", "G5", "G5", contentStyle)
	reportFile.SetCellStyle("Invoice", "I5", "I5", contentStyle)
	reportFile.SetCellStyle("Invoice", "I6", "I6", contentStyle)
	reportFile.SetCellStyle("Invoice", "I7", "I7", contentStyle)
	reportFile.SetCellStyle("Invoice", "I9", "I9", contentStyle)

	// reportFile.SetCellStyle("Invoice", "I8", "I8", contentStyle)

	reportFile.SetCellValue("Invoice", "I5", basicDataResult.AddressLine1)
	reportFile.SetCellValue("Invoice", "I6", basicDataResult.AddressLine2)
	reportFile.SetCellValue("Invoice", "I7", "AUSTRALIA")
	reportFile.SetCellValue("Invoice", "I9", basicDataResult.Abn)
	reportFile.SetCellValue("Invoice", "G5", payableInvoiceGroup.ReportAt.Format("02/01/2006"))

	agencyNameStr := strings.ReplaceAll(agency.Name, " ", "")

	reportFile.SetCellValue("Invoice", "G7", agencyNameStr+"-"+payableInvoiceGroup.ReportAt.Format("02-Jan-06"))

	// Agency Name part
	agencyNameStyle, _ := reportFile.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   true,
			Family: "Calibri",
			Size:   18,
		},
	})

	var financeContact string
	if agency.FinanceContact.Valid {
		financeContact = agency.FinanceContact.String
	} else {
		financeContact = ""
	}

	reportFile.MergeCell("Invoice", "B5", "D5")
	reportFile.SetCellStyle("Invoice", "B5", "B5", agencyNameStyle)
	reportFile.SetCellValue("Invoice", "B5", invoiceGroup.AgencyName)
	reportFile.SetCellStyle("Invoice", "B6", "B6", contentStyle)
	reportFile.SetCellValue("Invoice", "B6", fmt.Sprintf("Attn: %s", financeContact))

	reportFile.SetCellStyle("Invoice", "B8", "B8", headerStyle)
	reportFile.SetCellValue("Invoice", "B8", "Payment Due Date:")
	reportFile.SetCellStyle("Invoice", "B9", "B9", contentStyle)
	reportFile.SetCellValue("Invoice", "B9", payableInvoiceGroup.ReportAt.AddDate(0, 0, 7).Format("02-Jan-06"))

	for invoiceIndex, invoice := range positiveInvoices {
		reportFile.SetCellValue("Invoice", fmt.Sprintf("C%d", invoiceIndex+13), invoice.BookingId)
		reportFile.SetCellValue("Invoice", fmt.Sprintf("D%d", invoiceIndex+13), invoice.AgencyName)
		reportFile.SetCellValue("Invoice", fmt.Sprintf("E%d", invoiceIndex+13), invoice.HotelName)
		reportFile.SetCellValue("Invoice", fmt.Sprintf("F%d", invoiceIndex+13), invoice.CustomerName)
		if agency.SettingsGuestPOAGSTon() {
			reportFile.SetCellValue("Invoice", fmt.Sprintf("G%d", invoiceIndex+13), utils.GeneratePOAGstMessage(invoice.GstType))
			reportFile.SetCellValue("Invoice", fmt.Sprintf("H%d", invoiceIndex+13), fmt.Sprintf("%.2f", utils.CalculateGstAmount(invoice.GstType, invoice.Amount)))
		}
		reportFile.SetCellStyle("Invoice", fmt.Sprintf("I%d", invoiceIndex+13), fmt.Sprintf("I%d", invoiceIndex+13), bookingTotalStyle)
		reportFile.SetCellValue("Invoice", fmt.Sprintf("I%d", invoiceIndex+13), fmt.Sprintf("%.2f", invoice.Amount))
	}
	if len(negativeInvoices) > 0 {

		startNegativeCellIndex := fmt.Sprintf("C%d", 14+len(negativeInvoices)+len(positiveInvoices)-1)
		endNegativeCellIndex := fmt.Sprintf("I%d", 14+len(negativeInvoices)+len(positiveInvoices)-1)
		reportFile.SetCellStyle("Invoice", startNegativeCellIndex, endNegativeCellIndex, contentBorderStyle)

		reportFile.SetCellValue("Invoice", fmt.Sprintf("C%d", len(positiveInvoices)+13), "Credit")
		for invoiceIndex, invoice := range negativeInvoices {
			reportFile.SetCellValue("Invoice", fmt.Sprintf("C%d", len(positiveInvoices)+14+invoiceIndex), invoice.BookingId)
			reportFile.SetCellValue("Invoice", fmt.Sprintf("D%d", len(positiveInvoices)+14+invoiceIndex), invoice.AgencyName)
			reportFile.SetCellValue("Invoice", fmt.Sprintf("E%d", len(positiveInvoices)+14+invoiceIndex), invoice.HotelName)
			reportFile.SetCellValue("Invoice", fmt.Sprintf("F%d", len(positiveInvoices)+14+invoiceIndex), invoice.CustomerName)
			if agency.SettingsGuestPOAGSTon() {
				reportFile.SetCellValue("Invoice", fmt.Sprintf("G%d", len(positiveInvoices)+14+invoiceIndex), utils.GeneratePOAGstMessage(invoice.GstType))
				reportFile.SetCellValue("Invoice", fmt.Sprintf("H%d", len(positiveInvoices)+14+invoiceIndex), fmt.Sprintf("%.2f", utils.CalculateGstAmount(invoice.GstType, invoice.Amount)))
			}
			reportFile.SetCellValue("Invoice", fmt.Sprintf("I%d", len(positiveInvoices)+14+invoiceIndex), invoice.Amount)
		}
	}
	total := 0.0
	totalGst := 0.0
	for _, invoice := range invoiceList {
		total += float64(invoice.Amount)
		totalGst += float64(utils.CalculateGstAmount(invoice.GstType, invoice.Amount))
	}

	startDividerCellIndex := fmt.Sprintf("F%d", 15+len(negativeInvoices)+len(positiveInvoices)-1)
	endDividerCellIndex := fmt.Sprintf("I%d", 15+len(negativeInvoices)+len(positiveInvoices)-1)
	reportFile.SetCellStyle("Invoice", startDividerCellIndex, endDividerCellIndex, borderStyle)

	startTotalIndex := fmt.Sprintf("F%d", 16+len(negativeInvoices)+len(positiveInvoices))
	endTotalIndex := fmt.Sprintf("I%d", 16+len(negativeInvoices)+len(positiveInvoices))
	reportFile.SetCellStyle("Invoice", startTotalIndex, endTotalIndex, headerStyle)
	reportFile.SetCellValue("Invoice", fmt.Sprintf("F%d", len(positiveInvoices)+len(negativeInvoices)+16), "Total AUD")
	reportFile.SetCellStyle("Invoice", endTotalIndex, endTotalIndex, fontRight)
	if agency.SettingsGuestPOAGSTon() {
		reportFile.SetCellValue("Invoice", fmt.Sprintf("H%d", len(positiveInvoices)+len(negativeInvoices)+16), fmt.Sprintf("%.2f", totalGst))
	}
	reportFile.SetCellValue("Invoice", fmt.Sprintf("I%d", len(positiveInvoices)+len(negativeInvoices)+16), fmt.Sprintf("%.2f", total))
	reportFile.MergeCell("Invoice", "B3", "E3")
	// style, err := reportFile.NewStyle()

	style, _ := reportFile.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   true,
			Family: "Calibri",
			Size:   24,
		},
	})
	reportFile.SetCellStyle("Invoice", "B3", "B3", style)
	reportFile.SetColWidth("Invoice", "B3", "B3", 350)
	reportFile.SetCellValue("Invoice", "B3", "STATEMENT FOR PAYMENT")

	reportFile.NewSheet("Statement")
	reportFile.SetCellValue("Statement", "A1", "Booking ID")
	reportFile.SetCellValue("Statement", "B1", "Itinerary ID")
	reportFile.SetCellValue("Statement", "C1", "Check-In")
	reportFile.SetCellValue("Statement", "D1", "Check-Out")
	reportFile.SetCellValue("Statement", "E1", "Agency")
	reportFile.SetCellValue("Statement", "F1", "Agent Name")
	reportFile.SetCellValue("Statement", "G1", "Hotel Name")
	reportFile.SetCellValue("Statement", "H1", "Customer")
	reportFile.SetCellValue("Statement", "I1", "Action")
	reportFile.SetCellValue("Statement", "J1", "Amount Payable")

	gstColumn := "L"

	if agency.SettingsGuestSellPrice() {
		reportFile.SetCellValue("Statement", "K1", "Guest Price")
	} else {
		gstColumn = "K"
	}

	if agency.SettingsGuestPOAGSTon() {
		reportFile.SetCellValue("Statement", fmt.Sprintf("%s1", gstColumn), "GST Tax Type")
	}

	for invoiceIndex, invoice := range invoiceList {
		reportFile.SetCellValue("Statement", fmt.Sprintf("A%d", invoiceIndex+2), invoice.BookingId)
		reportFile.SetCellValue("Statement", fmt.Sprintf("B%d", invoiceIndex+2), invoice.ItineraryCode)
		reportFile.SetCellValue("Statement", fmt.Sprintf("C%d", invoiceIndex+2), invoice.CheckIn.Format(utils.LayoutDD_Month_YYYY))
		reportFile.SetCellValue("Statement", fmt.Sprintf("D%d", invoiceIndex+2), invoice.CheckOut.Format(utils.LayoutDD_Month_YYYY))
		reportFile.SetCellValue("Statement", fmt.Sprintf("E%d", invoiceIndex+2), invoice.AgencyName)
		reportFile.SetCellValue("Statement", fmt.Sprintf("F%d", invoiceIndex+2), invoice.AgentName)
		reportFile.SetCellValue("Statement", fmt.Sprintf("G%d", invoiceIndex+2), invoice.HotelName)
		reportFile.SetCellValue("Statement", fmt.Sprintf("H%d", invoiceIndex+2), invoice.CustomerName)
		reportFile.SetCellValue("Statement", fmt.Sprintf("I%d", invoiceIndex+2), m.GetBookingStatus(invoice.BookingStatus))
		reportFile.SetCellValue("Statement", fmt.Sprintf("J%d", invoiceIndex+2), invoice.Amount)

		if agency.SettingsGuestSellPrice() {
			reportFile.SetCellValue("Statement", fmt.Sprintf("K%d", invoiceIndex+2), utils.FormatMoneyStd(invoice.GuestTotalPrice))
		}

		if agency.SettingsGuestPOAGSTon() {
			reportFile.SetCellValue("Statement", fmt.Sprintf("%s%d", gstColumn, invoiceIndex+2), utils.GeneratePOAGstMessage(invoice.GstType))
		}
	}

	bottomInfoStartIndex := fmt.Sprintf("B%d", len(positiveInvoices)+len(negativeInvoices)+16)
	bottomContentStartIndex := fmt.Sprintf("B%d", len(positiveInvoices)+len(negativeInvoices)+17)
	reportFile.SetCellStyle("Invoice", bottomInfoStartIndex, bottomInfoStartIndex, headerStyle)
	reportFile.SetCellValue("Invoice", bottomInfoStartIndex, fmt.Sprintf("Payment Due Date: %s", payableInvoiceGroup.ReportAt.AddDate(0, 0, 7).Format("02/01/2006")))
	reportFile.SetCellStyle("Invoice", bottomContentStartIndex, bottomContentStartIndex, contentStyle)
	reportFile.SetCellValue("Invoice", bottomContentStartIndex, fmt.Sprintf("Bank name: %s", basicDataResult.BankName))
	reportFile.SetCellValue("Invoice", fmt.Sprintf("B%d", len(positiveInvoices)+len(negativeInvoices)+18), fmt.Sprintf("Account name: %s", basicDataResult.AccountName))
	reportFile.SetCellValue("Invoice", fmt.Sprintf("B%d", len(positiveInvoices)+len(negativeInvoices)+19), fmt.Sprintf("Bank Address: %s", basicDataResult.BankAddress))
	reportFile.SetCellValue("Invoice", fmt.Sprintf("B%d", len(positiveInvoices)+len(negativeInvoices)+20), fmt.Sprintf("BSB: %s", basicDataResult.Bsb))
	reportFile.SetCellValue("Invoice", fmt.Sprintf("B%d", len(positiveInvoices)+len(negativeInvoices)+21), fmt.Sprintf("Account Number: %s", basicDataResult.AccountNumber))
	reportFile.SetCellValue("Invoice", fmt.Sprintf("B%d", len(positiveInvoices)+len(negativeInvoices)+22), fmt.Sprintf("SWIFT: %s", basicDataResult.Swift))
	reportFile.SetCellValue("Invoice", fmt.Sprintf("B%d", len(positiveInvoices)+len(negativeInvoices)+23), fmt.Sprintf("Currency: %s", basicDataResult.Currency))

	startCellIndex := fmt.Sprintf("C%d", 13+len(positiveInvoices)-1)
	endCellIndex := fmt.Sprintf("I%d", 13+len(positiveInvoices)-1)
	reportFile.SetCellStyle("Invoice", startCellIndex, endCellIndex, contentBorderStyle)

	reportFile.SetCellStyle("Invoice", endCellIndex, endCellIndex, contentCornerBorderStyle)

	// reportFile.AddPicture("Invoice", "G1", "excel_logo.png", "")

	if err := reportFile.AddPicture(
		"Invoice", "G1", "./excel_logo.png",
		&excelize.GraphicOptions{ScaleX: 0.5, ScaleY: 0.5, OffsetY: 7},
	); err != nil {

	}

	// dir, err := filepath.Abs(filepath.Dir(os.Args[0]))
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Println("file abs dird----  ", dir)

	reportFile.SetRowHeight("Invoice", 1, 30)
	reportFile.SetRowHeight("Invoice", 2, 30)
	reportFile.SetRowHeight("Invoice", 3, 30)
	reportFile.SetRowHeight("Invoice", 5, 25)
	reportFile.SetColWidth("Invoice", "B", "B", 18)
	reportFile.SetColWidth("Invoice", "C", "C", 14)
	reportFile.SetColWidth("Invoice", "D", "D", 24)
	reportFile.SetColWidth("Invoice", "E", "E", 35)
	reportFile.SetColWidth("Invoice", "F", "F", 30)
	reportFile.SetColWidth("Invoice", "G", "G", 28)
	reportFile.SetColWidth("Invoice", "I", "I", 18)
	reportFile.DeleteSheet("Sheet1")
	buffer, _ := reportFile.WriteToBuffer()

	return nil, buffer.Bytes()

}
