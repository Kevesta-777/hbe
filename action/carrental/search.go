package carrental

import (
	"roomres/hbemodels/commissionprovider"
	"roomres/model"
	"roomres/model/carrental"
	"roomres/repository"
	roomresutils "roomres/utils"
)

func (m *CarRentalAction) SearchCarRentals(searchRequest *model.CarRentalSearchRequest) *model.CarRentalSearchResponse {

	if !m.Context.CheckBookingTresholdBookDateString(searchRequest.StartDate) {

		return &model.CarRentalSearchResponse{Result: &model.CarRentalSearchResult{
			Quantity:  0,
			VehAvails: []*carrental.VehAvail{},
		}}
	}

	return m.ApplySearchMarkups(searchRequest, m.CarRentalClient.SearchRequest(searchRequest))
	//return m.CarRentalClient.SearchRequest(searchRequest)
}

func (m *CarRentalAction) SearchCarRentalRateRuleFromContext(request *model.CarRentalRateRuleRequest) *model.CarRentalRateRuleResponse {
	detail := m.CarRentalClient.RateRuleFromContext(request)
	return detail
}

func (m *CarRentalAction) SearchCarRentalRateRule(request *model.CarRentalRateSearchRequest) (*model.CarRentalRateRuleResponse, string) {
	detail, idContext := m.CarRentalClient.RateRule(request)
	return detail, idContext
}

func (m *CarRentalAction) GetDetail(request *model.CarRentalRateRuleRequest) *model.CarRentalRateRuleResponse {

	flexibleCommissionProvider := commissionprovider.NewFlexibleCommissionProvider(
		m.Context.Agency.ProfileId,
		CarRentalProviderId,
		m.Context.Agency.AffiliateProfileId,
		m.Context.Agency.Id,
		m.Context.RepositoryFactory,
	)
	flexibleCommissionProvider.ReloadCommissions()

	detail := m.CarRentalClient.RateRuleFromContext(request)

	var exchangeRate *repository.ExchangeRate = nil
	currencyTo := m.Context.Profile.CurrencyCode
	currencyFrom := detail.Result.Result.TotalCharge.CurrencyCode
	if currencyFrom != currencyTo {
		exchangeRate = m.ExchangeRateRepository.GetRate(currencyFrom, currencyTo)
	}

	amount := detail.Result.Result.TotalCharge.EstimatedTotalAmount
	if exchangeRate != nil {
		amount = amount * exchangeRate.ExchangeRate
		detail.Result.Result.TotalCharge.CurrencyCode = currencyTo
	}

	detail.Result.Result.TotalCharge.EstimatedTotalAmount = roomresutils.Round(flexibleCommissionProvider.CalculateSellRate(amount), 0.05)

	return detail
}

func (m *CarRentalAction) ApplySearchMarkups(searchRequest *model.CarRentalSearchRequest, searchResponse *model.CarRentalSearchResponse) *model.CarRentalSearchResponse {

	flexibleCommissionProvider := commissionprovider.NewFlexibleCommissionProvider(
		m.Context.Agency.ProfileId,
		CarRentalProviderId,
		m.Context.Agency.AffiliateProfileId,
		m.Context.Agency.Id,
		m.Context.RepositoryFactory,
	)
	flexibleCommissionProvider.ReloadCommissions()

	var exchangeRate *repository.ExchangeRate = nil
	currencyTo := m.Context.Profile.CurrencyCode
	if len(searchResponse.Result.VehAvails) > 0 {
		currencyFrom := searchResponse.Result.VehAvails[0].VehAvailCore.TotalCharge.CurrencyCode
		if currencyFrom != currencyTo {
			exchangeRate = m.ExchangeRateRepository.GetRate(currencyFrom, currencyTo)
		}
	}

	for _, detail := range searchResponse.Result.VehAvails {

		amount := detail.VehAvailCore.TotalCharge.EstimatedTotalAmount
		if exchangeRate != nil {
			amount = amount * exchangeRate.ExchangeRate
			detail.VehAvailCore.TotalCharge.CurrencyCode = currencyTo
		}

		detail.VehAvailCore.TotalCharge.EstimatedTotalAmount = roomresutils.Round(flexibleCommissionProvider.CalculateSellRate(amount), 0.05)
	}

	return searchResponse
}
