package action

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"roomres/model"
	"roomres/utils"
	"time"

	. "github.com/ahmetb/go-linq"
)

func (m *ItineraryAction) EnableTemplateAccessType(id int) error {
	itinerary := m.BookingItineraryRepository.Get(id)
	itinerary.TemplateAccessType = 1
	return m.BookingItineraryRepository.Save(itinerary)
}

func (m *ItineraryAction) DisableTemplateAccessType(id int) error {
	itinerary := m.BookingItineraryRepository.Get(id)
	itinerary.TemplateAccessType = 0
	return m.BookingItineraryRepository.Save(itinerary)
}

func (m *ItineraryAction) SetTemplateAccess(request *model.SetTemplateRequest) error {
	itinerary := m.BookingItineraryRepository.Get(request.Id)
	itinerary.TemplateAccessType = request.TemplateAccessType
	detail, _ := json.Marshal(request.TemplateAccessDetail)
	itinerary.TemplateAccessDetail = sql.NullString{
		String: string(detail),
		Valid:  true,
	}
	m.BookingItineraryRepository.Save(itinerary)

	if request.TemplateAccessDetail.ShareDefaultQuote == 1 && request.TemplateAccessType > 0 {
		//check default quote
		defaultQuote := m.ItineraryQuotaRepository.GetDefaultQuota(itinerary.Id, itinerary.AgencyId)

		if defaultQuote != nil {
			//get avaialble agencies
			agencyIds := m.GetAvailableAgencies(request)

			//clone quote to agencies
			for _, agencyId := range agencyIds {
				m.CloneDefaultQuote(itinerary.Id, defaultQuote.Id, agencyId)
			}
		}
	}

	return nil
}

func (m *ItineraryAction) CloneQuotes(itineraryId int) {

	itinerary := m.BookingItineraryRepository.Get(itineraryId)

	var templateAccessDetail model.TemplateAccessDetail

	if itinerary.TemplateAccessDetail.Valid {
		err := json.Unmarshal([]byte(itinerary.TemplateAccessDetail.String), &templateAccessDetail)

		if err != nil {
			fmt.Println("CloneQuotes ", itineraryId, "error", err)

			return
		}

	} else {
		return
	}

	if templateAccessDetail.ShareDefaultQuote == 1 && itinerary.TemplateAccessType > 0 {
		//check default quote
		defaultQuote := m.ItineraryQuotaRepository.GetDefaultQuota(itinerary.Id, itinerary.AgencyId)

		if defaultQuote != nil {
			//get avaialble agencies
			agencyIds := m.GetAvailableAgencies(&model.SetTemplateRequest{
				Id:                   0,
				TemplateAccessType:   itinerary.TemplateAccessType,
				TemplateAccessDetail: &templateAccessDetail,
			})

			//clone quote to agencies
			for _, agencyId := range agencyIds {

				fmt.Println("clone quote ", agencyId, defaultQuote.Id)

				m.CloneDefaultQuote(itinerary.Id, defaultQuote.Id, agencyId)
			}
		}
	}

}

func (m *ItineraryAction) GetAvailableAgencies(request *model.SetTemplateRequest) []int {
	result := []int{}
	agencyStatus := []int{1}
	agencies := m.AgencyRepository.ListByProfileAndStatus(request.TemplateAccessDetail.Profiles, agencyStatus)
	for _, agency := range agencies {
		result = append(result, agency.Id)
	}

	templateAccessType := request.TemplateAccessType
	if templateAccessType == 1 {
		return result
	}

	if templateAccessType == 2 {
		agencyIds := request.TemplateAccessDetail.IncludedAgencies

		From(result).Where(func(item interface{}) bool {
			agencyId := item.(int)

			for _, id := range agencyIds {
				if agencyId == id {
					return true
				}
			}

			return false
		}).ToSlice(&result)
	}

	if templateAccessType == 3 {
		agencyIds := request.TemplateAccessDetail.ExcludedAgencies

		From(result).Where(func(item interface{}) bool {
			agencyId := item.(int)

			for _, id := range agencyIds {
				if agencyId == id {
					return false
				}
			}

			return true
		}).ToSlice(&result)
	}

	return result
}

func (m *ItineraryAction) CloneDefaultQuotes(itineraryId int, quotaId int, agencies []int) []bool {
	responses := []bool{}

	closableChannel := utils.NewClosableChannel()
	var i int = 0
	var maxBatches int = 10

	if len(agencies) < maxBatches {
		maxBatches = len(agencies)
	}

	for i < maxBatches {
		go m.CloneDefaultQuoteChannel(closableChannel, itineraryId, quotaId, agencies[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = 15000

	for len(responses) < len(agencies) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			if response != nil {
				responses = append(responses, response.(bool))
			}
		case <-time.After(time.Duration(float64(time.Second) * remaining)):
			break
		}

		time2 := time.Now()
		duration := time2.Sub(time1)

		totalTime = time.Duration(float64(time.Second) * (totalTime.Seconds() + duration.Seconds()))

		if totalTime.Seconds() >= float64(smartTimeout) {
			closableChannel.Close()
			break
		}

		if i < len(agencies) {
			go m.CloneDefaultQuoteChannel(closableChannel, itineraryId, quotaId, agencies[i])
			i++
		}
	}

	return responses
}

func (m *ItineraryAction) CloneDefaultQuoteChannel(closableChannel *utils.ClosableChannel, itineraryId int, quotaId int, agencyId int) {
	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	response := m.CloneDefaultQuote(itineraryId, quotaId, agencyId)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- response
	})
}

func (m *ItineraryAction) CloneDefaultQuote(itineraryId int, quotaId int, agencyId int) bool {
	agency := m.AgencyRepository.Get(agencyId)
	affiliateProfile := m.AffiliateProfileRepository.Get(agency.AffiliateProfileId)
	agentsSeeOnlyPersonalTemplates := affiliateProfile.AffiliateProfileDetails.Settings.AgentsSeeOnlyPersonalTemplates

	//check if default quota already exists
	// if m.ItineraryQuotaRepository.HasDefaultQuota(itineraryId, agencyId) {
	// 	return false
	// }

	var agencySetting = m.AgencyRepository.GetSettings(agencyId)

	var logo string = ""
	if agencySetting != nil && agencySetting.AgencyLogo != nil && agencySetting.AgencyLogo.Url != "" {
		logo = agencySetting.AgencyLogo.Url
	}

	if logo == "" {
		if !agency.SettingsCheckVoucherUserAgencyLogoVsUserAvatar() && affiliateProfile != nil && affiliateProfile.AffiliateProfileDetails != nil && affiliateProfile.AffiliateProfileDetails.LogoVoucher != "" {
			logo = affiliateProfile.AffiliateProfileDetails.LogoVoucher
		} else {
			agencyDb, err := model.NewAgencyDbFromAgency(agency)
			if err == nil && agencyDb.Details != nil && agencyDb.Details.LogoLibrary != nil {
				if len(agencyDb.Details.LogoLibrary.Items) > 0 {
					logo = agencyDb.Details.LogoLibrary.Items[0].Url
				}
			}
		}
	}

	if agentsSeeOnlyPersonalTemplates {
		users := m.UserRepository.ListByAgencyId(agencyId)
		for _, user := range users {
			err, itineraryQuota := m.MetaRepository.CopyItineraryQuota(quotaId, agencyId)
			if err != nil {
				return false
			}

			quoteDetail := &model.ItineraryQuota{}
			json.Unmarshal([]byte(itineraryQuota.QuotaDetailsJson), quoteDetail)
			if logo != quoteDetail.AgencyLogo {
				quoteDetail.AgencyLogo = logo
				quoteDetailStr, _ := json.Marshal(quoteDetail)
				itineraryQuota.QuotaDetailsJson = string(quoteDetailStr)
				itineraryQuota.SharedUserId = user.Id
				m.ItineraryQuotaRepository.Save(itineraryQuota)
			}

			m.ItineraryQuotaRepository.UpdateDefaultQuotaByUser(itineraryQuota.Id, itineraryId, agencyId, user.Id)
		}
	} else {
		err, itineraryQuota := m.MetaRepository.CopyItineraryQuota(quotaId, agencyId)
		if err != nil {
			return false
		}

		quoteDetail := &model.ItineraryQuota{}
		json.Unmarshal([]byte(itineraryQuota.QuotaDetailsJson), quoteDetail)
		if logo != quoteDetail.AgencyLogo {
			quoteDetail.AgencyLogo = logo
			quoteDetailStr, _ := json.Marshal(quoteDetail)
			itineraryQuota.QuotaDetailsJson = string(quoteDetailStr)
			m.ItineraryQuotaRepository.Save(itineraryQuota)
		}

		m.ItineraryQuotaRepository.UpdateDefaultQuota(itineraryQuota.Id, itineraryId, agencyId)
	}

	return true
}
