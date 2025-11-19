package action

import (
	"fmt"
	"os"
	"roomres/action/email"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"

	"github.com/xuri/excelize/v2"
)

func (m *SystemReportAction) GenerateDeferBookingsReport() {
	report := []*model.DeferBookingReport{}
	bookings := m.BookingRepository.GetDeferBookings()
	if bookings != nil && len(bookings) > 0 {
		fmt.Println("result count", len(bookings))

		for _, booking := range bookings {
			currency := utils.GetCurrencyFromProfile(booking.ProfileId)

			cancellationDeadline := ""
			deferPaymentDay := ""
			if booking.CancellationDeadline != nil {
				cancellationDeadline = booking.CancellationDeadline.Format("2006-01-02 15:04")
				deferPaymentDay = booking.CancellationDeadline.AddDate(0, 0, booking.DeferDays*(-1)).Format("2006-01-02 15:04")
			}

			report = append(report, &model.DeferBookingReport{
				BookingId:            utils.ConvertIntToString(booking.BookingId),
				ProviderName:         booking.ProviderName,
				BookingRef:           booking.BookingRef,
				AgencyName:           booking.AgencyName,
				AgentName:            booking.AgentName,
				UserName:             booking.UserName,
				Total:                utils.ConvertFloat32ToString(booking.Total),
				DeferDays:            utils.ConvertIntToString(booking.DeferDays),
				CancellationDeadline: cancellationDeadline,
				DeferPaymentDay:      deferPaymentDay,
				Currency:             currency,
			})
		}

		if len(report) > 0 {
			//save to table
			rows := []*repository.DashboardReportRow{}
			for _, resultRow := range report {
				rows = append(rows, &repository.DashboardReportRow{
					Values: []string{
						resultRow.BookingId,
						resultRow.ProviderName,
						resultRow.BookingRef,
						resultRow.AgencyName,
						resultRow.AgentName,
						resultRow.UserName,
						resultRow.Total,
						resultRow.Currency,
						resultRow.CancellationDeadline,
						resultRow.DeferDays,
						resultRow.DeferPaymentDay,
					},
				})
			}
			dashboardReport := &repository.DashboardReport{
				//Id:           2,
				ReportTypeId: repository.DashboardReportType_DeferBookings,
				ReportData: &repository.DashboardReportData{
					ReportTypeId: repository.DashboardReportType_DeferBookings,
					Cols: []*repository.DashboardReportColumn{
						&repository.DashboardReportColumn{
							DisplayName: "Booking ID",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Provider",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Supplier Ref",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Agency Name",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Agent Name",
						},
						&repository.DashboardReportColumn{
							DisplayName: "User Name",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Total",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Currency",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Cancellation Deadline",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Defer Days",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Defer Payment Date",
						},
					},
					Rows: rows,
				},
				ReportName: "Defer Bookings Report",
			}

			m.DashbaordReportRepository.Save(dashboardReport)

			//send email
			emailAddress := &utils.EmailAddress{}
			emailAddress.Email = os.Getenv("ROOMRES_AU_SUPPORT_EMAIL")
			emailAddress.Name = os.Getenv("ROOMRES_AU_BOOKING_EMAIL_NAME")
			emailFrom := emailAddress
			toEmails := utils.ReadEmailsFromConfig(os.Getenv("ROOMRES_SYSTEM_REPORT"))
			emailTos := utils.ConvertToEmailAddresses(toEmails)

			subject := fmt.Sprintf("Defer Booking Report")
			err, content := m.CreateDeferBookingReport(report)

			if err == nil {
				//email content
				template := resource.CreateDeferReportTemplate()

				var data struct {
					Reports        []*model.DeferBookingReport
					TotalCount     int
					ResourceHelper *resource.ResourceHelper
				}

				data.Reports = report
				data.TotalCount = len(report)

				output, _ := email.ExecuteTemplate(template, &data)

				//attachment
				excelAttachments := []*utils.EmailAttachment{}

				if content != nil {
					excelAttachments = append(excelAttachments,
						&utils.EmailAttachment{
							Type:      "application/octet-stream",
							Name:      "defer report.xlsx",
							ContentId: "DeferReport",
							Payload:   content,
						},
					)
				}

				m.EmailClient.SendEmailMulti(
					emailFrom,
					emailTos,
					&utils.EmailBody{
						Subject:  subject,
						HtmlBody: output,
						TextBody: subject,
					},
					excelAttachments,
				)
			}
		}
	}
}

func (m *SystemReportAction) CreateDeferBookingReport(reports []*model.DeferBookingReport) (error, []byte) {
	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header

	reportFile.SetCellValue("Sheet1", "A1", "Booking ID")
	reportFile.SetCellValue("Sheet1", "B1", "Provider")
	reportFile.SetCellValue("Sheet1", "C1", "Supplier Ref")
	reportFile.SetCellValue("Sheet1", "D1", "Agency Name")
	reportFile.SetCellValue("Sheet1", "E1", "Agent Name")
	reportFile.SetCellValue("Sheet1", "F1", "User Name")
	reportFile.SetCellValue("Sheet1", "G1", "Total")
	reportFile.SetCellValue("Sheet1", "H1", "Currency")
	reportFile.SetCellValue("Sheet1", "I1", "Cancellation Deadline")
	reportFile.SetCellValue("Sheet1", "J1", "Defer Days")
	reportFile.SetCellValue("Sheet1", "K1", "Defer Payment Date")

	// values
	for idxRow, resultRow := range reports {
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "A", idxRow+2), resultRow.BookingId)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "B", idxRow+2), resultRow.ProviderName)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "C", idxRow+2), resultRow.BookingRef)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "D", idxRow+2), resultRow.AgencyName)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "E", idxRow+2), resultRow.AgentName)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "F", idxRow+2), resultRow.UserName)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "G", idxRow+2), resultRow.Total)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "H", idxRow+2), resultRow.Currency)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "I", idxRow+2), resultRow.CancellationDeadline)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "J", idxRow+2), resultRow.DeferDays)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "K", idxRow+2), resultRow.DeferPaymentDay)
	}
	buffer, _ := reportFile.WriteToBuffer()

	return nil, buffer.Bytes()
}

func (m *SystemReportAction) GenerateDeferBookingsReportV2() {
	report := []*model.DeferBookingReportV2{}
	bookings := m.BookingRepository.GetDeferBookingsV2()

	if bookings != nil && len(bookings) > 0 {
		fmt.Println("result count", len(bookings))

		for _, booking := range bookings {
			var currency string

			if booking.ProfileId == 1 {
				currency = "AUD"
			} else if booking.ProfileId == 3 {
				currency = "NZD"
			} else if booking.ProfileId == 4 {
				currency = "INR"
			} else {
				currency = "USD"
			}
			cancellationDeadline := ""
			deferPaymentDay := ""
			if booking.CancellationDeadline != nil {
				cancellationDeadline = booking.CancellationDeadline.Format("2006-01-02 15:04")
				deferPaymentDay = booking.CancellationDeadline.AddDate(0, 0, booking.DeferDays*(-1)).Format("2006-01-02 15:04")
			}

			report = append(report, &model.DeferBookingReportV2{
				BookingId:    utils.ConvertIntToString(booking.BookingId),
				ProviderName: booking.ProviderName,
				BookingRef:   booking.BookingRef,
				BookingPayByDate: func() string {
					if booking.BookingPayByDate.Valid {
						t := utils.GetLocalCompanyTime(booking.BookingPayByDate.Time).Format("2006-01-02 15:04")
						return t
					}
					return ""
				}(),
				AgencyName:           booking.AgencyName,
				AgentName:            booking.AgentName,
				UserName:             booking.UserName,
				Total:                utils.ConvertFloat32ToString(booking.Total),
				DeferDays:            utils.ConvertIntToString(booking.DeferDays),
				CancellationDeadline: cancellationDeadline,
				DeferPaymentDay:      deferPaymentDay,
				Currency:             currency,
			})
		}

		if len(report) > 0 {
			//save to table
			rows := []*repository.DashboardReportRow{}
			for _, resultRow := range report {
				rows = append(rows, &repository.DashboardReportRow{
					Values: []string{
						resultRow.BookingId,
						resultRow.ProviderName,
						resultRow.BookingRef,
						resultRow.AgencyName,
						resultRow.AgentName,
						resultRow.UserName,
						resultRow.Total,
						resultRow.Currency,
						resultRow.CancellationDeadline,
						resultRow.DeferDays,
						resultRow.DeferPaymentDay,
						resultRow.BookingPayByDate,
					},
				})
			}
			dashboardReport := &repository.DashboardReport{
				//Id:           2,
				ReportTypeId: repository.DashboardReportType_DeferBookings,
				ReportData: &repository.DashboardReportData{
					ReportTypeId: repository.DashboardReportType_DeferBookings,
					Cols: []*repository.DashboardReportColumn{
						&repository.DashboardReportColumn{
							DisplayName: "Booking ID",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Provider",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Supplier Ref",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Agency Name",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Agent Name",
						},
						&repository.DashboardReportColumn{
							DisplayName: "User Name",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Total",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Currency",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Cancellation Deadline",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Defer Days",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Defer Payment Date",
						},
						&repository.DashboardReportColumn{
							DisplayName: "Pay By Date",
						},
					},
					Rows: rows,
				},
				ReportName: "Defer Bookings Report V2",
			}

			m.DashbaordReportRepository.Save(dashboardReport)

			//send email
			emailAddress := &utils.EmailAddress{}
			emailAddress.Email = os.Getenv("ROOMRES_AU_SUPPORT_EMAIL")
			emailAddress.Name = os.Getenv("ROOMRES_AU_BOOKING_EMAIL_NAME")
			emailFrom := emailAddress

			toEmails := utils.ReadEmailsFromConfig(os.Getenv("ROOMRES_SYSTEM_REPORT"))
			emailTos := utils.ConvertToEmailAddresses(toEmails)

			subject := fmt.Sprintf("Defer Booking Report V2")
			err, content := m.CreateDeferBookingReportV2(report)

			if err == nil {
				//email content
				template := resource.CreateDeferReportV2Template()

				var data struct {
					Reports        []*model.DeferBookingReportV2
					TotalCount     int
					ResourceHelper *resource.ResourceHelper
				}

				data.Reports = report
				data.TotalCount = len(report)

				output, _ := email.ExecuteTemplate(template, &data)

				//attachment
				excelAttachments := []*utils.EmailAttachment{}

				if content != nil {
					excelAttachments = append(excelAttachments,
						&utils.EmailAttachment{
							Type:      "application/octet-stream",
							Name:      "defer report v2.xlsx",
							ContentId: "DeferReport",
							Payload:   content,
						},
					)
				}

				m.EmailClient.SendEmailMulti(
					emailFrom,
					emailTos,
					&utils.EmailBody{
						Subject:  subject,
						HtmlBody: output,
						TextBody: subject,
					},
					excelAttachments,
				)
			}
		}
	}
}

func (m *SystemReportAction) CreateDeferBookingReportV2(reports []*model.DeferBookingReportV2) (error, []byte) {
	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header

	reportFile.SetCellValue("Sheet1", "A1", "Booking ID")
	reportFile.SetCellValue("Sheet1", "B1", "Provider")
	reportFile.SetCellValue("Sheet1", "C1", "Supplier Ref")
	reportFile.SetCellValue("Sheet1", "D1", "Agency Name")
	reportFile.SetCellValue("Sheet1", "E1", "Agent Name")
	reportFile.SetCellValue("Sheet1", "F1", "User Name")
	reportFile.SetCellValue("Sheet1", "G1", "Total")
	reportFile.SetCellValue("Sheet1", "H1", "Currency")
	reportFile.SetCellValue("Sheet1", "I1", "Cancellation Deadline")
	reportFile.SetCellValue("Sheet1", "J1", "Defer Days")
	reportFile.SetCellValue("Sheet1", "K1", "Defer Payment Date")
	reportFile.SetCellValue("Sheet1", "L1", "Pay By Date")

	// values
	for idxRow, resultRow := range reports {
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "A", idxRow+2), resultRow.BookingId)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "B", idxRow+2), resultRow.ProviderName)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "C", idxRow+2), resultRow.BookingRef)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "D", idxRow+2), resultRow.AgencyName)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "E", idxRow+2), resultRow.AgentName)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "F", idxRow+2), resultRow.UserName)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "G", idxRow+2), resultRow.Total)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "H", idxRow+2), resultRow.Currency)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "I", idxRow+2), resultRow.CancellationDeadline)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "J", idxRow+2), resultRow.DeferDays)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "K", idxRow+2), resultRow.DeferPaymentDay)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "L", idxRow+2), resultRow.BookingPayByDate)
	}
	buffer, _ := reportFile.WriteToBuffer()

	return nil, buffer.Bytes()
}
