package agencyprofile

import (
	"roomres/model"
	"roomres/model/agencyprofile"
	"sort"
	"strings"
)

func (m *AgencyProfileAction) GetResidencyCountries(request *agencyprofile.ResidencyCountryRequest) *agencyprofile.ResidencyCountryResponse {

	results := []*model.Country{}
	countries := m.CountrySimpleRepository.List()
	for _, country := range countries {
		results = append(results, &model.Country{
			CountryId:   country.Id,
			CountryName: country.Name,
			CountryCode: country.Code,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return strings.Compare(results[i].CountryName, results[j].CountryName) < 0
	})

	return &agencyprofile.ResidencyCountryResponse{
		Countries: results,
	}
}
