package multitour

import "roomres/bokun"

func (m *MultiTourAction) AdjustSearchResultItems(items []*bokun.SearchResultItem) {

	if items == nil {
		return
	}

	for _, item := range items {

		m.AdjustSearchResultItem(item)
	}
}

func (m *MultiTourAction) AdjustSearchResultItem(item *bokun.SearchResultItem) {

	if item == nil {
		return
	}

	item.Summary = m.AdjustSearchResultItemSummary(item.Summary)
}

func (m *MultiTourAction) AdjustSearchResultItemSummary(summary string) string {

	return summary
}
