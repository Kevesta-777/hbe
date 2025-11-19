package pricelog

import (
	"roomres/model"
)

func (m *PriceLogAction) GenerateHotelMainDetails(payload *model.PricelogPayload) *model.PriceLogDetails {

	hotelDetailsRequest := payload.RequestValue.(*model.HotelDetailRequest)
	hotelDetailsResponse := payload.ResponseValue.(*model.HotelDetailResponse)

	priceLogDetails := &model.PriceLogDetails{
		ProfileId:     payload.ProfileId,
		AgencyId:      hotelDetailsRequest.AgencyId,
		UserId:        hotelDetailsRequest.UserId,
		RequestTypeId: model.PricelogPayloadTypeId_HotelMain,
		RequestedAt:   payload.RequestedAt,
		CheckIn:       hotelDetailsRequest.CheckIn,
		Los:           hotelDetailsRequest.GetLos(),
		HotelPrices:   []*model.PriceLogDetailsHotelPrice{},
	}

	if len(hotelDetailsResponse.Rooms) == 0 {
		return priceLogDetails
	}

	cheapestRoom := hotelDetailsResponse.Rooms[0]

	hotelPrice := &model.PriceLogDetailsHotelPrice{
		HotelId:       hotelDetailsRequest.HotelFilterId,
		ProviderRates: []*model.ProviderRate{},
	}

	priceLogDetails.HotelPrices = append(priceLogDetails.HotelPrices, hotelPrice)

	hotelPrice.ProviderRates = append(hotelPrice.ProviderRates, &model.ProviderRate{

		ProviderId:     cheapestRoom.Provider,
		ProviderTotal:  cheapestRoom.Total,
		UserCommission: cheapestRoom.Commission,

		ProviderRoomRates: []*model.ProviderRoomRate{},
	})

	for _, room := range hotelDetailsResponse.Rooms {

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

	return priceLogDetails
}
