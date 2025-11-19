package local

import (
	"fmt"
	"roomres/model/rapid"
	"roomres/utils"
)

type LocalFilesAirportContext struct {
	AllAirportsFileWriter                           *utils.TableWriter
}

var (
	LocalContentHeaders_AllAirports  = []string{"airport_code", "property_id"}
	LocalContentFileName_AllAirports = "AllAirports.csv"
)

//pv AllAirports.csv| psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY airportpropertymapping_tmp(airport_code, property_id) FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"



func (m *LocalContentAction) CreateLocalFilesAirportContext(contentFolderPath string) *LocalFilesAirportContext {

	localFilesContext := &LocalFilesAirportContext{}

	localFilesContext.AllAirportsFileWriter = m.OpenLocalContentFile(contentFolderPath, LocalContentFileName_AllAirports, LocalContentHeaders_AllAirports)

	return localFilesContext
}


func (m *LocalContentAction) PrepareAirportHotelMappingFiles(contentFolderPath string) {

	context := m.CreateLocalFilesAirportContext(contentFolderPath)

	airports := m.GetAirports()

	fmt.Println("qqq ", airports)

	m.PrepareAllAirportMappings(airports, context)
}

func (m *LocalContentAction) PrepareAllAirportMappings(airports map[string]*rapid.Airport, context *LocalFilesAirportContext) {

	writer := context.AllAirportsFileWriter

	for airportCode, airport := range airports {

		if airport.PropertyIds == nil {
			continue
		}

		for _, propertyId := range airport.PropertyIds {
			writer.SetCurrentValue(LocalContentHeaders_AllAirports[0], airportCode)
			writer.SetCurrentValue(LocalContentHeaders_AllAirports[1], propertyId)

			m.WriteFlush(writer)
		}
	}
}
