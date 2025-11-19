package pricelog

import (
	"bytes"
	"encoding/gob"
	"roomres/hbemodels/models"
	"roomres/model"
	"strconv"
	"strings"
)

func GetSortOrder(sortType string) int {

	switch strings.ToLower(sortType) {
	case "low-to-high":
		return 2
	case "high-to-low":
		return 3
	default:
		return 1
	}
}

func (m *PriceLogAction) GenerateCachedSearchDetails(payload *model.PricelogPayload) *model.PriceLogDetails {

	hotelSearchRequest := payload.RequestValue.(*models.HotelSearchRequest)

	var searchResponse *models.SearchResponse

	if payload.ResponseValue == nil {

		if err := gob.NewDecoder(bytes.NewBuffer(payload.ResponseValueData.([]byte))).Decode(&searchResponse); err != nil {
			// log error
		} else {

			if searchResponse.Meta != nil {
				payload.ActionId = searchResponse.Meta.ActionId
			}
		}

	} else {
		searchResponse = payload.ResponseValue.(*models.SearchResponse)
	}

	if searchResponse == nil {
		return nil
	}

	profileId := payload.ProfileId

	if profileId == 0 && searchResponse.Meta != nil {
		profileId = searchResponse.Meta.ProfileId
	}

	if profileId == 0 {
		return nil
	}

	priceLogDetails := &model.PriceLogDetails{
		ProfileId:     payload.ProfileId,
		AgencyId:      hotelSearchRequest.AgencyId,
		UserId:        hotelSearchRequest.UserId,
		RequestTypeId: model.PricelogPayloadTypeId_SearchCache,
		RequestedAt:   payload.RequestedAt,
		CheckIn:       hotelSearchRequest.CheckIn,
		Los:           hotelSearchRequest.GetLos(),
		SortOrder:     GetSortOrder(hotelSearchRequest.SortType),
		DestinationId: func() int {
			id, err := strconv.Atoi(hotelSearchRequest.AutocompleteId)

			if err == nil {
				return id
			}

			return 0
		}(),
		HotelFilterId: func() int {
			id, err := strconv.Atoi(hotelSearchRequest.HotelFilterId)

			if err == nil {
				return id
			}

			return 0
		}(),
		SingleHotelId: hotelSearchRequest.SingleHotelId,
		HotelPrices:   []*model.PriceLogDetailsHotelPrice{},
	}

	for i, hotel := range searchResponse.Body {

		hotelPrice := &model.PriceLogDetailsHotelPrice{
			HotelId:       hotel.HotelId,
			ProviderRates: []*model.ProviderRate{},
			SortIndex:     i + 1,
		}

		priceLogDetails.HotelPrices = append(priceLogDetails.HotelPrices, hotelPrice)

		providerRates := []*models.SearchResponseHotelRate{}

		if hotel.Ota != nil {
			providerRates = append(providerRates, hotel.Ota)
		}

		if hotel.Net != nil {
			providerRates = append(providerRates, hotel.Net)
		}

		for _, rate := range providerRates {

			hotelPrice.ProviderRates = append(hotelPrice.ProviderRates, &model.ProviderRate{

				ProviderId:     rate.ProviderId,
				ProviderTotal:  rate.Total,
				UserCommission: rate.Commission,
			})
		}

	}

	return priceLogDetails
}
