package deferred

import (
	"fmt"
	"roomres/repository"
	"time"
)

type DeferRuleContext struct {
	CurrentDate time.Time
	Rules       map[string]*repository.DeferRule
}

func NewDeferRuleContext(now time.Time) *DeferRuleContext {
	return &DeferRuleContext{
		CurrentDate: now,
		Rules:       map[string]*repository.DeferRule{},
	}
}

func (m *DeferRuleContext) GenerateRuleKey(profileId, providerId int, providerExt string, agencyId int) string {
	return fmt.Sprintf("%d_%d_%s_%d", profileId, providerId, providerExt, agencyId)
}

func (m *DeferRuleContext) GetRule(profileId, providerId int, providerExt string, agencyId int) *repository.DeferRule {
	return m.Rules[m.GenerateRuleKey(profileId, providerId, providerExt, agencyId)]
}

func (m *DeferRuleContext) GetRuleDefault(profileId, providerId int, providerExt string, agencyId int) *repository.DeferRule {

	if deferRule := m.GetRule(profileId, providerId, providerExt, agencyId); deferRule != nil {
		return deferRule
	}

	if deferRule := m.GetRule(profileId, providerId, providerExt, 0); deferRule != nil {
		return deferRule
	}

	return m.GetRule(profileId, 0, "", agencyId)
}

func (m *DeferRuleContext) SetRule(rule *repository.DeferRule) {
	m.Rules[m.GenerateRuleKey(rule.ProfileId, rule.ProviderId, rule.ProviderExt, rule.AgencyId)] = rule
}
