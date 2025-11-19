package action

import (
	"encoding/json"
	"fmt"
	"roomres/model"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/utils"
	"strings"
)

func (m *ItineraryCustomerUrlAction) GetFbInterQuotePage(guid string) (*model.FbInterQuoteResponse, error) {

	response := &model.FbInterQuoteResponse{}

	itineraryQuota := m.ItineraryQuotaRepository.GetByGuid(guid)

	result := &model.ResponseItineraryCustomerQuota{
		CustomerQuote: &model.ItineraryQuota{},
	}

	json.Unmarshal([]byte(itineraryQuota.QuotaDetailsJson), result.CustomerQuote)

	itinerary := m.BookingItineraryRepository.Get(result.CustomerQuote.ItineraryId)

	var socialNetworkSetting model.SocialNetworkSetting

	json.Unmarshal(
		[]byte(m.ProfileRepository.GetVariable(itinerary.ProfileId, repository.SocialNetworkSettingEnum).Value),
		&socialNetworkSetting,
	)

	var data struct {
		PageUrl     string
		Title       string
		Description string
		ImageUrl    string
		FbAppId     string
	}

	if len(result.CustomerQuote.Multitours) > 0 && !utils.IsEmpty(result.CustomerQuote.Multitours[0].MainImage) {

		value, ok := result.CustomerQuote.Multitours[0].MainImage.(map[string]interface{})["originalUrl"]

		if ok && !utils.IsEmpty(value) {
			data.ImageUrl = value.(string)
		} else {
			data.ImageUrl = result.CustomerQuote.DestinationImageUrl
		}

	} else {
		data.ImageUrl = result.CustomerQuote.DestinationImageUrl
	}

	data.PageUrl = m.GenerateAgencyQuoteUrl(itinerary.ProfileId, itinerary.AgencyId, guid)
	data.Title = result.CustomerQuote.PackageName
	data.Description = result.CustomerQuote.PackageDescription
	data.FbAppId = socialNetworkSetting.FacebookAppId

	output, err := ExecuteTemplate(resource.CreateFbInterQuotePageTemplate(), &data)

	response.PageHtml = output

	return response, err
}

func (m *ItineraryCustomerUrlAction) GenerateAgencyQuoteUrl(profileId, agencyId int, guid string) string {

	agency := m.AgencyRepository.Get(agencyId)

	return m.GenerateQuoteUrl(profileId, agency.Name, guid)
}

func (m *ItineraryCustomerUrlAction) GenerateQuoteUrl(profileId int, agencyName, guid string) string {

	profileVariable := m.ProfileRepository.GetVariable(profileId, repository.WebSiteUrlEnum)

	return fmt.Sprintf("%s/CustomerQuote/%s?id=%s",
		profileVariable.Value,
		strings.Replace(agencyName, " ", "_", -1),
		guid)
}
