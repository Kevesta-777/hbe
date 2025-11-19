package pricelog

import (
	"roomres/hbemodels/models"
	"roomres/model"
	"strconv"
)

func (m *PriceLogAction) GenerateRawSearchDetails(payload *model.PricelogPayload) *model.PriceLogDetails {

	hotelSearchRequest := payload.RequestValue.(*models.HotelSearchRequest)
	hotelSearchItems := payload.ResponseValue.(*models.HotelSearchItems)

	priceLogDetails := &model.PriceLogDetails{
		ProfileId:     hotelSearchItems.ProfileId,
		AgencyId:      hotelSearchRequest.AgencyId,
		UserId:        hotelSearchRequest.UserId,
		RequestTypeId: model.PricelogPayloadTypeId_SearchRaw,
		RequestedAt:   payload.RequestedAt,
		CheckIn:       hotelSearchRequest.CheckIn,
		Los:           hotelSearchRequest.GetLos(),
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

	for _, item := range hotelSearchItems.Items {

		hotelId, _ := strconv.Atoi(item.SystemHotelId)

		hotelPrice := &model.PriceLogDetailsHotelPrice{
			HotelId:       hotelId,
			ProviderRates: []*model.ProviderRate{},
		}

		priceLogDetails.HotelPrices = append(priceLogDetails.HotelPrices, hotelPrice)

		providerRates := []*models.Hotel{}

		if item.Ota != nil {
			providerRates = append(providerRates, item.Ota)
		}

		for _, hotel := range item.Net {
			providerRates = append(providerRates, hotel)
		}

		for _, hotel := range providerRates {

			if hotel.CheapestRoom == nil || hotel.CheapestRoom.Rate == nil {
				continue
			}

			hotelPrice.ProviderRates = append(hotelPrice.ProviderRates, &model.ProviderRate{

				ProviderId:     hotel.ProviderId,
				ProviderTotal:  hotel.CheapestRoom.Rate.Total + hotel.CheapestRoom.Rate.SurchargeTotal,
				UserCommission: hotel.CheapestRoom.Rate.GrossProfitOnline,
			})
		}

	}

	return priceLogDetails
}
