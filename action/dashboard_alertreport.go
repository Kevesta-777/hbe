package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
)

type AlertReportAction struct {
	Context *rrcontext.Context

	AlertReportRepository         repository.IAlertReportRepository
	VerificationBookingRepository repository.IVerificationBookingRepository
	DashboardreportAction         *DashboardreportAction
}

func NewAlertReportAction(context *rrcontext.Context) *AlertReportAction {

	return &AlertReportAction{
		Context: context,

		AlertReportRepository:         context.RepositoryFactory.CreateAlertReportRepository(),
		VerificationBookingRepository: context.RepositoryFactory.CreateVerificationBookingRepository(),
		DashboardreportAction:         NewDashboardreportAction(context),
	}
}

func (m *AlertReportAction) GetAlertReport() *model.AlertReport {
	n_agoda_mismatchs := 0
	dashboardReport := m.DashboardreportAction.GetByType(1)
	if dashboardReport != nil && dashboardReport.ReportData != nil {
		rows := dashboardReport.ReportData.Rows
		n_agoda_mismatchs = len(rows)
	}

	n_verified_bookings := 0
	verified_bookings, total, err := m.VerificationBookingRepository.List(10, 0, false)
	if verified_bookings != nil && err == nil {
		n_verified_bookings = total
	}

	numBookings := &model.AlertReport{
		BookingsInNewToday:              m.AlertReportRepository.GetBookingsInNewToday(),
		BookingsWithNoPaidDate:          m.AlertReportRepository.GetBookingsWithNoPaidDate(),
		HeldBookingsFailingToCancel:     m.AlertReportRepository.GetHeldBookingsFailingToCancel(),
		DeferredBookingsPastPaymentDate: m.AlertReportRepository.GetDeferredBookingsPastPaymentDate(),
		AgodaMismatchBookingsToday:      n_agoda_mismatchs,
		DuplicateBookingsToCheck:        m.AlertReportRepository.GetDuplicateBookingsToCheck(),
		MappingErrorsSentByVervotech:    n_verified_bookings,
	}

	return numBookings
}
