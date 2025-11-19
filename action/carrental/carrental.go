package carrental

import (
	"roomres/action/gst"
	"roomres/action/loyalty"
	"roomres/action/margin"
	"roomres/carrental"

	"roomres/rrcontext"

	"roomres/repository"
	//. "github.com/ahmetb/go-linq"
)

const (
	CarRentalProviderId int = 22
)

type CarRentalAction struct {
	Context *rrcontext.Context

	MarginAction                *margin.MarginAction
	LoyaltyAction               *loyalty.LoyaltyAction
	GstAction                   *gst.GstAction
	CarRentalLocationRepository repository.ICarRentalLocationRepository
	AgencyRepository            repository.IAgencyRepository
	UserRepository              repository.IUserRepository
	BookingRepository           repository.IBookingRepository
	ExchangeRateRepository      repository.IExchangeRateRepository

	CarRentalClient *carrental.CarRentalClient
}

func NewCarRentalAction(context *rrcontext.Context) *CarRentalAction {
	return &CarRentalAction{
		Context:                     context,
		CarRentalLocationRepository: context.RepositoryFactory.CreateCarRentalLocationRepository(),
		AgencyRepository:            context.RepositoryFactory.CreateAgencyRepository(),
		UserRepository:              context.RepositoryFactory.CreateUserRepository(),
		BookingRepository:           context.RepositoryFactory.CreateBookingRepository(),
		ExchangeRateRepository:      context.RepositoryFactory.CreateExchangeRateRepository(),

		CarRentalClient: carrental.NewCarRentalBookingProvider(context),

		MarginAction:  margin.NewMarginAction(context),
		LoyaltyAction: loyalty.NewLoyaltyAction(context),
		GstAction:     gst.NewGstAction(context),
	}
}

func (m *CarRentalAction) SearchCarRentalLocation(query string) []*repository.CarRentalLocation {

	return m.CarRentalLocationRepository.Search(query)
}

func (m *CarRentalAction) GetCarRentalLocation(id int) *repository.CarRentalLocation {

	return m.CarRentalLocationRepository.Get(id)
}
