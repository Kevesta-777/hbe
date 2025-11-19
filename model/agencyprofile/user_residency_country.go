package agencyprofile

import "roomres/model"

type ResidencyCountryRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`
}

type ResidencyCountryResponse struct {
	Countries []*model.Country `json:"countries"`
}
