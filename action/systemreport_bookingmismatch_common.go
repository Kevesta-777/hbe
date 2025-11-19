package action

import (
	"fmt"
	"math"
	"os"
	"roomres/action/email"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	. "github.com/ahmetb/go-linq"
)

func (m *SystemReportAction) GetBookingStatusName(status int) string {
	var result string = "UNEXPECTED"

	statusNameIndexMap := map[int]string{
		repository.BookingStatusNew:                       "NEW",
		repository.BookingStatusConfirmed:                 "CONFIRMED",
		repository.BookingStatusCancelled:                 "CANCELLED",
		repository.BookingStatusItineraryDraft:            "DRAFT",
		repository.BookingStatusItineraryDeleted:          "DELETED",
		repository.BookingStatusItineraryDraftUnavailable: "DRAFT UNAVAILABLE",
		repository.BookingStatusItineraryDraftExpired:     "DRAFT EXPIRED",
		repository.BookingStatusItineraryHold:             "HOLD",
		repository.BookingStatusItineraryHoldNew:          "HOLD NEW",
		repository.BookingStatusItineraryHoldCancel:       "HOLD CANCEL",
		repository.BookingStatusItineraryDeferred:         "DEFERRED",
		repository.BookingStatusItineraryDeferredNew:      "DEFERRED NEW",
	}

	if _, ok := statusNameIndexMap[status]; ok {
		result = statusNameIndexMap[status]
	}

	return result
}

func (m *SystemReportAction) SendListBookingReportRequests(requests []*models.BookingReportRequest) *models.BookingReportResponse {
	closableChannel := utils.NewClosableChannel()
	var responses []*models.BookingReportResponse

	var i int = 0
	var maxBatches int = 3

	if len(requests) < maxBatches {
		maxBatches = len(requests)
	}

	for i < maxBatches {
		go m.SendListBookingReportRequestChannel(closableChannel, requests[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = 5000

	for len(responses) < len(requests) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			responses = append(responses, response.(*models.BookingReportResponse))
		case <-time.After(time.Duration(float64(time.Second) * remaining)):
			break
		}

		time2 := time.Now()
		duration := time2.Sub(time1)

		totalTime = time.Duration(float64(time.Second) * (totalTime.Seconds() + duration.Seconds()))

		if totalTime.Seconds() >= float64(smartTimeout) {
			closableChannel.Close()
			break
		}

		if i < len(requests) {
			go m.SendListBookingReportRequestChannel(closableChannel, requests[i])
			i++
		}
	}

	//fmt.Printf("RESTEL SendSearchRequest %d - %d\n", len(searchRequests), len(responses))

	combinedResponse := &models.BookingReportResponse{
		Bookings: []*models.BookingReport{},
	}

	for _, response := range responses {

		if response != nil && response.Bookings != nil {
			for _, booking := range response.Bookings {
				//check duplicate
				counter := From(combinedResponse.Bookings).Where(func(item interface{}) bool {
					return item.(*models.BookingReport).Ref == booking.Ref
				}).Count()
				if counter == 0 {
					combinedResponse.Bookings =
						append(
							combinedResponse.Bookings,
							booking,
						)
				}
			}
		}
	}

	return combinedResponse
}

func (m *SystemReportAction) SendListBookingReportRequestChannel(closableChannel *utils.ClosableChannel, reportRequest *models.BookingReportRequest) {

	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	reportResponse := m.HbeClient.SendListBookingReportRequest(reportRequest)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- reportResponse
	})
}

func (m *SystemReportAction) GenerateCommonBookingMismatchReport(
	dashboardReportTypeId int,
	toDate time.Time,
	numDaysBack int,
	numDaysStep int,
	providerId int,
	providerReportName string,
	isMismatch func(rrBooking *repository.Booking, booking *models.BookingReport) bool,
	isMissingMismatch func(booking *models.BookingReport) bool) []*model.AgodaMismatchReport {

	providerReportNameCap := strings.ToUpper(providerReportName)

	fromDate := toDate.AddDate(0, 0, numDaysBack*(-1))
	bookingReportRequests := []*models.BookingReportRequest{}

	for idx := 0; idx < int(math.Ceil(float64(numDaysBack)/float64(numDaysStep))); idx++ {
		fromIdx := idx * numDaysStep
		toIdx := int(math.Min(float64(fromIdx+numDaysStep), float64(numDaysBack)))
		bookingReportRequest := &models.BookingReportRequest{
			BaseRequest: models.BaseRequest{
				AgencyId:   m.Context.Agency.Id,
				ProviderId: providerId,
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
			var roomResBooking *repository.Booking
			if utils.IsFuzzyBookingRef(providerId) {
				roomResBooking = m.BookingRepository.GetBySupplierRefFuzzy(providerId, booking.Ref)
			} else {
				roomResBooking = m.BookingRepository.GetBySupplierRef(providerId, booking.Ref)
			}
			if roomResBooking == nil {

				if !isMissingMismatch(booking) {
					continue
				}

				report = append(report, &model.AgodaMismatchReport{
					BookingId:      "NOT FOUND",
					BookingRef:     booking.Ref,
					Status:         "-",
					SupplierStatus: booking.StatusRaw,
					Price:          0,
					AgodaPrice:     booking.Total,
					BookingDate:    booking.BookingDate.Format(utils.LayoutYYYYMMDD),
					AgodaUrl:       booking.SupplierBookingUrl,
				})

			} else {
				//check if status is mismatch

				if !isMismatch(roomResBooking, booking) {
					continue
				}

				report = append(report, &model.AgodaMismatchReport{
					BookingId:      utils.ConvertIntToString(roomResBooking.BookingId),
					BookingRef:     booking.Ref,
					Status:         m.GetBookingStatusName(roomResBooking.Status),
					SupplierStatus: booking.StatusRaw,
					Price:          roomResBooking.ProviderTotal,
					AgodaPrice:     booking.Total,
					BookingDate:    booking.BookingDate.Format(utils.LayoutYYYYMMDD),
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
				Id:           dashboardReportTypeId,
				ReportTypeId: dashboardReportTypeId,
				ReportData: &repository.DashboardReportData{
					ReportTypeId: dashboardReportTypeId,
					Cols: []*repository.DashboardReportColumn{
						&repository.DashboardReportColumn{
							DisplayName: "BOOKING ID",
						},
						&repository.DashboardReportColumn{
							DisplayName: fmt.Sprintf("%s BOOKING REF", providerReportNameCap),
						},
						&repository.DashboardReportColumn{
							DisplayName: "ROOM-RES STATUS",
						},
						&repository.DashboardReportColumn{
							DisplayName: fmt.Sprintf("%s BOOKING STATUS", providerReportNameCap),
						},
						&repository.DashboardReportColumn{
							DisplayName: "ROOM-RES PRICE",
						},
						&repository.DashboardReportColumn{
							DisplayName: fmt.Sprintf("%s PRICE", providerReportNameCap),
						},
						&repository.DashboardReportColumn{
							DisplayName: "BOOKING DATE",
						},
						&repository.DashboardReportColumn{
							DisplayName: fmt.Sprintf("%s BOOKING LINK", providerReportNameCap),
						},
					},
					Rows: rows,
				},
				ReportName: fmt.Sprintf("%s Mismatch Report", providerReportName),
			}

			m.DashbaordReportRepository.Save(dashboardReport)

			//send email
			emailAddress := &utils.EmailAddress{}
			emailAddress.Email = os.Getenv("ROOMRES_AU_SUPPORT_EMAIL")
			emailAddress.Name = os.Getenv("ROOMRES_AU_BOOKING_EMAIL_NAME")
			emailFrom := emailAddress
			toEmails := utils.ReadEmailsFromConfig(os.Getenv("ROOMRES_SYSTEM_REPORT"))
			emailTos := utils.ConvertToEmailAddresses(toEmails)

			subject := fmt.Sprintf("Last 30 days %s Mismatch Booking Report", providerReportName)
			err, content := m.CreateMismatchBookingReportCommon(providerReportName, report)

			if err == nil {
				//email content
				template := resource.CreateEmailGenericMismatchReportTemplate()

				var data struct {
					Reports        []*model.AgodaMismatchReport
					FromDate       string
					ToDate         string
					TotalCount     int
					ResourceHelper *resource.ResourceHelper

					ProviderReportName    string
					ProviderReportNameCap string
				}

				data.Reports = report
				data.FromDate = fromDate.Format(utils.LayoutDD_Month_YYYY)
				data.ToDate = toDate.Format(utils.LayoutDD_Month_YYYY)
				data.TotalCount = len(report)

				data.ProviderReportName = providerReportName
				data.ProviderReportNameCap = providerReportNameCap

				output, _ := email.ExecuteTemplate(template, &data)

				//attachment
				excelAttachments := []*utils.EmailAttachment{}

				if content != nil {
					excelAttachments = append(excelAttachments,
						&utils.EmailAttachment{
							Type:      "application/octet-stream",
							Name:      fmt.Sprintf("%s booking mismatch report.xlsx", strings.ToLower(providerReportName)),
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

func (m *SystemReportAction) CreateMismatchBookingReportCommon(providerReportName string, reports []*model.AgodaMismatchReport) (error, []byte) {

	providerReportNameCap := strings.ToUpper(providerReportName)

	reportFile := excelize.NewFile()
	// Create a new sheet.
	reportFile.NewSheet("Sheet1")
	// header

	reportFile.SetCellValue("Sheet1", "A1", "BOOKING ID")
	reportFile.SetCellValue("Sheet1", "B1", fmt.Sprintf("%s BOOKING REF", providerReportNameCap))
	reportFile.SetCellValue("Sheet1", "C1", "ROOM-RES STATUS")
	reportFile.SetCellValue("Sheet1", "D1", fmt.Sprintf("%s STATUS", providerReportNameCap))
	reportFile.SetCellValue("Sheet1", "E1", "ROOM-RES PRICE")
	reportFile.SetCellValue("Sheet1", "F1", fmt.Sprintf("%s PRICE", providerReportNameCap))
	reportFile.SetCellValue("Sheet1", "G1", "BOOKING DATE")
	reportFile.SetCellValue("Sheet1", "G1", fmt.Sprintf("%s BOOKING LINK", providerReportNameCap))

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
