package action

import (
	"roomres/action/attraction"
	"roomres/action/email"
	"roomres/hbemodels"
	"roomres/holidaytaxis"
	"roomres/repository"
	"roomres/rrcontext"
)

type ItineraryTickerAction struct {
	Context          *rrcontext.Context
	HbeClient        *hbemodels.HbeClient
	HolidayTaxClient *holidaytaxis.HolidayTaxClient

	ItineraryAction  *ItineraryAction
	AttractionAction *attraction.AttractionAction
	EmailAction      *email.EmailAction

	BookingRepository          repository.IBookingRepository
	TransferBookingRepository  repository.ITransferBookingRepository
	BookingItineraryRepository repository.IBookingItineraryRepository
	AgencyRepository           repository.IAgencyRepository
}

func NewItineraryTickerAction(context *rrcontext.Context) *ItineraryTickerAction {
	htProfile := context.Profile.GetVariableValueOrEmpty(repository.HolidayTaxisSettingsEnum)

	return &ItineraryTickerAction{
		Context:          context,
		HbeClient:        hbemodels.NewHbeClientWithDefaults(context),
		HolidayTaxClient: holidaytaxis.NewTransferBookingProviderByDbProfile(htProfile, context.Log),

		ItineraryAction:  NewItineraryAction(context),
		AttractionAction: attraction.NewAttractionAction(context),
		EmailAction:      email.NewEmailAction(context),

		BookingRepository:          context.RepositoryFactory.CreateBookingRepository(),
		TransferBookingRepository:  context.RepositoryFactory.CreateTransferBookingRepository(),
		BookingItineraryRepository: context.RepositoryFactory.CreateBookingItineraryRepository(),
		AgencyRepository:           context.RepositoryFactory.CreateAgencyRepository(),
	}
}
