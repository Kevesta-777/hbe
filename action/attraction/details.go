package attraction

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/commissionprovider"
	"roomres/model"
	"roomres/model/attraction"
	"roomres/repository"
	roomresutils "roomres/utils"
	"sync"
)

func (m *AttractionAction) GetDetailActivity(request *model.AttractionDetailRequest) *model.AttractionDetailResponse {

	return m.ApplyLoyaltyAndGstInfo(
		m.ApplyDetailMarkups(request, m.FilterActivityRates(m.AttractionClient.GetDetailActivity(request))),
	)
}

func (m *AttractionAction) FilterActivityRates(attractionDetailResponse *model.AttractionDetailResponse) *model.AttractionDetailResponse {

	if attractionDetailResponse == nil || attractionDetailResponse.Result == nil || attractionDetailResponse.Result.Modalities == nil {
		return attractionDetailResponse
	}

	modalities := []*model.Modality{}

	for i := range attractionDetailResponse.Result.Modalities {

		modality := attractionDetailResponse.Result.Modalities[i]

		if m.CheckAttractionName(modality.Name) {

			rates := []*model.ActivityRate{}

			for j := range modality.Rates {

				rate := modality.Rates[j]
				rateDetails := []*model.RateDetail{}

				for k := range rate.RateDetails {

					rateDetail := rate.RateDetails[k]

					if m.CheckLanguages(rateDetail.Languages) {
						rateDetails = append(rateDetails, rateDetail)
					}
				}

				rate.RateDetails = rateDetails

				if len(rate.RateDetails) > 0 {
					rates = append(rates, rate)
				}
			}

			modality.Rates = rates

			if len(modality.Rates) > 0 {
				modalities = append(modalities, modality)
			}
		}
	}

	attractionDetailResponse.Result.Modalities = modalities

	return attractionDetailResponse
}

func (m *AttractionAction) GetAttractionSummary(attrId int) *model.AttractionSummaryResponse {

	var attraction *repository.AttractionIndex = nil

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("GetFullInfo Recovered ", err)
			}
		}()

		attraction = m.AttractionIndexRepository.Get(attrId)

		wg.Done()
	}()
	wg.Wait()

	attrSummary := &model.AttractionSummaryResponse{
		AttractionId:    attraction.Id,
		AttractionName:  attraction.AttractionName,
		AttractionCode:  attraction.AttractionCode,
		DestinationCode: attraction.DestinationCode,
	}

	var activityIndexDetails repository.ActivityIndexDetails
	err := json.Unmarshal([]byte(attraction.DetailsJson), &activityIndexDetails)
	if err != nil {
		fmt.Printf("Cannot parse request json : %s", err)
	}
	attrImages := []*model.ActivityImage{}
	if activityIndexDetails.ActivitySimple != nil {
		if activityIndexDetails.ActivitySimple.Content != nil {
			attrSummary.Description = activityIndexDetails.ActivitySimple.Content.Description
			if activityIndexDetails.ActivitySimple.Content.Images != nil {
				for _, image := range activityIndexDetails.ActivitySimple.Content.Images {
					urls := []*model.ActivityImageUrl{}
					for _, url := range image.Urls {
						urls = append(urls, &model.ActivityImageUrl{
							Resource: url.Resource,
							SizeType: url.SizeType,
						})
					}
					attrImages = append(attrImages, &model.ActivityImage{
						Urls: urls,
					})
				}
			}
			attrSummary.Images = attrImages
		}
	}

	return attrSummary
}

func (m *AttractionAction) ApplyLoyaltyAndGstInfo(response *model.AttractionDetailResponse) *model.AttractionDetailResponse {

	if response.Result == nil {
		return response
	}

	earningContext := &model.EarningContext{
		ProfileId:          m.Context.Profile.Id,
		AffiliateProfileId: m.Context.Agency.AffiliateProfileId,
		AgencyId:           m.Context.Agency.Id,
		UserId:             m.Context.User.Id,
		LoyaltyTierLevel:   m.Context.User.LoyaltyTierLevelId,
		Items:              []*model.EarningContextItem{},
	}

	var totalAmount float32 = 0.0

	if len(response.Result.Modalities) > 0 &&
		len(response.Result.Modalities[0].Rates) > 0 &&
		len(response.Result.Modalities[0].Rates[0].RateDetails) > 0 &&
		response.Result.Modalities[0].Rates[0].RateDetails[0].TotalAmount != nil {

		totalAmount = response.Result.Modalities[0].Rates[0].RateDetails[0].TotalAmount.Amount
	}

	earningContext.Items = append(earningContext.Items, &model.EarningContextItem{
		HotelId:        repository.HotelId_Attraction, //263088,
		ProviderId:     AttractionProviderId,
		AutocompleteId: 0,
		BookingAmount:  totalAmount,
		Tag:            "",
	})

	hotelLoyaltyInfo := m.LoyaltyAction.GetHotelLoyaltyInfo(&model.LoyaltyHotelRequest{
		Context: earningContext,
	})

	if hotelLoyaltyInfo != nil && hotelLoyaltyInfo.Items == nil {
		hotelLoyaltyInfo.Items = []*model.LoyaltyHotelInfoItem{}
	}

	response.Result.LoyaltyInfo = hotelLoyaltyInfo

	response.Result.GstInfo = m.GstAction.GenerateGstMessageByProviderAndHotel(&model.GstRequest{
		HotelId:    repository.HotelId_Attraction, //263088,
		ProviderId: AttractionProviderId,
	})

	return response
}

func (m *AttractionAction) ApplyDetailMarkups(request *model.AttractionDetailRequest, response *model.AttractionDetailResponse) *model.AttractionDetailResponse {

	if response.Result == nil {
		return response
	}

	flexibleCommissionProvider := commissionprovider.NewFlexibleCommissionProvider(
		m.Context.Agency.ProfileId,
		AttractionProviderId,
		m.Context.Agency.AffiliateProfileId,
		m.Context.Agency.Id,
		m.Context.RepositoryFactory,
	)
	flexibleCommissionProvider.ReloadCommissions()

	response.Result.Currency = m.Context.Profile.CurrencyCode

	for _, paxAmount := range response.Result.PaxAmounts {

		paxAmount.Amount = roomresutils.Round(flexibleCommissionProvider.CalculateSellRate(paxAmount.Amount), 0.05)
		paxAmount.BoxOfficeAmount = roomresutils.Round(flexibleCommissionProvider.CalculateSellRate(paxAmount.BoxOfficeAmount), 0.05)
	}

	for _, modality := range response.Result.Modalities {

		for _, rate := range modality.Rates {

			for _, detail := range rate.RateDetails {

				if detail.TotalAmount != nil {

					detail.TotalProviderAmount = &model.TotalAmount{
						Amount:               detail.TotalAmount.Amount,
						BoxOfficeAmount:      detail.TotalAmount.BoxOfficeAmount,
						MandatoryApplyAmount: detail.TotalAmount.MandatoryApplyAmount,
					}

					detail.TotalAmount.Amount = roomresutils.Round(flexibleCommissionProvider.CalculateSellRate(detail.TotalAmount.Amount), 0.05)
					detail.TotalAmount.BoxOfficeAmount = roomresutils.Round(flexibleCommissionProvider.CalculateSellRate(detail.TotalAmount.BoxOfficeAmount), 0.05)
				}

				for _, paxAmount := range detail.PaxAmounts {

					paxAmount.Amount = roomresutils.Round(flexibleCommissionProvider.CalculateSellRate(paxAmount.Amount), 0.05)
					paxAmount.BoxOfficeAmount = roomresutils.Round(flexibleCommissionProvider.CalculateSellRate(paxAmount.BoxOfficeAmount), 0.05)
				}

				for _, date := range detail.OperationDates {

					for _, policy := range date.CancellationPolicies {

						policy.Amount = roomresutils.Round(flexibleCommissionProvider.CalculateSellRate(policy.Amount), 0.05)
						policy.DateFrom.AddDate(0, 0, -1) // to make cancellation safe
					}
				}
			}
		}
	}

	return response
}

func (m *AttractionAction) GetBooking(reference string) *attraction.BookingDetailResponse {

	return m.AttractionClient.GetBooking(reference)
}
