package action

import (
	"roomres/action/email"
	"roomres/hbemodels"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
)

type SystemReportAction struct {
	Context     *rrcontext.Context
	HbeClient   *hbemodels.HbeClient
	EmailClient *utils.EmailClient

	BookingRepository         repository.IBookingRepository
	DashbaordReportRepository repository.IDashboardReportRepository

	EmailAction *email.EmailAction
}

func NewSystemReportAction(context *rrcontext.Context) *SystemReportAction {
	return &SystemReportAction{
		Context:     context,
		HbeClient:   hbemodels.NewHbeClientWithDefaults(context),
		EmailClient: utils.NewEmailClient(),

		BookingRepository:         context.RepositoryFactory.CreateBookingRepository(),
		DashbaordReportRepository: context.RepositoryFactory.CreateDashbaordReportRepository(),
		EmailAction:               email.NewEmailAction(context),
	}
}
