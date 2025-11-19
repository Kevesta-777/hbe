package attraction

import (
	"roomres/hbemodels/commissionprovider"
	"roomres/model"
	roomresutils "roomres/utils"
)

func (m *AttractionAction) SearchAttractions(searchRequest *model.AttractionSearchRequest) *model.AttractionSearchResponse {

	if !m.Context.CheckBookingTresholdBookDateString(searchRequest.From) {

		return &model.AttractionSearchResponse{
			Result: &model.AttractionSearchResult{
				Activities: []*model.ActivitySimple{},
			},
		}
	}

	// disable attraction search
	/*
		return &model.AttractionSearchResponse{
			Result: &model.AttractionSearchResult{
				Activities: []*model.ActivitySimple{},
			},
		}
	*/

	return m.SearchAttractionsFiltered(searchRequest)
}

func (m *AttractionAction) ApplySearchMarkups(searchResponse *model.AttractionSearchResponse) *model.AttractionSearchResponse {

	flexibleCommissionProvider := commissionprovider.NewFlexibleCommissionProvider(
		m.Context.Agency.ProfileId,
		AttractionProviderId,
		m.Context.Agency.AffiliateProfileId,
		m.Context.Agency.Id,
		m.Context.RepositoryFactory,
	)
	flexibleCommissionProvider.ReloadCommissions()

	if searchResponse.Result != nil {
		for _, activity := range searchResponse.Result.Activities {

			activity.Currency = m.Context.Profile.CurrencyCode

			for _, paxAmount := range activity.PaxAmounts {

				paxAmount.Amount = roomresutils.Round(flexibleCommissionProvider.CalculateSellRate(paxAmount.Amount), 0.05)
				paxAmount.BoxOfficeAmount = roomresutils.Round(flexibleCommissionProvider.CalculateSellRate(paxAmount.BoxOfficeAmount), 0.05)

			}
		}
	}

	return searchResponse
}
