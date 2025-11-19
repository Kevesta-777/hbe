package multitour

import (
	"roomres/bokun"
	"roomres/hbemodels/commissionprovider"
	"roomres/model"
	"roomres/repository"
	roomresutils "roomres/utils"
	"sort"
	"sync"
)

const (
	MultitourProviderId int = 24
)

type ActivityIdObj struct {
	Index int
	Id    int
}

func (m *MultiTourAction) SearchMultiTours(searchRequests []*bokun.ActivityQuery) *bokun.ActivitySearchResponse {

	return m.ApplySearchMarkups(m.BokunApiClient.SearchRequest(searchRequests), searchRequests[0])
	//return m.BokunApiClient.SearchRequest(searchRequest)
}

func (m *MultiTourAction) GetTopRecommended(searchRequest *bokun.ActivityTopRecommendedRequest) *model.MultitourTopRecommendedResponse {

	activityIds := []struct {
		Index int
		Id    int
	}{
		{0, 725987},
		{1, 27991},
		{2, 635938},
		{3, 264897},
		{4, 38934},
		{5, 389527},
		{6, 751501},
		{7, 82489},
		{8, 661047},
		{9, 645570},
		{10, 29025},
	}

	var wg sync.WaitGroup

	topRecommendRes := &model.MultitourTopRecommendedResponse{}
	multitourDetails := []*model.MultitourDetail{}

	flexibleCommissionProvider := commissionprovider.NewFlexibleCommissionProvider(
		m.Context.Agency.ProfileId,
		MultiTourProviderId,
		m.Context.Agency.AffiliateProfileId,
		m.Context.Agency.Id,
		m.Context.RepositoryFactory,
	)
	flexibleCommissionProvider.ReloadCommissions()

	activityDetails := func(activityId ActivityIdObj) {
		defer func() {
			if err := recover(); err != nil {

				wg.Done()

				return
			}
		}()

		activityDetail, err := m.GetDetailSimple(activityId.Id, flexibleCommissionProvider)

		if err != nil || activityDetail.ActivityDetail.Id == 0 {
			// topRecommendRes.Error = err
			wg.Done()

			return
		}

		activityDetail.Index = activityId.Index
		multitourDetails = append(multitourDetails, activityDetail)

		wg.Done()
	}

	for _, activityId := range activityIds {

		wg.Add(1)

		go activityDetails(activityId)
	}

	wg.Wait()

	sort.SliceStable(multitourDetails, func(i, j int) bool {

		return multitourDetails[i].Index < multitourDetails[j].Index
	})

	if len(multitourDetails) > 6 {
		multitourDetails = multitourDetails[:6]
	}

	topRecommendRes.Result = multitourDetails

	return topRecommendRes
}

func (m *MultiTourAction) GetDetailSimple(activityId int, flexibleCommissionProvider *commissionprovider.FlexibleCommissionProvider) (*model.MultitourDetail, error) {
	err, activityDetail := m.BokunApiClient.GetActivityDetail(activityId)

	if err != nil {
		return nil, err
	}
	//apply exchange rate
	fromCurrency := m.BokunApiClient.Settings.Currency
	toCurrency := m.Context.Profile.CurrencyCode
	exchangeRate := m.ExchangeRateRepository.GetRate(fromCurrency, toCurrency)

	nextDefaultPrice := activityDetail.NextDefaultPrice * exchangeRate.ExchangeRate
	nextDefaultPrice = roomresutils.Round(flexibleCommissionProvider.CalculateSellRate(nextDefaultPrice), 0.05)
	//apply round
	activityDetail.NextDefaultPrice = float32(roomresutils.RoundWithValue(float64(nextDefaultPrice), model.MULTITOUR_ROUND_AMOUNT))

	earningContext := &model.EarningContext{
		ProfileId:          m.Context.Profile.Id,
		AffiliateProfileId: m.Context.Agency.AffiliateProfileId,
		AgencyId:           m.Context.Agency.Id,
		UserId:             m.Context.User.Id,
		LoyaltyTierLevel:   m.Context.User.LoyaltyTierLevelId,
		Items:              []*model.EarningContextItem{},
	}
	earningContext.Items = append(earningContext.Items, &model.EarningContextItem{
		HotelId:        repository.HotelId_MultiTour,
		ProviderId:     MultitourProviderId,
		AutocompleteId: 0,
		BookingAmount:  activityDetail.NextDefaultPrice,
		Tag:            "",
	})
	hotelLoyaltyInfo := m.LoyaltyAction.GetHotelLoyaltyInfo(&model.LoyaltyHotelRequest{
		Context: earningContext,
	})

	return &model.MultitourDetail{
		ActivityDetail: activityDetail,
		LoyaltyInfo:    hotelLoyaltyInfo,
	}, nil
}

func (m *MultiTourAction) GetDetail(request *model.MultiTourDetailRequest) *model.MultitourDetailResponse {

	flexibleCommissionProvider := commissionprovider.NewFlexibleCommissionProvider(
		m.Context.Agency.ProfileId,
		MultiTourProviderId,
		m.Context.Agency.AffiliateProfileId,
		m.Context.Agency.Id,
		m.Context.RepositoryFactory,
	)
	flexibleCommissionProvider.ReloadCommissions()

	result := &model.MultitourDetailResponse{
		Result: &model.MultitourDetail{},
	}

	var wg sync.WaitGroup
	wg.Add(4)

	go func() {
		detailRes := m.BokunApiClient.GetDetailActivity(request.ActivityId)

		if detailRes.Error != nil {
			result.Error = detailRes.Error
		} else {
			result.Result.ActivityDetail = detailRes.Result
		}

		wg.Done()
	}()
	go func() {
		var availabilities []*bokun.Availability
		var err error
		if request.From != "" && request.To != "" {
			err, availabilities = m.BokunApiClient.GetAvailabilities(&bokun.AvailabilitiesQuery{
				Id:    request.ActivityId,
				Start: request.From,
				End:   request.To,
			})

			if err != nil {
				result.Error = err
			} else {
				result.Result.Availabilities = availabilities
			}
		}

		wg.Done()
	}()
	go func() {
		err, pickupPlaces := m.BokunApiClient.PickupPlaces(&bokun.PickupPlacesQuery{
			Id: request.ActivityId,
		})

		if err != nil {
			result.Error = err
		} else {
			result.Result.PickupPlaces = pickupPlaces
		}

		wg.Done()
	}()
	go func() {
		err, priceList := m.BokunApiClient.PriceList(&bokun.PriceListQuery{
			Id: request.ActivityId,
		})

		if err != nil {
			result.Error = err
		}

		result.Result.PriceList = priceList

		wg.Done()
	}()
	wg.Wait()

	return result
}

func (m *MultiTourAction) ApplyLoyaltyAndGstInfo(response *model.MultitourDetailResponse) *model.MultitourDetailResponse {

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

	// if len(response.Result.Modalities) > 0 &&
	// 	len(response.Result.Modalities[0].Rates) > 0 &&
	// 	len(response.Result.Modalities[0].Rates[0].RateDetails) > 0 &&
	// 	response.Result.Modalities[0].Rates[0].RateDetails[0].TotalAmount != nil {

	// 	totalAmount = response.Result.Modalities[0].Rates[0].RateDetails[0].TotalAmount.Amount
	// }

	earningContext.Items = append(earningContext.Items, &model.EarningContextItem{
		HotelId:        repository.HotelId_MultiTour,
		ProviderId:     MultitourProviderId,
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
		HotelId:    repository.HotelId_MultiTour,
		ProviderId: MultitourProviderId,
	})

	return response
}

func (m *MultiTourAction) GetAvailabilities(request *bokun.AvailabilitiesQuery) *bokun.AvailabilitiesResposne {

	err, ret := m.BokunApiClient.GetAvailabilities(request)

	return &bokun.AvailabilitiesResposne{
		Error:  err,
		Result: ret,
	}
}

func (m *MultiTourAction) ApplySearchMarkups(searchResponse *bokun.ActivitySearchResponse, searchRequest *bokun.ActivityQuery) *bokun.ActivitySearchResponse {

	flexibleCommissionProvider := commissionprovider.NewFlexibleCommissionProvider(
		m.Context.Agency.ProfileId,
		MultiTourProviderId,
		m.Context.Agency.AffiliateProfileId,
		m.Context.Agency.Id,
		m.Context.RepositoryFactory,
	)
	flexibleCommissionProvider.ReloadCommissions()

	//update rate
	fromCurrency := m.BokunApiClient.Settings.Currency
	toCurrency := m.Context.Profile.CurrencyCode
	exchangeRate := m.ExchangeRateRepository.GetRate(fromCurrency, toCurrency)

	if exchangeRate != nil {
		for _, item := range searchResponse.Result.Items {
			originPrice := item.Price
			item.OriginPrice = originPrice
			item.Price = originPrice * exchangeRate.ExchangeRate
		}
	}

	earningContext := &model.EarningContext{
		ProfileId:          m.Context.Profile.Id,
		AffiliateProfileId: m.Context.Agency.AffiliateProfileId,
		AgencyId:           m.Context.Agency.Id,
		UserId:             m.Context.User.Id,
		LoyaltyTierLevel:   m.Context.User.LoyaltyTierLevelId,
		Items:              []*model.EarningContextItem{},
	}

	//apply exchange rate
	for _, detail := range searchResponse.Result.Items {

		amount := detail.Price

		detail.Price = roomresutils.Round(flexibleCommissionProvider.CalculateSellRate(amount), 0.05)

		//append special round
		detail.Price = float32(roomresutils.RoundWithValue(float64(detail.Price), model.MULTITOUR_ROUND_AMOUNT))

		if searchRequest.Participants == 0 {
			searchRequest.Participants = 1
		}

		detail.PricePerPerson = detail.Price / float32(searchRequest.Participants)
		detail.Commission = roomresutils.Round(flexibleCommissionProvider.CalculateUserMargin(amount), 0.05)

		earningContext.Items = append(earningContext.Items, &model.EarningContextItem{
			HotelId:        repository.HotelId_MultiTour,
			ProviderId:     MultitourProviderId,
			AutocompleteId: 0,
			BookingAmount:  detail.Price,
			Tag:            "",
		})
	}

	hotelLoyaltyInfo := m.LoyaltyAction.GetHotelLoyaltyInfo(&model.LoyaltyHotelRequest{
		Context: earningContext,
	})

	if len(hotelLoyaltyInfo.Items) > 0 {
		for index, detail := range searchResponse.Result.Items {
			detail.LoyaltyPoints = hotelLoyaltyInfo.Items[index].LoyaltyPoints
		}
	}

	return searchResponse
}
