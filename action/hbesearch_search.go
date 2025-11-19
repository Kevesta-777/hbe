package action

import (
	"fmt"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/utils"
)

const (
	MapPageSize = 1000000
)

func (m *HbeSearchAction) AdjustSearchRequest(request *model.SearchRequest) *model.SearchRequest {

	request.CheckIn, request.CheckInTime = utils.AdjustDateToYMD(request.CheckIn)
	request.CheckOut, request.CheckOutTime = utils.AdjustDateToYMD(request.CheckOut)

	if request.PageIndex == 0 {
		request.PageIndex = 1
	}

	request.PageIndex -= 1

	// if request.PageSize <= 0 || request.PageSize > 100 {
	// 	request.PageSize = 25
	// }
	if request.PageSize <= 0 {
		request.PageSize = 25
	}

	return request
}

func (m *HbeSearchAction) Search(request *model.SearchRequest) *models.SearchResponse {

	hbeSearchRequest := &models.HotelSearchRequest{}

	if !m.Context.CheckBookingTresholdBookDateString(request.CheckIn) {

		hbeSearchResponse := &models.SearchResponse{
			Body: []*models.SearchResponseHotel{},
			Meta: &models.SearchResponseMetaData{
				ProfileCurrency: m.Context.Profile.CurrencyCode,
				PriceCategories: models.GetPriceCategories(request.AgencyId),
			},
		}

		m.AdjustSearchResponse(request, hbeSearchResponse)

		return hbeSearchResponse
	}

	PopulateBaseHbeRequest(&request.BaseRequest, &hbeSearchRequest.BaseRequest)

	hbeSearchRequest.AgencyId = request.AgencyId
	hbeSearchRequest.UserId = request.UserId

	hbeSearchRequest.CheckIn = request.CheckIn
	hbeSearchRequest.CheckOut = request.CheckOut

	hbeSearchRequest.RecommendationOnly = request.RecommendationOnly

	hbeSearchRequest.AutocompleteId = fmt.Sprintf("%d", request.AutocompleteId)

	if request.HotelFilterId > 0 {
		hbeSearchRequest.HotelFilterId = fmt.Sprintf("%d", request.HotelFilterId)
	} else {
		hbeSearchRequest.HotelFilterId = ""
	}

	hbeSearchRequest.SortType = request.SortType
	hbeSearchRequest.StarRatings = request.StarRatings
	hbeSearchRequest.MaxPrice = request.MaxPrice
	hbeSearchRequest.MinPrice = request.MinPrice

	hbeSearchRequest.Packaging = request.Packaging

	hbeSearchRequest.RequestedRooms = request.RequestedRooms

	hbeSearchRequest.Lat = 0
	hbeSearchRequest.Lon = 0

	originalPageSize := request.PageSize

	if request.PageSize == MapPageSize {
		request.PageSize = 500
	}

	hbeSearchRequest.PageIndex = request.PageIndex
	hbeSearchRequest.PageSize = request.PageSize

	hbeSearchRequest.Filter = request.Filter

	// admin agency profile and agency profile is assumed to be the same
	hbeSearchRequest.CurrencyCode = m.Context.Profile.CurrencyCode

	if request.PriceCategories != nil {
		hbeSearchRequest.PriceCategories = request.PriceCategories
	}

	hbeSearchResponse := m.HbeSearchClient.SendSearchRequest(hbeSearchRequest)

	hbeSearchResponse.Meta.ProfileCurrency = m.Context.Profile.CurrencyCode

	strategyParameterGroupId, hotelPageUrlPart := m.StrategyAction.GetHotelPageUrlPart(0, request.AgencyId, request.UserId)

	hbeSearchResponse.Meta.HotelPageUrlPart = hotelPageUrlPart
	hbeSearchResponse.Meta.StrategyGroupIds = utils.EncodeStrategyGroups([]int{hbeSearchResponse.Meta.StrategyGroupId, strategyParameterGroupId})

	request.PageSize = originalPageSize

	m.AdjustSearchResponse(request, hbeSearchResponse)

	return hbeSearchResponse
}

func (m *HbeSearchAction) AdjustSearchResponse(request *model.SearchRequest, response *models.SearchResponse) *models.SearchResponse {

	if request.PageSize == MapPageSize {

		for _, v := range response.Body {

			if len(v.Images) > 3 {
				v.Images = v.Images[:3]
			}

			if len(v.Attributes) > 3 {
				v.Attributes = v.Attributes[:3]
			}

			if v.Net != nil {
				v.Net.Ref = ""
				v.Net.ShortRef = ""
				v.Net.CancellationPolicy = ""
			}

			if v.Ota != nil {
				v.Ota.Ref = ""
				v.Ota.CancellationPolicy = ""
				v.Ota.ShortRef = ""
			}

			if v.PayAtHotel != nil {
				v.PayAtHotel.Ref = ""
				v.PayAtHotel.CancellationPolicy = ""
				v.PayAtHotel.ShortRef = ""
			}
		}
	}

	return response
}
