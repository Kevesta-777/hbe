package bd

import (
	"roomres/repository"
"roomres/rrcontext"
)

type BdAction struct {
	Context *rrcontext.Context

	PriceLogRepository repository.IPriceLogRepository
	UserStatsRepository repository.IUserStatsRepository
	BdDateRepository repository.IBdDateRepository
	BdSupplierPerformanceRepository repository.IBdSupplierPerformanceRepository
	BdSupplierHotelPerformanceRepository repository.IBdSupplierHotelPerformanceRepository
}

func NewBdAction(context *rrcontext.Context) *BdAction {
	return &BdAction{
		Context:                 context,

		PriceLogRepository: context.RepositoryFactoryLog.CreatePriceLogRepository(),
		UserStatsRepository: context.RepositoryFactory.CreateUserStatsRepository(),
		BdDateRepository: context.RepositoryFactory.CreateBdDateRepository(),
		BdSupplierPerformanceRepository: context.RepositoryFactory.CreateBdSupplierPerformanceRepository(),
		BdSupplierHotelPerformanceRepository: context.RepositoryFactory.CreateBdSupplierHotelPerformanceRepository(),
	}
}

