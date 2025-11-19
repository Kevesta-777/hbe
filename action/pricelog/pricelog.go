package pricelog

import (
	"roomres/repository"
	"roomres/rrcontext"
)

type PriceLogAction struct {
	Context *rrcontext.Context

	PriceLogRepository repository.IPriceLogRepository
}

func NewPriceLogAction(context *rrcontext.Context) *PriceLogAction {
	return &PriceLogAction{
		Context:                 context,

		PriceLogRepository: context.RepositoryFactoryLog.CreatePriceLogRepository(),
	}
}
