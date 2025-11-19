package hbesearchlib

import (
	"roomres/action/loyalty"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/rrcontext"
)

func (m *HbeSearchEngine) CalculateLoyalty(loyaltyEarningContext *model.EarningContext,
	autocompleteId int,
	hotelSearchItems *models.HotelSearchItems) {

	//return /*removed as loyalty not required here*/

	for _, hotelSearchItem := range hotelSearchItems.Items {

		if hotelSearchItem.Ota != nil && hotelSearchItem.Ota.CheapestRoom != nil {

			loyaltyEarningContext.Items = append(loyaltyEarningContext.Items,
				&model.EarningContextItem{
					HotelId:        hotelSearchItem.HotelBasicInfo.HotelId,
					ProviderId:     hotelSearchItem.Ota.ProviderId,
					AutocompleteId: autocompleteId,
					BookingAmount:  hotelSearchItem.Ota.CheapestRoom.Rate.Total,
					Commission:     hotelSearchItem.Ota.CheapestRoom.Rate.GrossProfitOnline,
					Tag:            hotelSearchItem.Ota.CheapestRoom.Rate,
				},
			)
		}

		/*
			if hotelSearchItem.Net != nil && hotelSearchItem.SelectedNet.CheapestRoom!= nil {

				loyaltyEarningContext.Items = append(loyaltyEarningContext.Items,
					&model.EarningContextItem{
						HotelId:        hotelSearchItem.HotelBasicInfo.HotelId,
						ProviderId:     hotelSearchItem.SelectedNet.ProviderId,
						AutocompleteId: autocompleteId,
						BookingAmount: hotelSearchItem.SelectedNet.CheapestRoom.Rate.Total,

						Tag : hotelSearchItem.SelectedNet.CheapestRoom.Rate,
					},
				)
			}
		*/

	}

	loyaltyAction := loyalty.NewLoyaltyAction(&rrcontext.Context{

		Agency:            m.Agency,
		RepositoryFactory: m.RepositoryFactory,
		Log:               m.Log,
	})

	loyaltyScope := loyaltyAction.GenerateScope(loyaltyEarningContext)

	loyaltyCalculations := loyaltyAction.CalculateLoyaltyEarning(loyaltyEarningContext, loyaltyScope)

	if loyaltyCalculations == nil {
		return
	}

	for _, v := range loyaltyCalculations.Items {

		v.ContextItem.Tag.(*models.Rate).LoyaltyPoints = v.EarningPoints        //v.EarningPoints
		v.ContextItem.Tag.(*models.Rate).EarningRate = loyaltyScope.EarningRate //loyaltyScope.EarningRate
		v.ContextItem.Tag.(*models.Rate).CommissionMessage = loyaltyAction.GenerateCommissionMessage(
			v.ContextItem.ProviderId,
			loyaltyScope.EarningRate,
			v.EarningPoints,
			v.ContextItem.Commission/float32(hotelSearchItems.Items[0].Los)) //loyaltyScope.EarningRate
	}

}
