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
)

func (m *SystemReportAction) GenerateHotelbedsBookingMismatchReport(toDate time.Time, numDaysBack int) []*model.AgodaMismatchReport {

	return m.GenerateCommonBookingMismatchReport(
		repository.DashboardReportType_HotelbedsMismatch,
		toDate,
		numDaysBack,
		5,
		models.Hotelbeds,
		"Hotelbeds",
		func(rrBooking *repository.Booking, booking *models.BookingReport) bool {

			if rrBooking.Status == repository.BookingStatusItineraryTMP || rrBooking.Status == repository.BookingStatusItineraryReadyToAutoCancel {
				return false
			}

			if (booking.StatusRaw == "CONFIRMED") &&
				(rrBooking.Status == repository.BookingStatusConfirmed ||
					rrBooking.Status == repository.BookingStatusItineraryHold ||
					rrBooking.Status == repository.BookingStatusItineraryHoldNew ||
					rrBooking.Status == repository.BookingStatusDeferredConfirmed) {

				//same status
				return false
			}

			if (booking.StatusRaw == "CANCELLED") &&
				(rrBooking.Status != repository.BookingStatusConfirmed &&
					rrBooking.Status != repository.BookingStatusItineraryHold &&
					rrBooking.Status != repository.BookingStatusItineraryHoldNew &&
					rrBooking.Status != repository.BookingStatusDeferredConfirmed) {

				return false
			}

			if (booking.StatusRaw == "CONFIRMED") &&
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

func (m *SystemReportAction) GenerateHotelbedsCommonBookingMismatchReport(
	dashboardReportTypeId int,
	toDate time.Time,
	numDaysBack int,
	providerId int,
	providerReportName string,
	isMismatch func(rrBooking *repository.Booking, booking *models.BookingReport) bool) []*model.AgodaMismatchReport {

	providerReportNameCap := strings.ToUpper(providerReportName)

	fromDate := toDate.AddDate(0, 0, numDaysBack*(-1))
	bookingReportRequests := []*models.BookingReportRequest{}

	for idx := 1; idx < int(math.Ceil(float64(numDaysBack)/float64(5.0))); idx++ {
		fromIdx := idx * 5
		toIdx := int(math.Min(float64(fromIdx+5), float64(numDaysBack)))

		bookingReportRequest := &models.BookingReportRequest{
			BaseRequest: models.BaseRequest{
				AgencyId:   m.Context.Agency.Id,
				ProviderId: providerId,
			},
			BookingDateFrom:  fromDate.AddDate(0, 0, fromIdx),
			BookingDateTo:    fromDate.AddDate(0, 0, toIdx),
			BookingIndexFrom: 1,
		}

		bookingReportRequests = append(bookingReportRequests, bookingReportRequest)
	}

	bookingReportResponse := m.SendListBookingReportRequests(bookingReportRequests)
	report := []*model.AgodaMismatchReport{}
	if bookingReportResponse != nil && bookingReportResponse.Bookings != nil {
		fmt.Println("result count", len(bookingReportResponse.Bookings))

		for _, booking := range bookingReportResponse.Bookings {
			roomResBooking := m.BookingRepository.GetBySupplierRef(providerId, booking.Ref)
			if roomResBooking == nil {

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
