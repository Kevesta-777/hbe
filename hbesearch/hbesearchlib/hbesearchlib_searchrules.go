package hbesearchlib

import (
	"fmt"
	"roomres/hbemodels/models"
	"roomres/model/hotelcollection"
	"roomres/model/strategy"
)

func (m *HbeSearchEngine) ApplySearchRules(
	profileId, affiliateProfileId int,
	hotelSearchRequest *models.HotelSearchRequest,
	items *models.HotelSearchItems,
	strategyGroupResponse *strategy.StrategyGroupResponse) {

	if len(items.Items) == 0 {
		return
	}

	if strategyGroupResponse == nil || strategyGroupResponse.SearchRules == nil || strategyGroupResponse.SearchRules.Container == nil {
		return
	}

	if strategyGroupResponse.SearchRules.Container.LeadPriceRule != nil {
		m.ApplyLeadPriceRule(items, strategyGroupResponse.SearchRules.Container.LeadPriceRule)
	}

	if strategyGroupResponse.SearchRules.Container.StarRatingRule != nil {
		m.ApplyStarRatingRule(items, strategyGroupResponse.SearchRules.Container.StarRatingRule)
	}

	if strategyGroupResponse.SearchRules.Container.SupplierRule != nil {
		m.ApplySupplierRule(items, strategyGroupResponse.SearchRules.Container.SupplierRule)
	}

	if strategyGroupResponse.SearchRules.Container.TimesBookedRule != nil {
		m.ApplyTimesBookedRule(profileId, items, strategyGroupResponse.SearchRules.Container.TimesBookedRule)
	}

	if strategyGroupResponse.SearchRules.Container.RevenueRule != nil {
		m.ApplyRevenueRule(profileId, items, strategyGroupResponse.SearchRules.Container.RevenueRule)
	}

	if strategyGroupResponse.SearchRules.Container.NumAgentsBookedRule != nil {
		m.ApplyNumAgentsBookedRule(profileId, items, strategyGroupResponse.SearchRules.Container.NumAgentsBookedRule)
	}

	if strategyGroupResponse.SearchRules.Container.NumTimesDraftRule != nil {
		m.ApplyNumTimesDraftRule(profileId, items, strategyGroupResponse.SearchRules.Container.NumTimesDraftRule)
	}

	m.ConsolidateSortIndexes(hotelSearchRequest, strategyGroupResponse.SearchRules, items)
}

func (m *HbeSearchEngine) ConsolidateSortIndexes(hotelSearchRequest *models.HotelSearchRequest, strategyGroupSearchRules *strategy.StrategyGroupSearchRules, items *models.HotelSearchItems) {

	shareClassicRulesPp := float64(strategyGroupSearchRules.Container.ShareClassicRules) / 100.00
	shareSearchRulesPp := float64(strategyGroupSearchRules.Container.ShareSearchRules) / 100.00

	fmt.Print("\n ConsolidateSortIndexes->>", "agency:", hotelSearchRequest.AgencyId, "user:", hotelSearchRequest.UserId, "autocomplete:", hotelSearchRequest.AutocompleteId)

	for _, item := range items.Items {

		fmt.Print(" ", item.HotelBasicInfo.HotelId,
			item.SortingIndex,
			item.LeadPriceSearchIndex,
			item.StarRatingSearchIndex,
			item.SupplierSearchIndex,
			item.NumTimesBookedSearchIndex,
			item.RevenueSearchIndex,
			item.NumAgentsBookedIndex,
			item.NumTimesDraftIndex,
		)

		item.SortingIndex = float32(float64(item.SortingIndex)*shareClassicRulesPp +
			(item.LeadPriceSearchIndex+
				item.StarRatingSearchIndex+
				item.SupplierSearchIndex+
				item.NumTimesBookedSearchIndex+
				item.RevenueSearchIndex+
				item.NumAgentsBookedIndex+
				item.NumTimesDraftIndex)*shareSearchRulesPp)

		fmt.Print(" ", item.SortingIndex, "|||")
	}

	fmt.Print("<<-ConsolidateSortIndexes \n")

}

func (m *HbeSearchEngine) ApplyLeadPriceRule(items *models.HotelSearchItems, leadPriceRule *strategy.SearchLeadPriceRule) {

	itemsToApply := []*models.HotelSearchItem{}

	for _, item := range items.Items {

		if item.LowestPrice < leadPriceRule.PriceMin || item.LowestPrice > leadPriceRule.PriceMax {
			item.LeadPriceSearchIndex = 0.0
			continue
		}

		itemsToApply = append(itemsToApply, item)
	}

	if len(itemsToApply) == 0 {
		return
	}

	maxPrice := itemsToApply[0].LowestPrice

	for i := 1; i < len(itemsToApply); i++ {
		item := itemsToApply[i]
		if maxPrice < item.LowestPrice {
			maxPrice = item.LowestPrice
		}
	}

	total := 0.0
	for _, item := range itemsToApply {

		item.LeadPriceSearchIndex =
			1.0 - float64(item.LowestPrice)/float64(maxPrice)

		total += item.LeadPriceSearchIndex
	}

	sharePp := float64(leadPriceRule.Share) / 100.00

	for _, item := range itemsToApply {
		item.LeadPriceSearchIndex = (item.LeadPriceSearchIndex / total) * sharePp
	}
}

func (m *HbeSearchEngine) ApplyStarRatingRule(items *models.HotelSearchItems, starRatingRule *strategy.SearchStarRatingRule) {

	sharePp := float64(starRatingRule.Share) / 100.00

	indexedStarShare := map[float32]*strategy.StarRatingShare{}

	for _, share := range starRatingRule.StarRatingShare {
		indexedStarShare[share.StarRating] = share
	}

	for _, item := range items.Items {

		if share, ok := indexedStarShare[item.HotelBasicInfo.StarRating]; ok {

			item.StarRatingSearchIndex = (float64(share.Share) / 100.00) * sharePp
		}
	}
}

func (m *HbeSearchEngine) ApplySupplierRule(items *models.HotelSearchItems, supplierRule *strategy.SearchSupplierRule) {

	sharePp := float64(supplierRule.Share) / 100.00

	indexedSupplierShare := map[int]*strategy.SupplerShare{}

	for _, supplierShare := range supplierRule.SupplierShare {
		indexedSupplierShare[supplierShare.ProviderId] = supplierShare
	}

	for _, item := range items.Items {

		if item.SelectedNet != nil && item.SelectedNet.CheapestRoom != nil {

			var netWin = false

			if item.Ota == nil || item.Ota.CheapestRoom == nil {
				netWin = true
			} else {
				netWin = item.SelectedNet.CheapestRoom.Rate.Total+item.SelectedNet.CheapestRoom.Rate.SurchargeTotal <
					item.Ota.CheapestRoom.Rate.Total+item.Ota.CheapestRoom.Rate.SurchargeTotal
			}

			if netWin {

				if supplierShare, ok := indexedSupplierShare[item.SelectedNet.ProviderId]; ok {

					item.SupplierSearchIndex = (float64(supplierShare.Share) / 100.00) * sharePp
				}
			}
		}
	}
}

func (m *HbeSearchEngine) ApplyTimesBookedRule(profileId int, items *models.HotelSearchItems, timesBookedRule *strategy.SearchTimesBookedRule) {

	sharePp := float64(timesBookedRule.Share) / 100.00

	var valueGetFunc = func(searchInfoStats *hotelcollection.SearchInfoStats) float64 {
		return float64(searchInfoStats.NumTimesBooked)
	}

	var indexSetFunc = func(item *models.HotelSearchItem, indexValue float64) {
		item.NumTimesBookedSearchIndex = indexValue
	}

	m.ApplySearchStatsGenericRules(profileId, sharePp, items, valueGetFunc, indexSetFunc)
}

func (m *HbeSearchEngine) ApplyRevenueRule(profileId int, items *models.HotelSearchItems, revenueRule *strategy.SearchRevenueRule) {

	sharePp := float64(revenueRule.Share) / 100.00

	var valueGetFunc = func(searchInfoStats *hotelcollection.SearchInfoStats) float64 {
		return searchInfoStats.Revenue
	}

	var indexSetFunc = func(item *models.HotelSearchItem, indexValue float64) {
		item.RevenueSearchIndex = indexValue
	}

	m.ApplySearchStatsGenericRules(profileId, sharePp, items, valueGetFunc, indexSetFunc)
}

func (m *HbeSearchEngine) ApplyNumAgentsBookedRule(profileId int, items *models.HotelSearchItems, numAgentsBookedRule *strategy.SearchNumAgentsBookedRule) {

	sharePp := float64(numAgentsBookedRule.Share) / 100.00

	var valueGetFunc = func(searchInfoStats *hotelcollection.SearchInfoStats) float64 {
		return float64(searchInfoStats.NumAgentsBooked)
	}

	var indexSetFunc = func(item *models.HotelSearchItem, indexValue float64) {
		item.NumAgentsBookedIndex = indexValue
	}

	m.ApplySearchStatsGenericRules(profileId, sharePp, items, valueGetFunc, indexSetFunc)
}

func (m *HbeSearchEngine) ApplyNumTimesDraftRule(profileId int, items *models.HotelSearchItems, numTimesDraftRule *strategy.SearchNumTimesDraftRule) {

	sharePp := float64(numTimesDraftRule.Share) / 100.00

	var valueGetFunc = func(searchInfoStats *hotelcollection.SearchInfoStats) float64 {
		return float64(searchInfoStats.NumTimesDraftAll)
	}

	var indexSetFunc = func(item *models.HotelSearchItem, indexValue float64) {
		item.NumTimesDraftIndex = indexValue
	}

	m.ApplySearchStatsGenericRules(profileId, sharePp, items, valueGetFunc, indexSetFunc)
}

func (m *HbeSearchEngine) ApplySearchStatsGenericRules(
	profileId int,
	sharePp float64,
	items *models.HotelSearchItems,
	valueGetFunc func(searchInfoStats *hotelcollection.SearchInfoStats) float64,
	indexSetFunc func(item *models.HotelSearchItem, indexValue float64)) {

	var maxValue = 0.0
	for _, item := range items.Items {

		if item.HotelBasicInfo.SearchInfo != nil && item.HotelBasicInfo.SearchInfo.Container != nil {

			if searchInfo := item.HotelBasicInfo.SearchInfo.Container.Find(profileId); searchInfo != nil {

				if maxValue < valueGetFunc(searchInfo) {
					maxValue = valueGetFunc(searchInfo)
				}
			}
		}
	}

	if maxValue == 0.0 {
		return
	}

	for _, item := range items.Items {

		if item.HotelBasicInfo.SearchInfo != nil && item.HotelBasicInfo.SearchInfo.Container != nil {

			if searchInfo := item.HotelBasicInfo.SearchInfo.Container.Find(profileId); searchInfo != nil {

				indexSetFunc(item, (valueGetFunc(searchInfo)/maxValue)*sharePp)
			}
		}
	}
}
