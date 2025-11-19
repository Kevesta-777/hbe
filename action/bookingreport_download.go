package action

import (
	"fmt"
	"math"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"

	"github.com/xuri/excelize/v2"
)

func (m *BookingAction) GenerateBookingReportDownload(request *model.BookingReportRequest) *model.BookingReportDownloadResponse {

	const sheetName = "Sheet1"

	const (
		columnName_BookingID               = "Booking ID"
		columnName_CustomerReference       = "Customer Reference"
		columnName_CustomerName            = "Customer Name"
		columnName_Hotel                   = "Hotel"
		columnName_CheckinDate             = "Check in Date"
		columnName_NoofNights              = "No of Nights"
		columnName_PricePaid               = "Price Paid"
		columnName_NetRateofCommissionable = "Net Rate of Commissionable"
		columnName_AgentName               = "Agent Name"
		columnName_DateofBooking           = "Date of Booking"
		columnName_DateofPayment           = "Date of Payment"
		columnName_PaymentReference        = "Payment Reference"
		columnName_CancelPolicy            = "Cancel Policy"
		columnName_SpecialRequests         = "Special Requests"
		columnName_Destination             = "Destination"
		columnName_RoomTypeName            = "Room Type Name"
		columnName_IncludeBreakfast        = "Include Breakfast"
		columnName_NoofRooms               = "No of Rooms"
		columnName_NoofGuests              = "No of Guests"
	)

	headersMap := map[string]string{
		columnName_BookingID:               "A",
		columnName_CustomerReference:       "B",
		columnName_CustomerName:            "C",
		columnName_Hotel:                   "D",
		columnName_CheckinDate:             "E",
		columnName_NoofNights:              "F",
		columnName_PricePaid:               "G",
		columnName_NetRateofCommissionable: "H",
		columnName_AgentName:               "I",
		columnName_DateofBooking:           "J",
		columnName_DateofPayment:           "K",
		columnName_PaymentReference:        "L",
		columnName_CancelPolicy:            "M",
		columnName_SpecialRequests:         "N",
		columnName_Destination:             "O",
		columnName_RoomTypeName:            "P",
		columnName_IncludeBreakfast:        "Q",
		columnName_NoofRooms:               "R",
		columnName_NoofGuests:              "S",
	}

	bookingReport := m.GenerateBookingReportLimit(request, math.MaxInt32)

	reportFile := excelize.NewFile()

	for header, columnIndex := range headersMap {
		reportFile.SetCellValue(sheetName, utils.GetExcelIndex(columnIndex, 1), header)
	}

	for i, item := range bookingReport.Items {

		rowIndex := i + 2

		reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_BookingID], rowIndex), item.Id)
		reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_CustomerReference], rowIndex), item.BookingRef)
		reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_CustomerName], rowIndex), item.Customer.FillName)
		reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_Hotel], rowIndex), func() string {
			if item.Hotel == nil {
				return ""
			}
			return item.Hotel.Name
		}())
		reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_CheckinDate], rowIndex), item.CheckInTime.Format(utils.LayoutDDMMYYYY_Backslash))
		reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_NoofNights], rowIndex), item.Nights)
		reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_PricePaid], rowIndex), item.Total)

		if item.ProviderId == models.EAN || item.ProviderId == models.RapidOTA {
			reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_NetRateofCommissionable], rowIndex), item.CommissionPayout)
		} else {
			reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_NetRateofCommissionable], rowIndex), "Net Rate")
		}

		reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_AgentName], rowIndex),
			fmt.Sprintf("%s %s", item.BookingReportUser.FirstName, item.BookingReportUser.LastName))
		reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_DateofBooking], rowIndex),
			item.CreatedAtTime.Format(utils.LayoutDDMMYYYY_HH_MM_Backslash))

		if item.PaymentDate == "" {
			reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_DateofPayment], rowIndex), "")
		} else {
			reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_DateofPayment], rowIndex),
				item.PaymentDateTime.Format(utils.LayoutDDMMYYYY_HH_MM_Backslash))
		}

		if item.PaymentType == repository.EnettCode {
			reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_PaymentReference], rowIndex), item.PaymentRef)
		} else {
			reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_PaymentReference], rowIndex), "")
		}

		reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_CancelPolicy], rowIndex), item.CancelPolicies)
		reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_SpecialRequests], rowIndex), item.SpecialRequest)

		reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_Destination], rowIndex), func() string {
			if item.Hotel == nil {
				return ""
			}
			return item.Hotel.Address
		}())
		reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_RoomTypeName], rowIndex), func() string {
			if item.Room == nil {
				return ""
			}
			return item.Room.Name
		}())
		reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_IncludeBreakfast], rowIndex), func() string {
			if item.Room == nil || !item.Room.IncludesBreakfast {
				return "No"
			}
			return "Yes"
		}())
		reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_NoofRooms], rowIndex), func() int {
			if item.Rooms == nil {
				return 0
			}
			return len(item.Rooms)
		}())
		reportFile.SetCellValue(sheetName, utils.GetExcelIndex(headersMap[columnName_NoofGuests], rowIndex), func() int {
			if item.Rooms == nil {
				return 0
			}

			guests := 0

			for _, room := range item.Rooms {

				guests += len(room.Guests)
			}

			return guests
		}())

	}

	buf, err := reportFile.WriteToBuffer()

	if err != nil {
		m.Context.Log.LogEvent(utils.EventTypeError, "GenerateBookingReportDownload write to buffer ->", err.Error())
	}

	return &model.BookingReportDownloadResponse{Body: buf.Bytes()}
}
