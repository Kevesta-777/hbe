package action

import (
	"encoding/json"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"

	. "github.com/ahmetb/go-linq"
)

func (m *ItineraryAction) SearchTemplates(searchRequest *model.ItinerarySearchRequest) *model.ItinerarySearchResponse {

	response := &model.ItinerarySearchResponse{}

	searchText := searchRequest.SearchText

	affiliateProfile := m.AffiliateProfileRepository.Get(m.Context.Agency.AffiliateProfileId)

	itineraries := m.BookingItineraryTemplateRepository.ListTemplates(
		searchRequest.AgencyId,
		searchText,
		0,
		searchRequest.UserId,
		!affiliateProfile.AffiliateProfileDetails.Settings.AgentsSeeOnlyPersonalTemplates,
	)

	var items []*model.ItinerarySearchItem

	for _, itinerary := range itineraries {

		item := &model.ItinerarySearchItem{
			ItineraryId:        itinerary.Id,
			ItineraryCode:      itinerary.Code,
			CreatedAt:          itinerary.CreatedAt,
			AgencyId:           itinerary.AgencyId,
			AgencyName:         itinerary.AgencyName,
			AgentName:          itinerary.AgentName,
			LeadCustomer:       itinerary.Name,
			TemplateAccessType: itinerary.TemplateAccessType,
			FirstCheckIn: func() string {
				if itinerary.FirstCheckIn.Valid {
					return itinerary.FirstCheckIn.Time.Format(utils.LayoutYYYYMMDD)
				}
				return ""
			}(),
			NumHotels: itinerary.NumHotels,
			HotelNames: func() []string {

				var hotelNames []string
				json.Unmarshal([]byte(itinerary.HotelNames), &hotelNames)

				return hotelNames
			}(),
			Guid:          itinerary.Guid,
			QuotaId:       itinerary.QuotaId,
			QuotaLogo:     itinerary.QuotaLogo,
			CustomerLikes: itinerary.CustomerLikes,
			CustomerViews: itinerary.CustomerViews,
		}

		items = append(items, item)
	}

	response.Itineraries = items

	return response
}

func (m *ItineraryAction) SearchTemplatesDraft(searchRequest *model.ItinerarySearchRequest) *model.ItinerarySearchResponse {

	response := &model.ItinerarySearchResponse{}

	searchText := searchRequest.SearchText

	itineraries := m.BookingItineraryTemplateRepository.ListTemplatesDraft(
		searchRequest.AgencyId,
		searchText,
		searchRequest.UserId,
	)

	var items []*model.ItinerarySearchItem

	for _, itinerary := range itineraries {

		item := &model.ItinerarySearchItem{
			ItineraryId:   itinerary.Id,
			ItineraryCode: itinerary.Code,
			CreatedAt:     itinerary.CreatedAt,
			AgencyId:      itinerary.AgencyId,
			AgencyName:    itinerary.AgencyName,
			AgentName:     itinerary.AgentName,
			LeadCustomer:  itinerary.Name,
			FirstCheckIn: func() string {
				if itinerary.FirstCheckIn.Valid {
					return itinerary.FirstCheckIn.Time.Format(utils.LayoutYYYYMMDD)
				}
				return ""
			}(),
			NumHotels: itinerary.NumHotels,
			HotelNames: func() []string {

				var hotelNames []string
				json.Unmarshal([]byte(itinerary.HotelNames), &hotelNames)

				return hotelNames
			}(),
		}

		items = append(items, item)
	}

	response.Itineraries = items

	return response
}

func (m *ItineraryAction) SearchGlobalTemplates(searchRequest *model.ItinerarySearchRequest, profileId int) *model.ItinerarySearchResponse {

	response := &model.ItinerarySearchResponse{}

	searchText := searchRequest.SearchText
	affiliateProfile := m.AffiliateProfileRepository.Get(m.Context.Agency.AffiliateProfileId)

	itineraries := m.BookingItineraryTemplateRepository.ListTemplates(
		searchRequest.AgencyId,
		searchText,
		1,
		searchRequest.UserId,
		!affiliateProfile.AffiliateProfileDetails.Settings.AgentsSeeOnlyPersonalTemplates,
	)

	filteredItineraries := []*repository.ItineraryTemplate{}
	From(itineraries).Where(func(item interface{}) bool {
		itinerary := item.(*repository.ItineraryTemplate)
		templateAccessType := itinerary.TemplateAccessType
		templateAccessDetailJson := itinerary.TemplateAccessDetail
		templateAccessDetail := &model.TemplateAccessDetail{}
		if templateAccessDetailJson.Valid {
			json.Unmarshal([]byte(templateAccessDetailJson.String), templateAccessDetail)
		}

		result := false
		for _, profile := range templateAccessDetail.Profiles {
			if profile == profileId {
				result = true
				break
			}
		}
		if !result {
			return false
		}

		if templateAccessType == 2 { //include policy
			result = false
			for _, agencyId := range templateAccessDetail.IncludedAgencies {
				if searchRequest.AgencyId == agencyId {
					result = true
					break
				}
			}

			return result
		}

		if templateAccessType == 3 { //exclude policy
			for _, agencyId := range templateAccessDetail.ExcludedAgencies {
				if searchRequest.AgencyId == agencyId {
					result = false
					break
				}
			}

			return result
		}

		return result
	}).ToSlice(&filteredItineraries)

	var items []*model.ItinerarySearchItem

	for _, itinerary := range filteredItineraries {

		item := &model.ItinerarySearchItem{
			ItineraryId:        itinerary.Id,
			ItineraryCode:      itinerary.Code,
			CreatedAt:          itinerary.CreatedAt,
			AgencyId:           itinerary.AgencyId,
			AgencyName:         itinerary.AgencyName,
			AgentName:          itinerary.AgentName,
			LeadCustomer:       itinerary.Name,
			TemplateAccessType: itinerary.TemplateAccessType,
			FirstCheckIn: func() string {
				if itinerary.FirstCheckIn.Valid {
					return itinerary.FirstCheckIn.Time.Format(utils.LayoutYYYYMMDD)
				}
				return ""
			}(),
			NumHotels: itinerary.NumHotels,
			HotelNames: func() []string {

				var hotelNames []string
				json.Unmarshal([]byte(itinerary.HotelNames), &hotelNames)

				return hotelNames
			}(),
			Guid:          itinerary.Guid,
			QuotaId:       itinerary.QuotaId,
			QuotaLogo:     itinerary.QuotaLogo,
			CustomerLikes: itinerary.CustomerLikes,
			CustomerViews: itinerary.CustomerViews,
		}

		items = append(items, item)
	}

	response.Itineraries = items

	return response
}

func (m *ItineraryAction) GetAgencyLogos() []string {

	logos := []string{}

	var agencySetting = m.AgencyRepository.GetSettings(m.Context.Agency.Id)

	if agencySetting != nil && agencySetting.AgencyLogo != nil && agencySetting.AgencyLogo.Url != "" {

		logos = append(logos, agencySetting.AgencyLogo.Url)
		//result.Itinerary.AgencyLogo = agencySetting.AgencyLogo.Url
	}

	var user = m.UserRepository.Get(m.Context.User.Id)

	if user != nil && user.UserSettings.HasAvatar() {

		logos = append(logos, user.UserSettings.Avatar.ImgUrl)
	}

	affiliateProfile := m.AffiliateProfileRepository.Get(m.Context.Agency.AffiliateProfileId)
	if affiliateProfile != nil && affiliateProfile.AffiliateProfileDetails != nil && affiliateProfile.AffiliateProfileDetails.LogoVoucher != "" {

		logos = append(logos, affiliateProfile.AffiliateProfileDetails.LogoVoucher)
	}

	agency := m.AgencyRepository.Get(m.Context.Agency.Id)
	agencyDb, err := model.NewAgencyDbFromAgency(agency)
	if err == nil && agencyDb.Details != nil && agencyDb.Details.LogoLibrary != nil {
		for _, logo := range agencyDb.Details.LogoLibrary.Items {
			logos = append(logos, logo.Url)
		}
	}

	return logos
}
