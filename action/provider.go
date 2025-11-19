package action

import (
	"roomres/model"
	"roomres/rrcontext"

	"roomres/repository"
)

type ProviderAction struct {
	Context            *rrcontext.Context
	ProviderRepository repository.IProviderRepository
}

func NewProviderAction(context *rrcontext.Context) *ProviderAction {

	return &ProviderAction{
		Context:            context,
		ProviderRepository: context.RepositoryFactory.CreateProviderRepository(),
	}
}

func (m ProviderAction) UpdateStatusProvider(request *model.UpdateProviderStatusRequest) bool {

	providerId := request.ProviderId
	enableStatus := request.EnableStatus
	code := request.CountryCode
	res := m.ProviderRepository.UpdateProviderStatus(providerId, code, enableStatus)
	return res
}
