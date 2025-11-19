package action

import (
	"encoding/json"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"strings"

	. "github.com/ahmetb/go-linq"
)

func (m *ItineraryAction) SearchItineraries(searchRequest *model.ItinerarySearchRequest) *model.ItinerarySearchResponse {

	response := &model.ItinerarySearchResponse{}

	var (
		itineraries []*repository.Itinerary

		filter     func(itinerary *repository.Itinerary) bool
		statuses   []int
		searchText string
	)

	if searchRequest.ItineraryType == model.ItineraryTypeEnumHeld {
		statuses = []int{repository.ItineraryStatusHold}
		searchText = strings.ToUpper(searchRequest.SearchText)
		filter = func(itinerary *repository.Itinerary) bool {
			return true
		}
	} else if searchRequest.ItineraryType == model.ItineraryTypeEnumHeldByMeOnly {
		statuses = []int{repository.ItineraryStatusHold}
		searchText = strings.ToUpper(searchRequest.SearchText)
		filter = func(itinerary *repository.Itinerary) bool {
			return true
		}
	} else if searchRequest.ItineraryType == model.ItineraryTypeEnumHeldByCustomerOnly {
		statuses = []int{repository.ItineraryStatusHold}
		searchText = strings.ToUpper(searchRequest.SearchText)
		filter = func(itinerary *repository.Itinerary) bool {
			return true
		}
	} else if searchRequest.ItineraryType == model.ItineraryTypeEnumTemplate {
		statuses = []int{repository.ItineraryStatusTemplate, repository.ItineraryStatusTemplateDraft}
		searchText = ""
		filter = func(itinerary *repository.Itinerary) bool {
			return true
		}
	} else if searchRequest.ItineraryType == model.ItineraryTypeEnumItinerariesAndTemplates {
		statuses = []int{repository.ItineraryStatusCreated, repository.ItineraryStatusConfirmed, repository.ItineraryStatusNew, repository.ItineraryStatusExpired, repository.ItineraryStatusHold, repository.ItineraryStatusTemplate, repository.ItineraryStatusTemplateDraft}
		searchText = ""
		filter = func(itinerary *repository.Itinerary) bool {
			return true
		}
	} else if searchRequest.ItineraryType == model.ItineraryTypeEnumItineraries {
		statuses = []int{repository.ItineraryStatusCreated, repository.ItineraryStatusConfirmed, repository.ItineraryStatusNew, repository.ItineraryStatusExpired, repository.ItineraryStatusHold}
		searchText = ""
		filter = func(itinerary *repository.Itinerary) bool {
			return true
		}
	} else if searchRequest.ItineraryType == model.ItineraryTypeEnumCustom {
		statuses = []int{repository.ItineraryStatusCustomerSubmitedSelection}
		searchText = ""
		filter = func(itinerary *repository.Itinerary) bool {
			return true
		}
	} else {
		statuses = []int{repository.ItineraryStatusCreated, repository.ItineraryStatusExpired}
		searchText = strings.ToUpper(searchRequest.SearchText)
		filter = func(itinerary *repository.Itinerary) bool {

			if searchRequest.Status != model.ItinerarySearchStatusAll {

				if searchRequest.Status == model.ItinerarySearchStatusCurrent && itinerary.Status != repository.ItineraryStatusCreated {
					return false
				}

				if searchRequest.Status == model.ItinerarySearchStatusExpired && itinerary.Status != repository.ItineraryStatusExpired {
					return false
				}
			}

			return true
		}
	}

	userId := m.Context.User.Id
	allowToSeeAll := false

	if m.Context.User.IsAdmin() ||
		(m.Context.Agency.AgencySettingsParams != nil && m.Context.Agency.AgencySettingsParams.AgentsSeeAllBookings) {

		userId = searchRequest.UserId
		allowToSeeAll = true
	}

	itineraries = m.BookingItineraryRepository.ListByItineraryCode(
		searchRequest.AgencyId,
		userId,
		searchText,
		statuses,
		searchRequest.ItineraryType,
	)

	if len(itineraries) == 0 {

		itineraries = m.BookingItineraryRepository.ListByLeadCustomer(
			searchRequest.AgencyId,
			userId,
			searchText,
			statuses,
			searchRequest.ItineraryType,
		)
	}

	response.Itineraries = m.GenerateItineraryItems(itineraries, filter)

	if allowToSeeAll {

		users := m.UserRepository.ListByAgencyId(searchRequest.AgencyId)

		for _, user := range users {
			response.Agents = append(response.Agents, &model.User{
				Id:       user.Id,
				AgencyId: user.AgencyId,
				FullName: user.FullName(),
			})
		}
	}

	return response
}

func (m *ItineraryAction) GenerateItineraryItems(itineraries []*repository.Itinerary, filter func(itinerary *repository.Itinerary) bool) []*model.ItinerarySearchItem {

	var items []*model.ItinerarySearchItem

	for _, itinerary := range itineraries {

		if !filter(itinerary) {
			continue
		}

		user := m.UserRepository.Get(itinerary.UserId)

		item := &model.ItinerarySearchItem{

			ItineraryId:        itinerary.Id,
			ItineraryCode:      itinerary.Code,
			CreatedAt:          itinerary.CreatedAt,
			AgencyId:           itinerary.AgencyId,
			AgentName:          user.FullName(),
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
			IsCustomerHold: itinerary.IsCustomerHold,
			Status:         itinerary.Status,
		}

		items = append(items, item)
	}

	From(items).Sort(func(i interface{}, j interface{}) bool {

		itinerary1 := j.(*model.ItinerarySearchItem)
		itinerary2 := i.(*model.ItinerarySearchItem)

		return itinerary1.CreatedAt.Before(itinerary2.CreatedAt)

	}).ToSlice(&items)

	return items
}

func (m *ItineraryAction) SearchItinerariesTemplates(searchRequest *model.ItineraryTemplateSearchRequest) *model.ItinerarySearchResponse {

	response := &model.ItinerarySearchResponse{}

	searchText := searchRequest.SearchText
	affiliateProfile := m.AffiliateProfileRepository.Get(m.Context.Agency.AffiliateProfileId)

	agentSeeAllBookings := !affiliateProfile.AffiliateProfileDetails.Settings.AgentsSeeOnlyPersonalTemplates

	if affiliateProfile.Id == repository.AffiliateProfileIdRoomResEnum {

		if m.Context.User.IsAdmin() ||
			(m.Context.Agency.AgencySettingsParams != nil && m.Context.Agency.AgencySettingsParams.AgentsSeeAllBookings) {

			agentSeeAllBookings = true
		}
	}

	itineraries, totalCount := m.BookingItineraryRepository.ListItinerariesTemplates(
		searchRequest.AgencyId,
		searchText,
		searchRequest.UserId,
		agentSeeAllBookings, //!affiliateProfile.AffiliateProfileDetails.Settings.AgentsSeeOnlyPersonalTemplates,
		searchRequest.ItineraryType,
		searchRequest.Offset,
		searchRequest.Limit,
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
			Status:             itinerary.Status,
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
	response.TotalCount = totalCount

	return response
}
