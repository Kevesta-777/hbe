package provideractivitylog

import (
	"roomres/repository"
	"roomres/rrcontext"
)

type ProviderActivityLogAction struct {
	Context *rrcontext.Context

	ProviderActivityLogRepository repository.IProviderActivityLogRepository
}

func NewProviderActivityLogAction(context *rrcontext.Context) *ProviderActivityLogAction {
	return &ProviderActivityLogAction{
		Context: context,

		ProviderActivityLogRepository: context.RepositoryFactoryLog.CreateProviderActivityLogRepository(),
	}
}
