package action

import (
	"math"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *SystemReportAction) GenerateAgodaBookingMismatchReport(toDate time.Time, numDaysBack int) []*model.AgodaMismatchReport {

	return m.GenerateCommonBookingMismatchReport(
		repository.DashboardReportType_AgodaMismatch,
		utils.AdjustYMD(toDate),
		numDaysBack,
		1,
		models.Agoda,
		"Agoda",
		func(rrBooking *repository.Booking, booking *models.BookingReport) bool {

			if rrBooking.Status == repository.BookingStatusItineraryTMP || rrBooking.Status == repository.BookingStatusItineraryReadyToAutoCancel {
				return false
			}

			if (booking.StatusRaw == "BookingCharged" ||
				booking.StatusRaw == "BookingConfirmed" ||
				booking.StatusRaw == "Departed") &&
				(rrBooking.Status == repository.BookingStatusConfirmed ||
					rrBooking.Status == repository.BookingStatusItineraryHold ||
					rrBooking.Status == repository.BookingStatusItineraryHoldNew ||
					rrBooking.Status == repository.BookingStatusDeferredConfirmed) {
				//same status
				return false
			}

			if (booking.StatusRaw == "BookingCancelledByCustomer" ||
				booking.StatusRaw == "BookingCancelled") &&
				(rrBooking.Status != repository.BookingStatusConfirmed &&
					rrBooking.Status != repository.BookingStatusItineraryHold &&
					rrBooking.Status != repository.BookingStatusItineraryHoldNew &&
					rrBooking.Status != repository.BookingStatusDeferredConfirmed) {

				return false
			}

			if (booking.StatusRaw == "BookingCharged" ||
				booking.StatusRaw == "BookingConfirmed" ||
				booking.StatusRaw == "Departed") &&
				(rrBooking.Status == repository.BookingStatusCancelledWithCharges) {

				if math.Abs(float64(rrBooking.ProviderTotal-booking.Total)) < float64(rrBooking.ProviderTotal/100.0) {

					return false
				}
			}

			return true
		},
		func(booking *models.BookingReport) bool {

			return true
		},
	)
}

/*
func (m *SystemReportAction) GenerateAgodaBookingMismatchReport_old(toDate time.Time, numDaysBack int) []*model.AgodaMismatchReport {

	fromDate := toDate.AddDate(0, 0, numDaysBack*(-1))
	bookingReportRequests := []*models.BookingReportRequest{}

	for idx := 0; idx < int(math.Ceil(float64(numDaysBack)/float64(5.0))); idx++ {
		fromIdx := idx * 5
		toIdx := int(math.Min(float64(fromIdx+5), float64(numDaysBack)))
		bookingReportRequest := &models.BookingReportRequest{
			BaseRequest: models.BaseRequest{
				AgencyId:   m.Context.Agency.Id,
				ProviderId: models.Agoda,
			},
			BookingDateFrom: fromDate.AddDate(0, 0, fromIdx),
			BookingDateTo:   fromDate.AddDate(0, 0, toIdx),
		}

		bookingReportRequests = append(bookingReportRequests, bookingReportRequest)
	}

	bookingReportResponse := m.SendListBookingReportRequests(bookingReportRequests)
	report := []*model.AgodaMismatchReport{}
	if bookingReportResponse != nil && bookingReportResponse.Bookings != nil {
		fmt.Println("result count", len(bookingReportResponse.Bookings))

		for _, booking := range bookingReportResponse.Bookings {
			roomResBooking := m.BookingRepository.GetBySupplierRef(models.Agoda, booking.Ref)
			if roomResBooking == nil {
				report = append(report, &model.AgodaMismatchReport{
					BookingId:      "NOT FOUND",
					BookingRef:     booking.Ref,
					Status:         "-",
					SupplierStatus: booking.StatusRaw,
					Price:          0,
					AgodaPrice:     booking.Total,
					BookingDate:    booking.BookingDate.Format("2006-01-02"),
					AgodaUrl:       booking.SupplierBookingUrl,
				})
			} else {
				//check if status is mismatch
				if (booking.StatusRaw == "BookingCharged" ||
					booking.StatusRaw == "BookingConfirmed" ||
					booking.StatusRaw == "Departed") &&
					(roomResBooking.Status == repository.BookingStatusConfirmed ||
						roomResBooking.Status == repository.BookingStatusItineraryHold ||
						roomResBooking.Status == repository.BookingStatusItineraryHoldNew ||
						roomResBooking.Status == repository.BookingStatusDeferredConfirmed) {
					//same status
					continue
				}

				if (booking.StatusRaw == "BookingCancelledByCustomer" ||
					booking.StatusRaw == "BookingCancelled") &&
					(roomResBooking.Status != repository.BookingStatusConfirmed &&
						roomResBooking.Status != repository.BookingStatusItineraryHold &&
						roomResBooking.Status != repository.BookingStatusItineraryHoldNew &&
						roomResBooking.Status != repository.BookingStatusDeferredConfirmed) {
					continue
				}

				if (booking.StatusRaw == "BookingCharged" ||
					booking.StatusRaw == "BookingConfirmed" ||
					booking.StatusRaw == "Departed") &&
					(roomResBooking.Status == repository.BookingStatusCancelledWithCharges) {

					if math.Abs(float64(roomResBooking.ProviderTotal-booking.Total)) < float64(roomResBooking.ProviderTotal/100.0) {
						continue
					}
				}

				report = append(report, &model.AgodaMismatchReport{
					BookingId:      utils.ConvertIntToString(roomResBooking.BookingId),
					BookingRef:     booking.Ref,
					Status:         m.GetBookingStatusName(roomResBooking.Status),
					SupplierStatus: booking.StatusRaw,
					Price:          roomResBooking.ProviderTotal,
					AgodaPrice:     booking.Total,
					BookingDate:    booking.BookingDate.Format("2006-01-02"),
					AgodaUrl:       booking.SupplierBookingUrl,
				})
			}
		}

		if len(report) > 0 {
			//save to table
			rows := []*repository.DashboardReportRow{}
			for _, resultRow := range report {
				rows = append(rows, &repository.DashboardReportRow{
					Values: []string{
						resultRow.BookingId,
						resultRow.BookingRef,
						resultRow.Status,
						resultRow.SupplierStatus,
						utils.ConvertFloat32ToString(resultRow.Price),
						utils.ConvertFloat32ToString(resultRow.AgodaPrice),
						resultRow.BookingDate,
						resultRow.AgodaUrl,
					},
				})
			}
			dashboardReport := &repository.DashboardReport{
				ReportTypeId: repository.DashboardReportType_AgodaMismatch,
				ReportData: &repository.DashboardReportData{
					ReportTypeId: repository.DashboardReportType_AgodaMismatch,
					Cols: []*repository.DashboardReportColumn{
						&repository.DashboardReportColumn{
							DisplayName: "BOOKING ID",
						},
						&repository.DashboardReportColumn{
							DisplayName: "AGODA BOOKING REF",
						},
						&repository.DashboardReportColumn{
							DisplayName: "ROOM-RES STATUS",
						},
						&repository.DashboardReportColumn{
							DisplayName: "AGODA STATUS",
						},
						&repository.DashboardReportColumn{
							DisplayName: "ROOM-RES PRICE",
						},
						&repository.DashboardReportColumn{
							DisplayName: "AGODA PRICE",
						},
						&repository.DashboardReportColumn{
							DisplayName: "BOOKING DATE",
						},
						&repository.DashboardReportColumn{
							DisplayName: "AGODA BOOKING LINK",
						},
					},
					Rows: rows,
				},
				ReportName: "Agoda Mismatch Report",
			}

			m.DashbaordReportRepository.Save(dashboardReport)

			//send email
			emailAddress := &utils.EmailAddress{}
			emailAddress.Email = os.Getenv("ROOMRES_AU_SUPPORT_EMAIL")
			emailAddress.Name = os.Getenv("ROOMRES_AU_BOOKING_EMAIL_NAME")
			emailFrom := emailAddress
			toEmails := utils.ReadEmailsFromConfig(os.Getenv("ROOMRES_SYSTEM_REPORT"))
			emailTos := utils.ConvertToEmailAddresses(toEmails)

			subject := fmt.Sprintf("Last 30 days Agoda Mismatch Booking Report")
			err, content := m.CreateMismatchBookingReport(report)

			if err == nil {
				//email content
				template := resource.CreateEmailAgodaMismatchReportTemplate()

				var data struct {
					Reports        []*model.AgodaMismatchReport
					FromDate       string
					ToDate         string
					TotalCount     int
					ResourceHelper *resource.ResourceHelper
				}

				data.Reports = report
				data.FromDate = fromDate.Format("02-Jan-2006")
				data.ToDate = toDate.Format("02-Jan-2006")
				data.TotalCount = len(report)

				output, _ := email.ExecuteTemplate(template, &data)

				//attachment
				excelAttachments := []*utils.EmailAttachment{}

				if content != nil {
					excelAttachments = append(excelAttachments,
						&utils.EmailAttachment{
							Type:      "application/octet-stream",
							Name:      "agoda booking mismatch report.xlsx",
							ContentId: "BookingMismatchReport",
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

	return report
}

func (m *SystemReportAction) CreateMismatchBookingReport(reports []*model.AgodaMismatchReport) (error, []byte) {
	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header

	reportFile.SetCellValue("Sheet1", "A1", "BOOKING ID")
	reportFile.SetCellValue("Sheet1", "B1", "AGODA BOOKING REF")
	reportFile.SetCellValue("Sheet1", "C1", "ROOM-RES STATUS")
	reportFile.SetCellValue("Sheet1", "D1", "AGODA STATUS")
	reportFile.SetCellValue("Sheet1", "E1", "ROOM-RES PRICE")
	reportFile.SetCellValue("Sheet1", "F1", "AGODA PRICE")
	reportFile.SetCellValue("Sheet1", "G1", "BOOKING DATE")
	reportFile.SetCellValue("Sheet1", "G1", "AGODA BOOKING LINK")

	// values
	for idxRow, resultRow := range reports {
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "A", idxRow+2), resultRow.BookingId)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "B", idxRow+2), resultRow.BookingRef)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "C", idxRow+2), resultRow.Status)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "D", idxRow+2), resultRow.SupplierStatus)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "E", idxRow+2), resultRow.Price)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "F", idxRow+2), resultRow.AgodaPrice)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "G", idxRow+2), resultRow.BookingDate)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("%s%d", "H", idxRow+2), resultRow.AgodaUrl)
	}
	buffer, _ := reportFile.WriteToBuffer()

	return nil, buffer.Bytes()
}

*/
