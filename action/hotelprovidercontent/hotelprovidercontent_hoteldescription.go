package hotelprovidercontent

import (
	"fmt"
	"roomres/repository"
)

func (m *HotelProviderContentAction) GetHotelDescription(hotelId int) *repository.HotelDescription {

	var rapidRef = m.GetRapidSupplierIdByHotelId(hotelId)
	var hotelDescriptionContent = m.GetWebsiteDescriptionContent(ProviderIdRapid, rapidRef)

	if hotelDescriptionContent == nil {

		fmt.Println("No Rapid Content >", rapidRef, "<", hotelId)

		var hotelDescription = m.HotelDescriptionRepository.Get(hotelId)
		return hotelDescription
	}

	hotelDescription := &repository.HotelDescription{
		HotelId:             hotelId,
		LanguageCode:        "EN",
		PropertyDescription: hotelDescriptionContent.FullDesc,
	}

	//fmt.Println("CONTENT CONTENT CONTENT CONTENT", hotelDescription.PropertyDescription)

	return hotelDescription
}
