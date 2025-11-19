package agencyprofile

import (
	"bytes"
	"encoding/json"
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
)

type UserSavedSearchesRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`
}

type UserSavedSearchesResponse struct {
	Items []*SavedSearch `json:"items"`
}

type SavedSearch struct {
	Id             int                `json:"id"`
	DateFrom       string             `json:"date_from"`
	DateTo         string             `json:"date_to"`
	DestinationId  int                `json:"dest_id"`
	Destination    string             `json:"destination"`
	Package        int                `json:"pkg"`
	Rooms          []*SavedSearchRoom `json:"rooms"`
	DestinationUrl string             `json:"url"`
	UserId         int                `json:"user_id"`
}

type SavedSearchRoom struct {
	Adults    int   `json:"adults"`
	Children  int   `json:"children"`
	ChildAges []int `json:"childAges,omitempty"`
}

type SavedSearchParam struct {
	Package int `json:"pkg"`
}

type UserSavedSearchDb struct {
	SavedSearch *repository.SavedSearch
	Rooms       []*SavedSearchRoom
	Param       *SavedSearchParam
}

func (m *UserSavedSearchDb) GenerateDestinationUrl() string {

	var buf bytes.Buffer

	buf.WriteString(fmt.Sprintf(`/search?dateFrom=%s&dateTo=%s&destination=%s&id=%d&`,
		m.SavedSearch.DateFrom.Format(utils.LayoutDD_Month_YYYY),
		m.SavedSearch.DateTo.Format(utils.LayoutDD_Month_YYYY),
		utils.UrlEncode(m.SavedSearch.Destination),
		m.SavedSearch.AutocompleteId))

	buf.WriteString("pkg=")

	if m.Param == nil {
		buf.WriteString("1")
	} else {
		buf.WriteString(fmt.Sprintf("%d", m.Param.Package))
	}

	buf.WriteString("&")

	if m.Rooms != nil {

		for i, room := range m.Rooms {

			buf.WriteString(fmt.Sprintf("room-%d-adults=%d", i, room.Adults))
			buf.WriteString("&")
			buf.WriteString(fmt.Sprintf("room-%d-children=%d", i, room.Children))
			buf.WriteString("&")

			for j := 0; j < room.Children; j++ {

				buf.WriteString(fmt.Sprintf("room-%d-child-%d-age=%d", i, j, room.ChildAges[j]))
				buf.WriteString("&")
			}
		}
	}

	buf.WriteString("roomsAmount=1")

	return buf.String()
}

func NewUserSavedSearchDb(itemDb *repository.SavedSearch) *UserSavedSearchDb {

	var rooms []*SavedSearchRoom

	err := json.Unmarshal([]byte(itemDb.RoomsJson), &rooms)

	if err != nil {
		fmt.Println("NewUserSavedSearchDb -> rooms []*SavedSearchRoom -> ", err)
	}

	var param *SavedSearchParam

	err = json.Unmarshal([]byte(itemDb.ParamsJson), &param)

	if err != nil {
		fmt.Println("NewUserSavedSearchDb -> param *SavedSearchParam -> ", err)
	}

	return &UserSavedSearchDb{
		SavedSearch: itemDb,
		Rooms:       rooms,
		Param:       param,
	}
}

func (m *UserSavedSearchDb) Preserve() {

	{
		data, err := json.Marshal(m.Param)

		if err != nil {
			fmt.Println("UserSavedSearchDb -> Param -> Preserve", err)
		}

		m.SavedSearch.ParamsJson = string(data)
	}

	{
		data, err := json.Marshal(m.Rooms)

		if err != nil {
			fmt.Println("UserSavedSearchDb -> Rooms -> Preserve", err)
		}

		m.SavedSearch.RoomsJson = string(data)
	}
}

type UserSavedSearchRemoveRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	SearchId int `json:"searchId"`
}

type UserSavedSearchRemoveResponse struct {
}

type UserSavedSearchCreateRequest struct {
	model.SearchRequest
}

type UsersSavedSearchCreateResponse struct {
	SavedSearch
}
