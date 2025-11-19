package local

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"roomres/hbemodels/models"
	"roomres/model/rapid"
	"roomres/utils"
	"strconv"
	"strings"
)

type LocalPropertyFileContext struct {
	ActivePropertyListFileWriter *utils.TableWriter

	Counter int
}

var (
	LocalContentHeaders_ActivePropertyList = []string{
		"EANHotelID", "SequenceNumber", "Name", "Address1", "Address2", "City",
		"StateProvince", "PostalCode", "Country", "Latitude", "Longitude", "AirportCode",
		"PropertyCategory", "PropertyCurrency", "StarRating", "Confidence", "SupplierType", "Location",
		"ChainCodeID", "RegionID", "HighRate", "LowRate", "CheckInTime", "CheckOutTime", "TimeStamp",
		"master_provider_id", "master_provider_hotel_id",
	}
	LocalContentFileName_ActivePropertyList = "ActivePropertyList.csv"
)

/*
pv ActivePropertyList.csv | psql -h prod-roomres-db.camqub13jyir.ap-southeast-2.rds.amazonaws.com -d app -U postgres -p 5432 -c "COPY ActivePropertyList_tmp(\"EANHotelID\", \"SequenceNumber\", \"Name\", \"Address1\", \"Address2\", \"City\",\"StateProvince\", \"PostalCode\", \"Country\", \"Latitude\", \"Longitude\", \"AirportCode\",\"PropertyCategory\", \"PropertyCurrency\", \"StarRating\", \"Confidence\", \"SupplierType\", \"Location\",\"ChainCodeID\", \"RegionID\", \"HighRate\", \"LowRate\", \"CheckInTime\", \"CheckOutTime\", \"TimeStamp\",\"master_provider_id\", \"master_provider_hotel_id\") FROM stdin WITH delimiter ',' quote '\"' NULL AS '' csv header"
*/

func (m *LocalContentAction) CreateLocalPropertyFileContext(contentFolderPath string) *LocalPropertyFileContext {

	localPropertyFileContext := &LocalPropertyFileContext{}

	localPropertyFileContext.ActivePropertyListFileWriter = m.OpenLocalContentFile(contentFolderPath, LocalContentFileName_ActivePropertyList, LocalContentHeaders_ActivePropertyList)

	return localPropertyFileContext
}

func (m *LocalContentAction) PrepareHotelFiles(rapidContentFileName, contentFolderPath string) {

	localPropertyFileContext := m.CreateLocalPropertyFileContext(contentFolderPath)

	m.PrepareHotelFilesProcess(rapidContentFileName, localPropertyFileContext)
}

func (m *LocalContentAction) PrepareHotelFilesProcess(rapidContentFileName string, localPropertyFileContext *LocalPropertyFileContext) {

	var processorCallback = func(hotelData string) {

		var hotel *rapid.Hotel

		err := json.Unmarshal([]byte(hotelData), &hotel)

		if err != nil || hotel == nil || !hotel.Valid() {

			fmt.Printf("error parsing %s / %s \n", hotelData, err)

			return
		}

		writer := localPropertyFileContext.ActivePropertyListFileWriter

		/*
			LocalContentHeaders_ActivePropertyList  = []string{
				"EANHotelID","SequenceNumber","Name","Address1","Address2","City",
				"StateProvince","PostalCode","Country","Latitude","Longitude","AirportCode",
				"PropertyCategory","PropertyCurrency","StarRating","Confidence","SupplierType","Location",
				"ChainCodeID","RegionID","HighRate","LowRate","CheckInTime","CheckOutTime","TimeStamp",
				"master_provider_id", "master_provider_hotel_id",
			}
			LocalContentFileName_ActivePropertyList = "ActivePropertyList.csv"
		*/

		writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[0], strconv.Itoa(writer.CurrentIndex*-1))
		writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[1], "0")
		writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[2], hotel.Name)

		if hotel.Address != nil {
			writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[3], hotel.Address.Line1)
			writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[4], hotel.Address.Line2)
			writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[5], hotel.Address.City)
			writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[6], hotel.Address.State)
			writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[7], hotel.Address.PostalCode)
			writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[8], hotel.Address.CountryCode)
		}

		if hotel.Location != nil && hotel.Location.Coordinates != nil {
			writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[9], fmt.Sprintf("%.6f", hotel.Location.Coordinates.Latitude))
			writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[10], fmt.Sprintf("%.6f", hotel.Location.Coordinates.Longitude))
		}

		writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[11], "")

		if hotel.Category != nil {
			writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[12], hotel.Category.Id)
		}

		if hotel.OnsitePayment != nil {
			writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[13], hotel.OnsitePayment.Currency)
		}

		if hotel.Ratings != nil && hotel.Ratings.Property != nil && strings.ToLower(hotel.Ratings.Property.Type) == "star" {

			writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[14], hotel.Ratings.Property.Rating)
		}

		writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[15], "0")
		writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[16], "")
		writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[17], "")

		if hotel.Chain != nil {
			writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[18], hotel.Chain.Id)
		}

		writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[19], "")
		writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[20], "")
		writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[21], "")

		if hotel.CheckIn != nil {
			writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[22], hotel.CheckIn.BeginTime)
		}

		if hotel.CheckOut != nil {
			writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[23], hotel.CheckOut.Time)
		}

		writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[24], m.GetTimeStamp())

		writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[25], strconv.Itoa(models.RapidOTA))
		writer.SetCurrentValue(LocalContentHeaders_ActivePropertyList[26], fmt.Sprintf("rap_%s", hotel.PropertyId))

		m.WriteFlush(writer)

	}

	m.RapidContentFileReaderAll(rapidContentFileName, processorCallback)
}

func (m *LocalContentAction) RapidContentFileReaderAll(contentFileName string, processorCallback func(hotelData string)) {

	file, err := os.Open(contentFileName)
	defer file.Close()

	if err != nil {
		fmt.Printf("error to open file %s \n", err)
		return
	}

	buffReader := bufio.NewReader(file)

	zr, errZip := gzip.NewReader(buffReader)

	if errZip != nil {
		fmt.Printf("error to open Compressed CZ file %s \n", errZip)
		return
	}

	lineBuffReader := bufio.NewReader(zr)

	counter := 0

	for {

		line, err := lineBuffReader.ReadString('\n')

		if err != nil {
			fmt.Printf("read error: %s \n", err)
		}

		//fmt.Printf("read %s\n", line)

		//localContentAction.ImportHotel(line)

		processorCallback(line)

		counter++

		if counter%1000 == 0 {
			fmt.Printf("hotels processed %d \n", counter)
		}

		//time.Sleep(time.Second * 10)
	}

}
