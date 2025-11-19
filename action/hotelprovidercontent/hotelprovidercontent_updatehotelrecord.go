package hotelprovidercontent

import (
	"fmt"
	"roomres/hbemodels/models"
	"roomres/model/hotelprovidercontent"
	"roomres/repository"
	"roomres/utils"
	"strconv"
)

func (m *HotelProviderContentAction) UpdateHotelRecord(providerId int, item *hotelprovidercontent.WebsiteHotelContent) {

	var hotelMappings = m.HotelMappingRepository.ListHotelMappingByProviderAndPrimaryProviderId(
		models.EAN,
		providerId,
		[]string{fmt.Sprintf("rap_%s", item.PropertyId)},
	)

	if len(hotelMappings) != 1 {
		return
	}

	hotelId, _ := strconv.Atoi(hotelMappings[0].SupplierId)

	var hotel = m.HotelRepository.Get(hotelId)

	if hotel == nil {
		return
	}

	if hotel.Name == item.Name {
		return
	}

	err := m.HotelRepository.SaveBasicUpdate(&repository.HotelBasicUpdate{
		HotelId: hotelId,
		Name:    item.Name,
	})

	if err != nil {

		m.Context.Log.LogEvent(utils.EventTypeError,
			fmt.Sprintf("UpdateHotelRecord -> SaveBasicUpdate %d", hotelId),
			fmt.Sprintf("%s", err),
		)

		return
	}

	var autocompleteItems = m.AutocompleteRepository.ListByTypeAndHotelList("Hotels", hotelMappings[0].SupplierId)

	if len(autocompleteItems) == 1 {

		if autocompleteItems[0].Destination == item.Name {
			return
		}

		err := m.AutocompleteRepository.SaveAutocompleteBasicUpdate(&repository.AutocompleteBasicUpdate{
			Id:          autocompleteItems[0].Id,
			Destination: item.Name,
		})

		if err != nil {

			m.Context.Log.LogEvent(utils.EventTypeError,
				fmt.Sprintf("UpdateHotelRecord -> SaveAutocompleteBasicUpdate %d", autocompleteItems[0].Id),
				fmt.Sprintf("%s", err),
			)
		}
	}
}
