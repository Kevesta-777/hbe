package action

import (
	"roomres/hbemodels"
	"roomres/holidaytaxis"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"time"
)

type PriceChangeLogAction struct {
	Context                  *rrcontext.Context
	HbeClient                *hbemodels.HbeClient
	HolidayTaxClient         *holidaytaxis.HolidayTaxClient
	PriceChangeLogRepository repository.IPriceChangeLogRepository
	Log                      utils.ILog
}

func NewPriceChangeLogAction(context *rrcontext.Context) *PriceChangeLogAction {
	return &PriceChangeLogAction{
		Context:                  context,
		HbeClient:                hbemodels.NewHbeClientWithDefaults(context),
		PriceChangeLogRepository: context.RepositoryFactory.CreatePriceChangeLogRepository(),

		Log: context.Log,
	}
}
func (m *PriceChangeLogAction) LogPriceChange(priceLogRequest *model.PriceLogRequest) error {

	priceChangeLog := &repository.PriceChangeLog{
		UserId:              priceLogRequest.UserId,
		TypeId:              priceLogRequest.TypeId,
		ProviderId:          priceLogRequest.ProviderId,
		PriceChangeActionId: priceLogRequest.ActionId,
		NewRate:             priceLogRequest.NewRate,
		OriginalRate:        priceLogRequest.OriginalRate,
		CreatedAt:           time.Now(),
	}

	m.PriceChangeLogRepository.Save(priceChangeLog)

	return nil
}
