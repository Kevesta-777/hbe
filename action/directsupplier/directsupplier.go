package directsupplier

import (
	"roomres/repository"
	"roomres/rrcontext"
)

type DirectSupplierAction struct {
	Context *rrcontext.Context

	DsRoomRepository             repository.IDsRoomRepository
	DsAvailabilityRepository     repository.IDsAvailabilityRepository
	DsRateRepository             repository.IDsRateRepository
	DsAvailabilityUsedRepository repository.IDsAvailabilityUsedRepository
}

func NewDirectSupplierAction(context *rrcontext.Context) *DirectSupplierAction {

	return &DirectSupplierAction{
		Context: context,

		DsRoomRepository:             context.RepositoryFactory.CreateDsRoomRepository(),
		DsAvailabilityRepository:     context.RepositoryFactory.CreateDsAvailabilityRepository(),
		DsRateRepository:             context.RepositoryFactory.CreateDsRateRepository(),
		DsAvailabilityUsedRepository: context.RepositoryFactory.CreateDsAvailabilityUsedRepository(),
	}
}

func NewDirectSupplierActionFromProvider(repositoryFactory *repository.RepositoryFactory) *DirectSupplierAction {

	return &DirectSupplierAction{
		DsRoomRepository:             repositoryFactory.CreateDsRoomRepository(),
		DsAvailabilityRepository:     repositoryFactory.CreateDsAvailabilityRepository(),
		DsRateRepository:             repositoryFactory.CreateDsRateRepository(),
		DsAvailabilityUsedRepository: repositoryFactory.CreateDsAvailabilityUsedRepository(),
	}
}
