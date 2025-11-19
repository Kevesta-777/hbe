package agencyprofile

import (
	"fmt"
	"roomres/model/agencyprofile"
	"roomres/repository"
	"roomres/utils"
	"sort"
	"time"
)

func (m *AgencyProfileAction) GetUserSavedSearches(request *agencyprofile.UserSavedSearchesRequest) *agencyprofile.UserSavedSearchesResponse {

	searchItems := m.UserSavedSearchesRepository.ListByUserId(request.UserId)

	sort.Slice(searchItems, func(i, j int) bool {
		return searchItems[i].CreatedAt.After(searchItems[j].CreatedAt)
	})

	response := &agencyprofile.UserSavedSearchesResponse{Items: []*agencyprofile.SavedSearch{}}

	for _, item := range searchItems {

		userSavedSearchDb := agencyprofile.NewUserSavedSearchDb(item)

		response.Items = append(response.Items, m.GenerateSavedSearchFromDb(userSavedSearchDb))
	}

	return response
}

func (m *AgencyProfileAction) GenerateSavedSearchFromDb(userSavedSearchDb *agencyprofile.UserSavedSearchDb) *agencyprofile.SavedSearch {

	item := userSavedSearchDb.SavedSearch

	return &agencyprofile.SavedSearch{
		Id:            item.Id,
		DateFrom:      item.DateFrom.Format(utils.LayoutDDMMYYYY_Backslash),
		DateTo:        item.DateTo.Format(utils.LayoutDDMMYYYY_Backslash),
		DestinationId: item.AutocompleteId,
		Destination:   item.Destination,
		Package: func() int {
			if userSavedSearchDb.Param == nil {
				return 1
			}
			return userSavedSearchDb.Param.Package
		}(),
		Rooms:          userSavedSearchDb.Rooms,
		DestinationUrl: userSavedSearchDb.GenerateDestinationUrl(),
		UserId:         item.UserId,
	}
}

func (m *AgencyProfileAction) RemoveUserSavedSearch(request *agencyprofile.UserSavedSearchRemoveRequest) *agencyprofile.UserSavedSearchRemoveResponse {

	err := m.UserSavedSearchesRepository.Delete(request.SearchId, request.UserId)

	if err != nil {
		fmt.Println("RemoveUserSavedSearch -> ", err)
	}

	return &agencyprofile.UserSavedSearchRemoveResponse{}
}

func (m *AgencyProfileAction) CreateUserSavedSearch(request *agencyprofile.UserSavedSearchCreateRequest) *agencyprofile.UsersSavedSearchCreateResponse {

	m.HbeSearchAction.AdjustSearchRequest(&request.SearchRequest)

	userSavedSearchDb := agencyprofile.NewUserSavedSearchDb(&repository.SavedSearch{
		Id:             0,
		UserId:         request.UserId,
		AutocompleteId: request.AutocompleteId,
		Destination:    request.Destination,
		DateFrom:       request.CheckInTime,
		DateTo:         request.CheckOutTime,
		RoomsJson:      "[]",
		ParamsJson:     "{}",
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	})

	userSavedSearchDb.Param = &agencyprofile.SavedSearchParam{Package: 1}

	if !request.Packaging {
		userSavedSearchDb.Param.Package = 0
	}

	userSavedSearchDb.Rooms = []*agencyprofile.SavedSearchRoom{}

	for _, room := range request.RequestedRooms {

		roomItem := &agencyprofile.SavedSearchRoom{
			Adults:   room.Adults,
			Children: room.Children,
		}

		userSavedSearchDb.Rooms = append(userSavedSearchDb.Rooms, roomItem)

		if room.ChildAges != nil && len(room.ChildAges) > 0 {

			roomItem.ChildAges = []int{}

			for _, age := range room.ChildAges {

				roomItem.ChildAges = append(roomItem.ChildAges, age.Age)
			}
		}
	}

	userSavedSearchDb.Preserve()

	err := m.UserSavedSearchesRepository.Create(userSavedSearchDb.SavedSearch)

	if err != nil {
		m.Context.Log.LogEvent(utils.EventTypeError, "CreateUserSavedSearch", err.Error())
	}

	return &agencyprofile.UsersSavedSearchCreateResponse{
		SavedSearch: *m.GenerateSavedSearchFromDb(userSavedSearchDb),
	}
}
