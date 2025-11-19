package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
)

type SearchFilterAction struct {
	Context *rrcontext.Context

	RegionRepository             repository.IRegionRepository
	AutocompleteRepository       repository.IAutocompleteRepository
	RapidRegionRepository        repository.IRapidRegionRepository
	HotelFacilityRepository      repository.IHotelFacilityRepository
	HotelCategoryRepository      repository.IHotelCategoryRepository
	HotelAccessibilityRepository repository.IHotelAccessibilityRepository
}

func NewSearchFilterAction(context *rrcontext.Context) *SearchFilterAction {
	return &SearchFilterAction{
		Context: context,

		RegionRepository:             context.RepositoryFactory.CreateRegionRepository(),
		AutocompleteRepository:       context.RepositoryFactory.CreateAutocompleteRepository(),
		RapidRegionRepository:        context.RepositoryFactory.CreateRapidRegionRepository(),
		HotelFacilityRepository:      context.RepositoryFactory.CreateHotelFacilityRepository(),
		HotelCategoryRepository:      context.RepositoryFactory.CreateHotelCategoryRepository(),
		HotelAccessibilityRepository: context.RepositoryFactory.CreateHotelAccessibilityRepository(),
	}
}

func (m *SearchFilterAction) GetSearchFilters(request *model.FilterRequest) *model.FilterResponse {

	autocomplete := m.AutocompleteRepository.Get(request.AutocompleteId)
	filterGroups := []*model.FilterGroup{}
	if autocomplete.RegionId > 0 {
		// populate Neighborhood
		neighborhoods := m.AutocompleteRepository.ListShortNeighborhoods(autocomplete.Id, 15)
		fmt.Println("neighborhoods:", neighborhoods)
		if len(neighborhoods) > 0 {
			filterGroup := &model.FilterGroup{}
			filterGroup.GroupName = "Neighbourhood"
			nei_items := []*model.GroupItem{}
			for _, neighborhood := range neighborhoods {
				nei_items = append(nei_items, &model.GroupItem{
					Id:   neighborhood.Id,
					Name: neighborhood.RegionName,
				})
				filterGroup.Items = nei_items
			}
			filterGroups = append(filterGroups, filterGroup)
		}

		// populate Points of Interest
		pois := m.ListPois(autocomplete.Id)
		if len(pois) > 0 {
			filterGroup := &model.FilterGroup{}
			filterGroup.GroupName = "Points of Interest"
			poi_items := []*model.GroupItem{}
			for _, poi := range pois {
				poi_items = append(poi_items, &model.GroupItem{
					Id:   poi.Id,
					Name: poi.RegionName,
				})
				filterGroup.Items = poi_items
			}
			filterGroups = append(filterGroups, filterGroup)
		}

		facilityGroups := m.HotelFacilityRepository.ListSortedGroups()
		if len(facilityGroups) > 0 {

			filterGroup := &model.FilterGroup{}
			filterGroup.GroupName = "Facilities"
			groupItems := []*model.GroupItem{}

			for _, group := range facilityGroups {
				groupItems = append(groupItems, &model.GroupItem{
					Id:   int64(group.Id),
					Name: group.Name,
				})
			}

			filterGroup.Items = groupItems
			filterGroups = append(filterGroups, filterGroup)
		}

		accessibilityGroups := m.HotelAccessibilityRepository.ListSortedGroups()
		if len(accessibilityGroups) > 0 {

			filterGroup := &model.FilterGroup{}
			filterGroup.GroupName = "Accessibility"
			groupItems := []*model.GroupItem{}

			for _, group := range accessibilityGroups {
				groupItems = append(groupItems, &model.GroupItem{
					Id:   int64(group.Id),
					Name: group.Name,
				})
			}

			filterGroup.Items = groupItems
			filterGroups = append(filterGroups, filterGroup)
		}

		hotelCategories := m.HotelCategoryRepository.ListSortedGroups()

		if len(hotelCategories) > 0 {

			filterGroup := &model.FilterGroup{}
			filterGroup.GroupName = "Property Types"
			groupItems := []*model.GroupItem{}

			for _, group := range hotelCategories {
				groupItems = append(groupItems, &model.GroupItem{
					Id:   int64(group.Id),
					Name: group.Name,
				})
			}

			filterGroup.Items = groupItems
			filterGroups = append(filterGroups, filterGroup)
		}

		return &model.FilterResponse{
			FilterGroups: filterGroups,
		}
	}

	return &model.FilterResponse{
		FilterGroups: filterGroups,
	}
}
