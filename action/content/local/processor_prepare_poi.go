package local

import (
	"fmt"
	"roomres/model/rapid"
	"roomres/repository"
	"roomres/utils"
)

type LocalFilesPOIContext struct {
	POIFileWriter *utils.TableWriter

	Counter int
}

var (
	LocalContentHeaders_POI  = []string{"id", "property_id"}
	LocalContentFileName_POI = "POIPropertyMapping.csv"
)

//pv POIPropertyMapping.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY poipropertymapping_tmp(region_id, property_id) FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"

func (m *LocalContentAction) CreateLocalFilesPOIContext(contentFolderPath string) *LocalFilesPOIContext {

	localFilesContext := &LocalFilesPOIContext{}

	localFilesContext.POIFileWriter = m.OpenLocalContentFile(contentFolderPath, LocalContentFileName_POI, LocalContentHeaders_POI)

	return localFilesContext
}

func (m *LocalContentAction) PreparePOIHotelMappingFiles(contentFolderPath string) {

	context := m.CreateLocalFilesPOIContext(contentFolderPath)

	singlePois := m.RegionRepository.ListRegionsNOCityOrNeighborhoodParents()

	m.ProcessSinglePois(context, singlePois)

	linkedPois := m.RegionRepository.ListRegionsWithCityOrNeighborhoodParents()

	m.ProcessLinkedPois(context, linkedPois)
}

func (m *LocalContentAction) ProcessSinglePois(context *LocalFilesPOIContext, singlePois []*repository.RegionId) {

	fmt.Println("ProcessSinglePois> ", len(singlePois))

	for _, poiId := range singlePois {

		if context.Counter % 100 ==0 {
			fmt.Println("ProcessSinglePois ", context.Counter)
		}

		context.Counter++


		var region, _ = m.DownloadRegionById(fmt.Sprintf("%d", poiId.Id), PropertyMappingsOnlyExtendedOptions)

		if region == nil {
			continue
		}

		m.PreparePoiPropertyMapping(context, region)
	}
}

func (m *LocalContentAction) ProcessLinkedPois(context *LocalFilesPOIContext, linkedPois []*repository.RegionId) {

	fmt.Println("ProcessLinkedPois> ", len(linkedPois))

	for _, poiId := range linkedPois {

		if context.Counter % 100 ==0 {
			fmt.Println("ProcessLinkedPois ", context.Counter)
		}

		context.Counter++

		// get region with pois
		// got thru region pois ans save their extended property mappings

		var region, _ = m.DownloadRegionByIdWithRetries(fmt.Sprintf("%d", poiId.Id), PropertyMappingsOptions)

		if region == nil {
			continue
		}

		pois := region.GetDecendants(rapid.RegionType_point_of_interest)

		for _, poiId := range pois {

			var region, _ = m.DownloadRegionByIdWithRetries(poiId, PropertyMappingsOnlyExtendedOptions)

			if region == nil {
				continue
			}

			m.PreparePoiPropertyMapping(context, region)
		}
	}
}

func (m *LocalContentAction) PreparePoiPropertyMapping(context *LocalFilesPOIContext, region *rapid.Region) {

	if region.PropertyIdsExpanded == nil || len(region.PropertyIdsExpanded) == 0 {
		return
	}

	writer := context.POIFileWriter

	for _, propertyId := range region.PropertyIdsExpanded {

		writer.SetCurrentValue(LocalContentHeaders_POI[0], region.Id)
		writer.SetCurrentValue(LocalContentHeaders_POI[1], propertyId)

		m.WriteFlush(writer)
	}

}
