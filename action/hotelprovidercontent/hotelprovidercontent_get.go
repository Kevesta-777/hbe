package hotelprovidercontent

import (
	"encoding/json"
	"roomres/model/hotelprovidercontent"
	"roomres/repository"
)

func (m *HotelProviderContentAction) GetRooms(providerId int, hotelRef string) *hotelprovidercontent.Rooms {

	return m.GetRoomsByEnum(providerId, hotelRef, repository.ContentItemEnum_Rooms)
}

func (m *HotelProviderContentAction) GetPolicies(providerId int, hotelRef string) *hotelprovidercontent.Policy {

	return m.GetPoliciesByEnum(providerId, hotelRef, repository.ContentItemEnum_HotelPolicies)
}

func (m *HotelProviderContentAction) GetWebsiteContentByHotelId(hotelId int) *hotelprovidercontent.WebsiteHotelContent {

	return m.GetWebsiteContent(ProviderIdRapid, m.GetRapidSupplierIdByHotelId(hotelId))
}

func (m *HotelProviderContentAction) GetWebsiteContent(providerId int, hotelRef string) *hotelprovidercontent.WebsiteHotelContent {

	items := m.ListWebsiteContent(providerId, []string{hotelRef})

	if len(items) == 0 {
		return nil
	}

	return items[hotelRef]
}

func (m *HotelProviderContentAction) ListWebsiteContent(providerId int, hotelRefs []string) map[string]*hotelprovidercontent.WebsiteHotelContent {

	return m.ListWebsiteContentByEnum(providerId, hotelRefs, repository.ContentItemEnum_WebSite)
}

func (m *HotelProviderContentAction) GetWebsiteDescriptionContent(providerId int, hotelRef string) *hotelprovidercontent.WebsiteDescriptionHotelContent {

	return m.GetWebsiteDescriptionContentByEnum(providerId, hotelRef, repository.ContentItemEnum_WebSiteDescription)
}

func (m *HotelProviderContentAction) GetWebsiteContentByEnum(providerId int, hotelRef string) *hotelprovidercontent.WebsiteDescriptionHotelContent {

	return m.GetWebsiteDescriptionContentByEnum(providerId, hotelRef, repository.ContentItemEnum_WebSite)
}

func (m *HotelProviderContentAction) GetDescriptions(providerId int, hotelRef string) *hotelprovidercontent.Descriptions {

	return m.GetDescriptionsByEnum(providerId, hotelRef, repository.ContentItemEnum_Description)
}

func (m *HotelProviderContentAction) GetDescriptionsByEnum(providerId int, hotelRef string, contentItemEnum int) *hotelprovidercontent.Descriptions {

	var hotelProviderContent = m.HotelProviderContentRepository.GetByProviderHotelRefItemEnum(
		m.GetContentProviderId(providerId), hotelRef, contentItemEnum)

	if hotelProviderContent == nil {
		return nil
	}

	var descriptions *hotelprovidercontent.Descriptions

	err := json.Unmarshal([]byte(hotelProviderContent.ContentItemData), &descriptions)

	if err != nil {

		return nil
	}

	return descriptions
}

func (m *HotelProviderContentAction) GetRoomsByEnum(providerId int, hotelRef string, contentItemEnum int) *hotelprovidercontent.Rooms {

	var hotelProviderContent = m.HotelProviderContentRepository.GetByProviderHotelRefItemEnum(
		m.GetContentProviderId(providerId), hotelRef, contentItemEnum)

	if hotelProviderContent == nil {
		return nil
	}

	var rooms *hotelprovidercontent.Rooms

	err := json.Unmarshal([]byte(hotelProviderContent.ContentItemData), &rooms)

	if err != nil {

		return nil
	}

	return rooms
}

func (m *HotelProviderContentAction) GetPoliciesByEnum(providerId int, hotelRef string, contentItemEnum int) *hotelprovidercontent.Policy {

	var hotelProviderContent = m.HotelProviderContentRepository.GetByProviderHotelRefItemEnum(
		m.GetContentProviderId(providerId), hotelRef, contentItemEnum)

	if hotelProviderContent == nil {
		return nil
	}

	var policy *hotelprovidercontent.Policy

	err := json.Unmarshal([]byte(hotelProviderContent.ContentItemData), &policy)

	if err != nil {

		return nil
	}

	return policy
}

func (m *HotelProviderContentAction) ListWebsiteContentByEnum(providerId int, hotelRef []string, contentItemEnum int) map[string]*hotelprovidercontent.WebsiteHotelContent {

	indexedItems := map[string]*hotelprovidercontent.WebsiteHotelContent{}

	var hotelProviderContentItems = m.HotelProviderContentRepository.ListByProviderHotelRefsItemEnum(
		m.GetContentProviderId(providerId), hotelRef, contentItemEnum)

	for _, item := range hotelProviderContentItems {

		var content *hotelprovidercontent.WebsiteHotelContent

		err := json.Unmarshal([]byte(item.ContentItemData), &content)

		if err != nil {

			continue
		}

		indexedItems[item.HotelRef] = content
	}

	return indexedItems
}

func (m *HotelProviderContentAction) GetWebsiteDescriptionContentByEnum(providerId int, hotelRef string, contentItemEnum int) *hotelprovidercontent.WebsiteDescriptionHotelContent {

	var hotelProviderContent = m.HotelProviderContentRepository.GetByProviderHotelRefItemEnum(
		m.GetContentProviderId(providerId), hotelRef, contentItemEnum)

	if hotelProviderContent == nil {
		return nil
	}

	var content *hotelprovidercontent.WebsiteDescriptionHotelContent

	err := json.Unmarshal([]byte(hotelProviderContent.ContentItemData), &content)

	if err != nil {

		return nil
	}

	return content
}
