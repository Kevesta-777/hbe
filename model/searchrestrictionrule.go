package model

type SearchRestrictionRule struct {
	Id           int    `json:"id"`
	ProfileId    int    `json:"profile_id"`
	ProfileName  string `json:"profile_name"`
	ProviderId   int    `json:"provider_id"`
	ProviderName string `json:"provider_name"`

	ExcludedDestinationCountryCode string `json:"excluded_destination_country_code"`
	Active                         int    `json:"active"`
}

type CreateSearchRuleRequest struct {
	ProfileId   int    `json:"profile_id"`
	ProviderId  int    `json:"provider_id"`
	CountryCode string `json:"country_code"`
}

type UpdateSearchRuleRequest struct {
	RuleId       int `json:"rule_id"`
	TargetStatus int `json:"target_status"`
}
