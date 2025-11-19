package multitour

import (
	"roomres/action/gst"
	"roomres/action/loyalty"
	"roomres/action/margin"
	"roomres/bokun"

	"roomres/rrcontext"

	"roomres/repository"
	//. "github.com/ahmetb/go-linq"
)

const (
	MultiTourProviderId  int     = 24
	MultiTourDepositRate float32 = 0.1
)

type MultiTourAction struct {
	Context *rrcontext.Context

	MarginAction                   *margin.MarginAction
	LoyaltyAction                  *loyalty.LoyaltyAction
	GstAction                      *gst.GstAction
	AgencyRepository               repository.IAgencyRepository
	UserRepository                 repository.IUserRepository
	ExchangeRateRepository         repository.IExchangeRateRepository
	BookingRepository              repository.IBookingRepository
	MultitourDestinationRepository repository.IMultitourDestinationRepository
	MultitourCityRepository        repository.IMultitourCityRepository

	BokunApiClient *bokun.BokunApiClient
}

func NewMultiTourAction(context *rrcontext.Context) *MultiTourAction {
	return &MultiTourAction{
		Context:                        context,
		AgencyRepository:               context.RepositoryFactory.CreateAgencyRepository(),
		UserRepository:                 context.RepositoryFactory.CreateUserRepository(),
		BookingRepository:              context.RepositoryFactory.CreateBookingRepository(),
		ExchangeRateRepository:         context.RepositoryFactory.CreateExchangeRateRepository(),
		MultitourDestinationRepository: context.RepositoryFactory.CreateMultitourDestinationRepository(),
		MultitourCityRepository:        context.RepositoryFactory.CreateMultitourCityRepository(),

		BokunApiClient: bokun.NewBokunApiBookingProvider(context),

		MarginAction:  margin.NewMarginAction(context),
		LoyaltyAction: loyalty.NewLoyaltyAction(context),
		GstAction:     gst.NewGstAction(context),
	}
}
