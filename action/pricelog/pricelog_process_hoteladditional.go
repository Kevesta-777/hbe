package pricelog

import (
	"roomres/model"
)

func (m *PriceLogAction) GenerateHotelAdditionalDetails(payload *model.PricelogPayload) *model.PriceLogDetails {

	hotelDetailsRequest := payload.RequestValue.(*model.HotelDetailRequest)
	providerHotelDetailsList := payload.ResponseValue.([]*model.ProviderHotelDetails)

	priceLogDetails := &model.PriceLogDetails{
		ProfileId:     payload.ProfileId,
		AgencyId:      hotelDetailsRequest.AgencyId,
		UserId:        hotelDetailsRequest.UserId,
		RequestTypeId: model.PricelogPayloadTypeId_HotelAdditionals,
		RequestedAt:   payload.RequestedAt,
		CheckIn:       hotelDetailsRequest.CheckIn,
		Los:           hotelDetailsRequest.GetLos(),
		HotelPrices:   []*model.PriceLogDetailsHotelPrice{},
	}

	if len(providerHotelDetailsList) == 0 {
		return priceLogDetails
	}

	for _, item := range providerHotelDetailsList {

		if len(item.Rooms) == 0 {
			continue
		}

		hotel := item.Hotel
		cheapestRoom := item.Rooms[0]

		hotelPrice := &model.PriceLogDetailsHotelPrice{
			HotelId:       hotelDetailsRequest.HotelFilterId,
			ProviderRates: []*model.ProviderRate{},
		}

		priceLogDetails.HotelPrices = append(priceLogDetails.HotelPrices, hotelPrice)

		hotelPrice.ProviderRates = append(hotelPrice.ProviderRates, &model.ProviderRate{

			ProviderId:     hotel.ProviderId,
			ProviderTotal:  cheapestRoom.Total,
			UserCommission: cheapestRoom.Commission,

			ProviderRoomRates: []*model.ProviderRoomRate{},
		})

		for _, room := range item.Rooms {

			providerRoomRate := &model.ProviderRoomRate{
				RoomName:       room.Description,
				ProviderTotal:  0,
				UserTotal:      room.Total,
				UserCommission: room.Commission,
				BoardType:      room.BoardType,
				Breakfast:      room.IncludesBreakfast,
				NonRefundable:  room.NonRefundable,
			}

			hotelPrice.ProviderRates[0].ProviderRoomRates = append(
				hotelPrice.ProviderRates[0].ProviderRoomRates,
				providerRoomRate)
		}
	}

	return priceLogDetails
}
