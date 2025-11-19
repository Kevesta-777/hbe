package hbesearchlib

import (
	commissionprovider "roomres/hbemodels/commissionprovider"
	"roomres/hbemodels/models"
	roomresutils "roomres/utils"
)

func ApplyCommission(
	searchRequest *models.HotelSearchRequest,
	searchResponse *models.HotelSearchResponse,
	commissionProvider commissionprovider.ICommissionProvider) {

	for _, hotel := range searchResponse.Hotels {

		if hotel.CheapestRoom != nil {

			ApplyCommissionToRoomType(
				searchRequest,
				searchResponse,
				commissionProvider,
				hotel,
				hotel.CheapestRoom,
			)
		}
	}
}

func ApplyCommissionToRoomType(
	searchRequest *models.HotelSearchRequest,
	searchResponse *models.HotelSearchResponse,
	commissionProvider models.ICommissionProvider,
	hotel *models.Hotel,
	roomType *models.RoomType,
) {

	/*if roomType.IsPackage == 1 && IsNetRate(searchRequest.ProviderId) {

		//do nothing
		return

	} else*/
	if IsNetRate(searchRequest.ProviderId) {

		roomType.Rate.PerNight = roomresutils.Round(commissionProvider.CalculateSellRate(roomType.Rate.PerNight), 0.05)
		roomType.Rate.PerNightBase = roomresutils.Round(commissionProvider.CalculateSellRate(roomType.Rate.PerNightBase), 0.05)
		roomType.Rate.Total = roomresutils.Round(commissionProvider.CalculateSellRate(roomType.Rate.Total), 0.05)
		roomType.Rate.CommissionableTotal = roomresutils.Round(commissionProvider.CalculateSellRate(roomType.Rate.CommissionableTotal), 0.05)
		roomType.Rate.NightlyRateTotal = roomresutils.Round(commissionProvider.CalculateSellRate(roomType.Rate.NightlyRateTotal), 0.05)
		roomType.Rate.SurchargeTotal = roomresutils.Round(commissionProvider.CalculateSellRate(roomType.Rate.SurchargeTotal), 0.05)
		roomType.Rate.GrossProfitOnline = roomresutils.Round(commissionProvider.CalculateSellRate(roomType.Rate.GrossProfitOnline), 0.05)

	} else {

		hotel.CheapestRoom.Rate.GrossProfitOnline = roomresutils.Round(commissionProvider.CalculateCommission(hotel.CheapestRoom.Rate.GrossProfitOnline), 0.05)
	}
}

func IsPayAtHotelRate(providerId int) bool {
	return providerId == HotelCollectProviderId
}
