package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"sort"
)

type ProviderInventoryAction struct {
	Context *rrcontext.Context
}

func NewProviderInventoryAction(context *rrcontext.Context) *ProviderInventoryAction {
	return &ProviderInventoryAction{
		Context: context,
	}
}

func (m *ProviderInventoryAction) ListSupportingProviderInventoryRules(profileId, providerId int) []*repository.ProviderInventoryRule {

	rules := []*repository.ProviderInventoryRule{}

	for _, v := range m.Context.ProviderInventoryRules {

		if v.ProfileId == profileId && v.ProviderId == providerId {

			rules = append(rules, v)
		}
	}

	return rules
}

func (m *ProviderInventoryAction) ListEnabledSupportingProviderInventoryRules(profileId, providerId int, providers []*repository.Provider) []*repository.ProviderInventoryRule {

	rules := m.ListSupportingProviderInventoryRules(profileId, providerId)
	enabledRules := []*repository.ProviderInventoryRule{}
	for _, provider := range providers {

		if provider.IsEnabled(profileId) {

			for _, rule := range rules {

				if rule.SupportingProviderId == provider.Id {

					enabledRules = append(enabledRules, rule)
					break
				}
			}
		}
	}

	return enabledRules
}

func (m *ProviderInventoryAction) SortSupportingProviderInventory(profileId, providerId int, supportingProviderInventory []model.IProviderInventory) []model.IProviderInventory {

	type Item struct {
		inventory model.IProviderInventory
		rule      *repository.ProviderInventoryRule
	}

	rules := m.ListSupportingProviderInventoryRules(profileId, providerId)

	items := []*Item{}

	for _, v := range supportingProviderInventory {

		var rule *repository.ProviderInventoryRule

		for _, m := range rules {

			if m.SupportingProviderId == v.ProviderId() {
				rule = m
				break
			}
		}

		if rule != nil {
			items = append(items, &Item{rule: rule, inventory: v})
		}
	}

	sort.Slice(items, func(i, j int) bool {

		itemA := items[i]
		itemB := items[j]

		if itemA.rule.SortOrder == itemB.rule.SortOrder {

			return itemA.inventory.LowestRate() < itemB.inventory.LowestRate()
		}

		return itemA.rule.SortOrder < itemB.rule.SortOrder
	})

	sortedInventory := []model.IProviderInventory{}

	for _, v := range items {
		sortedInventory = append(sortedInventory, v.inventory)
	}

	return sortedInventory
}
