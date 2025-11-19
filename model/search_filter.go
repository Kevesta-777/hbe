package model

type FilterRequest struct {
	UserId         int   `json:"userId"`
	AgencyId       int   `json:"agencyId"`
	AutocompleteId int64 `json:"autocompleteId"`
}

type FilterResponse struct {
	FilterGroups []*FilterGroup `json:"filterGroups"`
}

type FilterGroup struct {
	GroupName string       `json:"groupName"`
	Items     []*GroupItem `json:"items"`
}

type GroupItem struct {
	Id   int64  `json:"id"`
	Name string `json:"name"`
}
