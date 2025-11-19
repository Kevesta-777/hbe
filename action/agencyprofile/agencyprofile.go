package agencyprofile

import (
	"roomres/action"
	"roomres/action/email"
	"roomres/repository"
	"roomres/rrcontext"
)

type AgencyProfileAction struct {
	Context *rrcontext.Context

	UserRepository              repository.IUserRepository
	AgencyRepository            repository.IAgencyRepository
	PaymentMethodRepository     repository.IPaymentMethodRepository
	AgencyInviteCodeRepository  repository.IAgencyInviteCodeRepository
	UserSavedSearchesRepository repository.IUserSavedSearchesRepository
	CountrySimpleRepository     repository.ICountrySimpleRepository
	CountryStateRepository      repository.ICountryStateRepository
	UserRoleRepository          repository.IUserRoleRepository
	MarketChannelRepository     repository.IMarketingChannelRepository
	AgencyBuyingGroupRepository repository.IAgencyBuyingGroupRepository
	AgencyTypeRepository        repository.IAgencyTypeRepository

	PaymentAction   *action.PaymentAction
	EmailAction     *email.EmailAction
	HbeSearchAction *action.HbeSearchAction
	AuthAction      *action.AuthAction
}

func NewAgencyProfileAction(context *rrcontext.Context) *AgencyProfileAction {
	return &AgencyProfileAction{
		Context: context,

		UserRepository:              context.RepositoryFactory.CreateUserRepository(),
		AgencyRepository:            context.RepositoryFactory.CreateAgencyRepository(),
		PaymentMethodRepository:     context.RepositoryFactory.CreatePaymentMethodRepository(),
		AgencyInviteCodeRepository:  context.RepositoryFactory.CreateAgencyInviteCodeRepository(),
		UserSavedSearchesRepository: context.RepositoryFactory.CreateUserSavedSearchesRepository(),
		CountrySimpleRepository:     context.RepositoryFactory.CreateCountrySimpleRepository(),
		CountryStateRepository:      context.RepositoryFactory.CreateCountryStateRepository(),
		UserRoleRepository:          context.RepositoryFactory.CreateUserRoleRepository(),
		MarketChannelRepository:     context.RepositoryFactory.CreateMarketingChannelRepository(),
		AgencyBuyingGroupRepository: context.RepositoryFactory.CreateAgencyBuyingGroupRepository(),
		AgencyTypeRepository:        context.RepositoryFactory.CreateAgencyTypeRepository(),

		PaymentAction:   action.NewPaymentAction(context),
		EmailAction:     email.NewEmailAction(context),
		HbeSearchAction: action.NewHbeSearchAction(context),
		AuthAction:      action.NewAuthAction(context),
	}
}
