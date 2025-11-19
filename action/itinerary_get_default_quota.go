package action

import (
	"roomres/model"
	"roomres/repository"
)

func (m *ItineraryAction) GetItineraryDefaultQuota(reqquest *repository.ItineraryRequest) *model.SimpleItineraryQuota {
	defaultQuote := m.ItineraryQuotaRepository.GetDefaultQuota(reqquest.ItineraryId, reqquest.AgencyId)

	result := &model.SimpleItineraryQuota{}
	if defaultQuote != nil {
		agency := m.AgencyRepository.Get(defaultQuote.AgencyId)
		result.Id = defaultQuote.Id
		result.ItineraryId = defaultQuote.ItineraryId
		result.AgencyId = defaultQuote.AgencyId
		result.AgencyName = agency.Name
		result.UserId = defaultQuote.UserId
		result.QuotaGuid = defaultQuote.QuotaGuid
		result.CustomerViews = defaultQuote.CustomerViews
		result.CustomerLikes = defaultQuote.CustomerLikes
	}
	return result
}
