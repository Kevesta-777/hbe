package action

import (
	"roomres/model"
	"roomres/model/agencyprofile"
	"roomres/rrcontext"

	"roomres/repository"
)

type SearchRestrictionRuleAction struct {
	Context *rrcontext.Context

	SearchRestrictionRuleRepository repository.ISearchRestrictionRuleRepository
	CountrySimpleRepository         repository.ICountrySimpleRepository
	ProviderRepository              repository.IProviderRepository
	ProfileRepository               repository.IProfileRepository
}

func NewSearchRestrictionRuleAction(context *rrcontext.Context) *SearchRestrictionRuleAction {

	return &SearchRestrictionRuleAction{
		Context:                         context,
		CountrySimpleRepository:         context.RepositoryFactory.CreateCountrySimpleRepository(),
		SearchRestrictionRuleRepository: context.RepositoryFactory.CreateSearchRestrictionRuleRepository(),
		ProviderRepository:              context.RepositoryFactory.CreateProviderRepository(),
		ProfileRepository:               context.RepositoryFactory.CreateProfileRepository(),
	}
}

func (m *SearchRestrictionRuleAction) SearchRestrictionRuleList() []*model.SearchRestrictionRule {
	searchRestrictionRules := m.SearchRestrictionRuleRepository.SearchRestrictionRuleList()

	rules := []*model.SearchRestrictionRule{}

	for _, rule := range searchRestrictionRules {
		providerName := ""
		profileName := ""
		provider := m.ProviderRepository.Get(rule.ProviderId)
		if provider != nil {
			providerName = provider.Name
		}
		profile := m.ProfileRepository.Get(rule.ProfileId, true)

		if profile != nil {
			profileName = profile.Name
		}
		element := &model.SearchRestrictionRule{
			Id:                             rule.Id,
			ProfileId:                      rule.ProfileId,
			ProviderId:                     rule.ProviderId,
			ProviderName:                   providerName,
			ProfileName:                    profileName,
			ExcludedDestinationCountryCode: rule.ExcludeDestinationCountryCode,
			Active:                         rule.Active,
		}
		rules = append(rules, element)
	}
	return rules
}

func (m *SearchRestrictionRuleAction) GetCountries() []*agencyprofile.CountryOption {
	countries := []*agencyprofile.CountryOption{}
	rawCountries := m.CountrySimpleRepository.List()
	for _, rawCountry := range rawCountries {
		country := &agencyprofile.CountryOption{
			Id:          rawCountry.Id,
			CountryCode: rawCountry.Code,
			CountryName: rawCountry.Name,
		}
		countries = append(countries, country)
	}
	return countries
}

func (m *SearchRestrictionRuleAction) CreateRule(request *model.CreateSearchRuleRequest) error {

	obj := &repository.SearchRestrictionRule{
		ProfileId:                     request.ProfileId,
		ProviderId:                    request.ProviderId,
		ExcludeDestinationCountryCode: request.CountryCode,
	}
	error := m.SearchRestrictionRuleRepository.CreateRule(obj)
	return error
}

func (m *SearchRestrictionRuleAction) UpdateRule(request *model.UpdateSearchRuleRequest) bool {

	ruleId := request.RuleId
	targetStatus := request.TargetStatus
	res := m.SearchRestrictionRuleRepository.UpdateRuleStatus(ruleId, targetStatus)
	return res
}
