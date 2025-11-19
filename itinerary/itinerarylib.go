package itinerary

import (
	"fmt"
	repository "roomres/repository"
)

type BookingGroupSearchRequest struct {
	AgencyId           int    `json:"agencyId"`
	UserId             int    `json:"userId"`
	SearchCode         string `json:"searchCode"`
	IncludeOtherAgents int    `json:"includeOtherAgents"`
}

type BookingGroupSearchResponse struct {
	BookingGroups []*repository.BookingGroup `json:"bookingGroups"`
}

type ItineraryCodeRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`
}

type ItineraryCodeResponse struct {
	ItineraryCode string `json:"itineraryCode"`
}

type IItineraryApi interface {
	BookingGroupSearch(searchRequest *BookingGroupSearchRequest) *BookingGroupSearchResponse
	GenerateNewItineraryCode(itineraryCodeRequest *ItineraryCodeRequest) *ItineraryCodeResponse
}

func NewItineraryApi(
	itineraryRepository repository.IItineraryRepository,
	agencyRepository repository.IAgencyRepository,
	userRepository repository.IUserRepository) IItineraryApi {

	return &ItineraryApi{ItineraryRepository: itineraryRepository, AgencyRepository: agencyRepository, UserRepository: userRepository}
}

type ItineraryApi struct {
	ItineraryRepository repository.IItineraryRepository
	AgencyRepository    repository.IAgencyRepository
	UserRepository      repository.IUserRepository
}

func (m *ItineraryApi) BookingGroupSearch(searchRequest *BookingGroupSearchRequest) *BookingGroupSearchResponse {

	response := &BookingGroupSearchResponse{}

	if searchRequest.IncludeOtherAgents == 1 {

		response.BookingGroups = m.ItineraryRepository.SearchBookingGroupsByAgency(
			searchRequest.AgencyId,
			searchRequest.SearchCode)

	} else {

		response.BookingGroups = m.ItineraryRepository.SearchBookingGroupsByAgencyAndUser(
			searchRequest.AgencyId,
			searchRequest.UserId,
			searchRequest.SearchCode)
	}

	return response
}

func (m *ItineraryApi) GenerateNewItineraryCode(itineraryCodeRequest *ItineraryCodeRequest) *ItineraryCodeResponse {

	agency := m.AgencyRepository.Get(itineraryCodeRequest.AgencyId)
	user := m.UserRepository.Get(itineraryCodeRequest.UserId)

	prefix := fmt.Sprintf(agency.ItineraryCodePrefix, user.FirstName[:1], user.LastName[:1])

	itineraryCode := m.ItineraryRepository.GenerateNextItineraryCode(agency.Id, prefix, func(currVal int) int { return currVal + 1 })

	codeBody := fmt.Sprintf(agency.ItineraryCodeBody, prefix, itineraryCode.IncValue)

	return &ItineraryCodeResponse{ItineraryCode: codeBody}
}
