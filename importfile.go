package main

import (
	"csvreader"
	"database/sql"
	"fmt"
	"log"
	"reflect"
	"strconv"

	_ "github.com/lib/pq"

	"time"

	"os"

	"errors"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/postgres"
)

func main() {

	if len(os.Args) == 0 {
		return
	}

	propertyfilename := os.Args[1]
	hotelimagesfilename := os.Args[2]
	propertyDescriptionFileName := os.Args[3]
	attributeFileName := os.Args[4]
	hotelAttributeLinkFileName := os.Args[5]
	parentRegionListFileName := os.Args[6]
	regionHotelMappingsFileName := os.Args[7]

	fmt.Println(parentRegionListFileName)

	//return

	enableupdates := true
	showcounters := true

	allHotels := ReadHotels(propertyfilename)

	ImportRegionHotelMapping(regionHotelMappingsFileName, enableupdates, allHotels)

	ImportParentPropertyList(parentRegionListFileName, enableupdates)

	return

	ImportAttributes(attributeFileName, enableupdates)

	ImportHotelAttributeLinks(hotelAttributeLinkFileName, enableupdates, allHotels)

	ImportHotelDescription(propertyDescriptionFileName, enableupdates, allHotels)

	ImportHotelImages(hotelimagesfilename, enableupdates, allHotels)

	ImportHotels(propertyfilename, enableupdates, showcounters)
}

func GetDbConnection() *gorm.DB {

	orm_db, orm_err := gorm.Open("postgres", "host=localhost port=5432 user=postgres password=postgres dbname=roomres sslmode=disable")

	if orm_err != nil {

		log.Fatal(orm_err)
	}

	return orm_db
}

func ImportRegionHotelMapping(regionHotelMappingFileName string, enableUpdates bool, allHotels map[int]int) {

	dbCnn := GetDbConnection()

	allRegionHotelMappings := ReadRegionHotelMappings(regionHotelMappingFileName, allHotels)

	var counterAll int = 0

	for hotelId, regions := range allRegionHotelMappings {

		if enableUpdates {
			tx := dbCnn.Begin()

			tx.Delete(RegionHotelMapping{}, "\"EANHotelID\"=?", hotelId)

			if tx.Error != nil {
				tx.Rollback()
				log.Fatal(tx.Error)
			}

			for _, regionId := range regions {

				var region *RegionHotelMapping = &RegionHotelMapping{RegionID: regionId, EANHotelID: hotelId, TimeStamp: time.Now()}

				tx.Create(region)

				if tx.Error != nil {
					tx.Rollback()
					log.Fatal(tx.Error)
				}
			}

			tx.Commit()

		}

		counterAll++

		if counterAll%100 == 0 {
			fmt.Printf("%d\n", counterAll)
		}
	}

	dbCnn.Close()
}

func ReadRegionHotelMappings(regionHotelMappingFileName string, allHotels map[int]int) map[int][]int64 {

	allRegionHotelMappings := map[int][]int64{}

	var reader = csvreader.NewCsvFileReaderSep(0, regionHotelMappingFileName, "|")

	var counter int = 0

	for reader.Read() {

		var regionHotelMapping *RegionHotelMapping = validateRegionHotelMappingRecord(reader)

		if _, ok := allHotels[regionHotelMapping.EANHotelID]; !ok {
			continue
		}

		if _, ok := allRegionHotelMappings[regionHotelMapping.EANHotelID]; !ok {
			allRegionHotelMappings[regionHotelMapping.EANHotelID] = []int64{}
		}

		allRegionHotelMappings[regionHotelMapping.EANHotelID] = append(allRegionHotelMappings[regionHotelMapping.EANHotelID], regionHotelMapping.RegionID)

		counter++

		if counter%100000 == 0 {
			fmt.Printf("%d\n", counter)
		}
	}

	reader.Close()

	return allRegionHotelMappings
}

func ImportParentPropertyList(parentPropertyListFileName string, enableUpdates bool) {

	dbCnn := GetDbConnection()

	var reader = csvreader.NewCsvFileReaderSep(0, parentPropertyListFileName, "|")
	var counterAll int = 0
	var counterNew int = 0
	var counterUpdate int = 0

	for reader.Read() {

		parentRegion := validateParentRegionRecord(reader)

		var currentParentRegion *ParentRegion = &ParentRegion{}

		var notFound bool = dbCnn.Where("\"RegionID\"=?", parentRegion.RegionID).First(currentParentRegion).RecordNotFound()

		if notFound {

			counterNew++

			if enableUpdates {

				dbCnn.Create(parentRegion)

				if dbCnn.Error != nil {
					log.Fatal(dbCnn.Error)
				}
			}
		} else {

			differences := GenerateDifferences(currentParentRegion, parentRegion)

			if len(differences.Items) > 0 {

				fmt.Printf("%[1]v - %[2]v\n", currentParentRegion, parentRegion)

				counterUpdate++
			}

			if enableUpdates && len(differences.Items) > 0 {

				dbCnn.Save(parentRegion)

				if dbCnn.Error != nil {
					log.Fatal(dbCnn.Error)
				}
			}
		}

		counterAll++

		if counterAll%100 == 0 {
			fmt.Printf("%[1]d-%[2]d-%[3]d\n", counterAll, counterUpdate, counterNew)
		}
	}

	reader.Close()

	dbCnn.Close()
}

func ImportHotelAttributeLinks(hotelAttributeLinkFileName string, enableUpdates bool, allHotels map[int]int) {

	dbCnn := GetDbConnection()

	allHotelAttributeLinks := ReadHotelAttributeLinks(hotelAttributeLinkFileName, allHotels)

	var counterAll int = 0

	for hotelId, hotelAttrbuteLinks := range allHotelAttributeLinks {

		if enableUpdates {
			tx := dbCnn.Begin()

			tx.Delete(HotelAttributeLink{}, "\"EANHotelID\"=?", hotelId)

			if tx.Error != nil {
				tx.Rollback()
				log.Fatal(tx.Error)
			}

			for _, hotelAttributeLink := range hotelAttrbuteLinks {

				tx.Create(hotelAttributeLink)

				if tx.Error != nil {
					tx.Rollback()
					log.Fatal(tx.Error)
				}
			}

			tx.Commit()

		}

		counterAll++

		if counterAll%1000 == 0 {
			fmt.Printf("%d\n", counterAll)
		}
	}

	dbCnn.Close()
}

func ReadHotelAttributeLinks(hotelAttributeLinkFileName string, allHotels map[int]int) map[int][]*HotelAttributeLink {

	allHotelAttributeLinks := map[int][]*HotelAttributeLink{}

	var reader = csvreader.NewCsvFileReaderSep(0, hotelAttributeLinkFileName, "|")

	var counter int = 0

	for reader.Read() {

		var hotelAttributeLink *HotelAttributeLink = validateHotelAttributeRecord(reader)

		if _, ok := allHotels[hotelAttributeLink.EANHotelID]; !ok {
			continue
		}

		if _, ok := allHotelAttributeLinks[hotelAttributeLink.EANHotelID]; !ok {
			allHotelAttributeLinks[hotelAttributeLink.EANHotelID] = []*HotelAttributeLink{}
		}

		allHotelAttributeLinks[hotelAttributeLink.EANHotelID] = append(allHotelAttributeLinks[hotelAttributeLink.EANHotelID], hotelAttributeLink)

		counter++

		if counter%10000 == 0 {
			fmt.Printf("%d\n", counter)
		}
	}

	reader.Close()

	return allHotelAttributeLinks
}

func ImportAttributes(attributeFileName string, enableUpdates bool) {

	orm_db, orm_err := gorm.Open("postgres", "host=localhost port=5432 user=postgres password=postgres dbname=roomres sslmode=disable")

	if orm_err != nil {

		log.Fatal(orm_err)
	}

	var reader = csvreader.NewCsvFileReaderSep(0, attributeFileName, "|")
	var counterAll int = 0
	var counterNew int = 0
	var counterUpdate int = 0

	for reader.Read() {

		attribute := validateAttributeRecord(reader)

		var currentAttribute *Attribute = &Attribute{}

		var notFound bool = orm_db.Where("\"AttributeID\"=?", attribute.AttributeId).First(currentAttribute).RecordNotFound()

		if notFound {

			counterNew++

			if enableUpdates {

				orm_db.Create(attribute)

				if orm_db.Error != nil {
					log.Fatal(orm_db.Error)
				}
			}
		} else {

			differences := GenerateDifferences(currentAttribute, attribute)

			if len(differences.Items) > 0 {
				counterUpdate++
			}

			if enableUpdates && len(differences.Items) > 0 {

				orm_db.Save(attribute)

				if orm_db.Error != nil {
					log.Fatal(orm_db.Error)
				}
			}
		}

		counterAll++

		if counterAll%100 == 0 {
			fmt.Printf("%[1]d-%[2]d-%[3]d\n", counterAll, counterUpdate, counterNew)
		}
	}

	reader.Close()

	orm_db.Close()

}

func ImportHotelDescription(hotelDescriptionFileName string, enableUpdates bool, allHotels map[int]int) {

	orm_db, orm_err := gorm.Open("postgres", "host=localhost port=5432 user=postgres password=postgres dbname=roomres sslmode=disable")

	if orm_err != nil {

		log.Fatal(orm_err)
	}

	var reader = csvreader.NewCsvFileReaderSep(0, hotelDescriptionFileName, "|")

	var counterAll int = 0
	var counterNew int = 0
	var counterUpdate int = 0

	for reader.Read() {

		var hotelDescription *HotelDescription = validateHotelDescriptionRecord(reader)

		if _, ok := allHotels[hotelDescription.EANHotelID]; !ok {
			continue
		}

		var currentHotelDescription *HotelDescription = &HotelDescription{}

		var notFound bool = orm_db.Where("\"EANHotelID\"=? and \"LanguageCode\"=?", hotelDescription.EANHotelID, hotelDescription.LanguageCode).First(currentHotelDescription).RecordNotFound()

		if notFound {

			counterNew++

			if enableUpdates {

				orm_db.Create(hotelDescription)

				if orm_db.Error != nil {
					log.Fatal(orm_db.Error)
				}
			}

		} else {
			differences := GenerateDifferences(currentHotelDescription, hotelDescription)

			if len(differences.Items) > 0 {
				counterUpdate++
			}

			if len(differences.Items) > 0 && enableUpdates {

				orm_db.Save(hotelDescription)

				if orm_db.Error != nil {
					log.Fatal(orm_db.Error)
				}
			}

		}

		counterAll++

		if counterAll%100 == 0 {
			fmt.Printf("%[1]d-%[2]d-%[3]d\n", counterAll, counterUpdate, counterNew)
		}
	}

	fmt.Printf("%[1]d-%[2]d-%[3]d\n", counterAll, counterUpdate, counterNew)

	reader.Close()

	orm_db.Close()
}

func ImportHotelImages(hotelImageFilename string, enableUpdates bool, allHotels map[int]int) {

	if len(hotelImageFilename) == 0 {
		return
	}

	var err error = nil //ValidateContentFile(hotelImageFilename, "EANHotelID", "DefaultImage")

	if err != nil {
		log.Fatal(err.Error())
	}

	fmt.Println("Hotel Image Validation file - OK")

	orm_db, orm_err := gorm.Open("postgres", "host=localhost port=5432 user=postgres password=postgres dbname=roomres sslmode=disable")

	if orm_err != nil {

		log.Fatal(orm_err)
	}

	var reader = csvreader.NewCsvFileReaderSep(0, hotelImageFilename, "|")

	allHotelImages := ReadHotelImages(reader, allHotels)

	err = ValidateHotelImages(allHotelImages)

	if err != nil {
		log.Fatal(err.Error())
	}

	var counter int = 0

	fmt.Println("Hotel Images Import")

	for hotelId, hotelImages := range allHotelImages {

		UpdateHotelImages(orm_db, hotelId, hotelImages)

		counter++

		if counter%100 == 0 {
			fmt.Printf("%[1]d/%[2]d\n", counter, len(allHotelImages))
		}
	}

	/*
		var prevHotelId int = 0
		var hotelImages []*HotelImage

		for reader.Read() {

			hotelImage := validateHotelImageRecord(reader)

			if hotelImage.EANHotelID != prevHotelId {

				if len(hotelImages) > 0 {

					fmt.Printf("%d\n", prevHotelId)

					UpdateHotelImages(orm_db, prevHotelId, hotelImages)

					hotelImages = hotelImages[0:0]

					break
				}

				prevHotelId = hotelImage.EANHotelID
			}

			hotelImages = append(hotelImages, hotelImage)
		}*/

	reader.Close()

	orm_db.Close()
}

func ReadHotels(fileName string) map[int]int {

	var reader = csvreader.NewCsvFileReaderSep(0, fileName, "|")

	allHotels := ReadHotelsFromReader(reader)

	reader.Close()

	return allHotels
}

func ReadHotelsFromReader(reader *csvreader.CsvFileReader) map[int]int {

	allHotels := map[int]int{}

	var counter int = 0
	var ok bool

	for reader.Read() {

		hotel := validatePropertyRecord(reader)

		if _, ok = allHotels[hotel.EANHotelID]; !ok {
			allHotels[hotel.EANHotelID] = hotel.EANHotelID
		}

		counter++

		if counter%10000 == 0 {
			fmt.Printf("%d\n", counter)
		}
	}

	return allHotels
}

func ReadHotelImages(reader *csvreader.CsvFileReader, allHotels map[int]int) map[int][]*HotelImage {

	allHotelImages := map[int][]*HotelImage{}

	var counter int = 0
	var ok bool

	for reader.Read() {

		hotelImage := validateHotelImageRecord(reader)

		if _, ok = allHotels[hotelImage.EANHotelID]; !ok {
			continue
		}

		if _, ok = allHotelImages[hotelImage.EANHotelID]; !ok {
			allHotelImages[hotelImage.EANHotelID] = []*HotelImage{}
		}

		allHotelImages[hotelImage.EANHotelID] = append(allHotelImages[hotelImage.EANHotelID], hotelImage)

		counter++

		if counter%100000 == 0 {
			fmt.Printf("%d\n", counter)
		}
	}

	return allHotelImages
}

func ValidateHotelImages(allHotelImages map[int][]*HotelImage) error {

	for hotelId, hotelImages := range allHotelImages {

		var foundDefault bool = false

		for _, hotel := range hotelImages {

			var defaultImage bool = hotel.DefaultImage

			if defaultImage && foundDefault {
				//fmt.Printf(fmt.Sprintf("multiple default images found for HotelId %[1]d", hotelId))
				//return errors.New(fmt.Sprintf("multiple default images found for HotelId %[1]d", hotelId))
			}

			foundDefault = foundDefault || defaultImage
		}

		if len(hotelImages) == 0 {
			return errors.New(fmt.Sprintf("no images found for HotelId %[1]d", hotelId))
		}

		if !foundDefault {

			//fmt.Printf(fmt.Sprintf("default image not found for HotelId %[1]d %[2]d", hotelId, len(hotelImages)))

			//return errors.New(fmt.Sprintf("default image not found for HotelId %[1]d", hotelId))
		}
	}

	return nil
}

func UpdateHotelImages(dbCon *gorm.DB, hotelId int, hotelImages []*HotelImage) {

	tx := dbCon.Begin()

	tx.Delete(HotelImage{}, "\"EANHotelID\"=?", hotelId)

	if tx.Error != nil {

		tx.Rollback()

		log.Fatal(tx.Error)
	}

	for _, hotelImage := range hotelImages {

		if err := tx.Create(&hotelImage).Error; err != nil {

			tx.Rollback()

			log.Fatal(err)
		}
	}

	tx.Commit()
}

func ValidateContentFile(fileName string, primaryFieldName string, singleFlagFieldName string) error {

	var reader = csvreader.NewCsvFileReaderSep(0, fileName, "|")

	prevPrimaryHistory := map[string]int{}
	var prevPrimaryId string = ""
	var counter int = 0
	var singleFlagFound bool = false

	for reader.Read() {

		var primaryId = reader.GetCurrent(primaryFieldName)

		if primaryId != prevPrimaryId {

			if prevPrimaryId != "" {

				if _, ok := prevPrimaryHistory[primaryId]; ok {

					fmt.Printf("Sequencial Validation Failure for ID:" + primaryId + "\n")

					//return errors.New("Sequencial Validation Failure for ID:" + primaryId)
				}

				if !singleFlagFound {

					fmt.Printf("Single Flag " + singleFlagFieldName + " for ID:" + primaryId + " not found\n")

					//return errors.New("Single Flag " + singleFlagFieldName + " for ID:" + primaryId + " not found")
				}

				if counter > 5000 {
					break
				}
			}

			prevPrimaryId = primaryId
			singleFlagFound = false
		}

		prevPrimaryHistory[primaryId]++
		singleFlag, err := strconv.ParseBool(reader.GetCurrent(singleFlagFieldName))

		if err != nil {
			return err
		}

		if singleFlag && singleFlagFound {
			return errors.New("Single Flag " + singleFlagFieldName + " for ID:" + primaryId + " not found more than one time\n")
		}

		singleFlagFound = singleFlag || singleFlagFound

		counter++

		if counter%10000 == 0 {
			fmt.Printf("%d\n", counter)
		}
	}

	reader.Close()

	return nil
}

func ImportHotels(propertyfilename string, enableupdates bool, showcounters bool) {

	if len(propertyfilename) == 0 {
		return
	}

	orm_db, orm_err := gorm.Open("postgres", "host=localhost port=5432 user=postgres password=postgres dbname=roomres sslmode=disable")

	if orm_err != nil {

		log.Fatal(orm_err)
	}

	db, err := sql.Open("postgres", "host=localhost port=5432 user=postgres password=postgres dbname=roomres sslmode=disable")
	//db, err := sql.Open("postgres", "postgres://postgres:postgres@localhost/roomres?sslmode=verify-full")
	if err != nil {
		log.Fatal(err)
	}

	//"/Users/dmitrymarenkin/golibs/src/roomres/ActivePropertyList.txt"
	var reader = csvreader.NewCsvFileReaderSep(0, propertyfilename, "|")

	var enableUpdates bool = enableupdates
	var numberOfDifferences int = 0
	var numberOfHotelsToMatch int = 0
	var notFoundHotels int = 0

	for reader.Read() {

		var fileRecord = validatePropertyRecord(reader)

		//fmt.Printf(fmt.Sprintf("%[1]d %[2]d %[3]s\n", fileRecord.EANHotelID, fileRecord.SequenceNumber, fileRecord.CheckInTime))

		var fileRecordDb *FileRecord = &FileRecord{}

		row := db.QueryRow("select \"EANHotelID\", \"SequenceNumber\", \"Name\", \"Address1\", \"Address2\", \"City\", \"StateProvince\", \"PostalCode\", \"Country\", \"Latitude\", \"Longitude\", \"AirportCode\", \"PropertyCategory\", \"PropertyCurrency\", \"StarRating\", \"Confidence\", \"SupplierType\", \"Location\", \"ChainCodeID\", \"RegionID\", \"HighRate\", \"LowRate\", \"CheckInTime\", \"CheckOutTime\" from activepropertylist where \"EANHotelID\" = " + strconv.Itoa(fileRecord.EANHotelID))

		if row != nil {

			err = row.Scan(&fileRecordDb.EANHotelID, &fileRecordDb.SequenceNumber, &fileRecordDb.Name, &fileRecordDb.Address1, &fileRecordDb.Address2, &fileRecordDb.City, &fileRecordDb.StateProvince, &fileRecordDb.PostalCode, &fileRecordDb.Country, &fileRecordDb.Latitude, &fileRecordDb.Longitude, &fileRecordDb.AirportCode, &fileRecordDb.PropertyCategory, &fileRecordDb.PropertyCurrency, &fileRecordDb.StarRating, &fileRecordDb.Confidence, &fileRecordDb.SupplierType, &fileRecordDb.Location, &fileRecordDb.ChainCodeID, &fileRecordDb.RegionID, &fileRecordDb.HighRate, &fileRecordDb.LowRate, &fileRecordDb.CheckInTime, &fileRecordDb.CheckOutTime)

			//fmt.Println(fileRecordDb.Name.String)
			//fmt.Printf(fmt.Sprintf("%[1]d - %[2]d\n", fileRecordDb.EANHotelID, fileRecord.EANHotelID))

			if err != nil {

				if err == sql.ErrNoRows {
					notFoundHotels++
					continue
				}

				log.Fatal(err.Error())
			}

			difference := GenerateDifferences(fileRecordDb, fileRecord)

			if len(difference.Items) > 0 {

				//fmt.Printf("Hotel ID : %d\n", fileRecord.EANHotelID)

				for _, item := range difference.Items {

					fmt.Printf("%d, %s, %s, %s\n", fileRecord.EANHotelID, item.Name, item.ValueOld, item.ValueNew)

					/*
						fmt.Printf(" Field Name : %s\n", item.Name)
						fmt.Printf("  Old : %s\n", item.ValueOld)
						fmt.Printf("  New : %s\n", item.ValueNew)
					*/

				}

				if enableUpdates {
					fmt.Printf("%s", fileRecord.Name.String)

					fileRecord.TimeStamp = time.Now()

					orm_db.Model(&fileRecord).Select("Name", "Address1", "Address2", "CheckInTime", "CheckOutTime", "TimeStamp").Save(&fileRecord)
				}

				numberOfDifferences++
			}
			numberOfHotelsToMatch++

			if showcounters && numberOfHotelsToMatch%100 == 0 {
				fmt.Printf(fmt.Sprintf("stats: %[1]d-%[2]d-%[3]d", numberOfHotelsToMatch, numberOfDifferences, notFoundHotels))
			}
		}

	}

	fmt.Printf(fmt.Sprintf("stats: %[1]d-%[2]d-%[3]d", numberOfHotelsToMatch, numberOfDifferences, notFoundHotels))

	defer db.Close()

	defer orm_db.Close()

	defer reader.Close()
}

func GenerateDifferences(valueOld, valueNew interface{}) *DifferenceEntity {

	difference := &DifferenceEntity{Items: []*DifferenceEntityItem{}}

	valueOldMap := GenerateFieldValueMap(valueOld)
	valueNewMap := GenerateFieldValueMap(valueNew)

	for fieldName, fieldNewValue := range valueNewMap {

		if fieldOldValue, ok := valueOldMap[fieldName]; ok {

			if !CompareFieldValues(fieldOldValue, fieldNewValue) {
				difference.Items = append(difference.Items,
					&DifferenceEntityItem{
						Name:     fieldName,
						ValueOld: fmt.Sprintf("%v", fieldOldValue),
						ValueNew: fmt.Sprintf("%v", fieldNewValue)})

			}

		} else {
			log.Fatal("New Field Found :", fieldName)
		}
	}

	return difference
}

func GenerateFieldValueMap(value interface{}) map[string]interface{} {

	valueEl := reflect.ValueOf(value).Elem()

	valueMap := map[string]interface{}{}

	for i := 0; i < valueEl.NumField(); i++ {

		valueField := valueEl.Field(i)
		valueTypeField := valueEl.Type().Field(i)

		if valueTypeField.Tag.Get("gorm") != "-" && valueTypeField.Tag.Get("comparison") != "-" {

			valueMap[valueTypeField.Name] = valueField.Interface()
		}
	}

	return valueMap
}

func CompareFieldValues(fieldValueA, fieldValueB interface{}) bool {

	return reflect.DeepEqual(fieldValueA, fieldValueB)
}

type DifferenceEntity struct {
	EntityRef string

	Items []*DifferenceEntityItem
}

type DifferenceEntityItem struct {
	Name     string
	ValueOld string
	ValueNew string
}

type FileRecordUpdate struct {
	EANHotelID   int
	Name         sql.NullString
	Address1     sql.NullString
	Address2     sql.NullString
	CheckInTime  sql.NullString
	CheckOutTime sql.NullString
}

type RegionHotelMapping struct {
	EANHotelID    int   `gorm:"column:EANHotelID"`
	EANHotelIDerr error `recordtype:"error" gorm:"-"`

	RegionID    int64 `gorm:"column:RegionID"`
	RegionIDerr error `recordtype:"error" gorm:"-"`

	TimeStamp time.Time `comparison:"-" gorm:"column:TimeStamp"`
}

func (m *RegionHotelMapping) TableName() string {
	return "regioneanhotelidmapping"
}

func validateRegionHotelMappingRecord(reader *csvreader.CsvFileReader) *RegionHotelMapping {

	var regionHotelMapping *RegionHotelMapping = &RegionHotelMapping{}

	regionHotelMapping.EANHotelID, regionHotelMapping.EANHotelIDerr = strconv.Atoi(reader.GetCurrent("EANHotelID"))
	regionHotelMapping.RegionID, regionHotelMapping.RegionIDerr = strconv.ParseInt(reader.GetCurrent("RegionID"), 10, 64)

	regionHotelMapping.TimeStamp = time.Now()

	return regionHotelMapping
}

type ParentRegion struct {
	RegionID    int64 `gorm:"primary_key;column:RegionID"`
	RegionIDerr error `recordtype:"error" gorm:"-"`

	RegionType    sql.NullString `gorm:"column:RegionType"`
	RegionTypeerr error          `recordtype:"error" gorm:"-"`

	RelativeSignificance    sql.NullString `gorm:"column:RelativeSignificance"`
	RelativeSignificanceerr error          `recordtype:"error" gorm:"-"`

	SubClass    sql.NullString `gorm:"column:SubClass"`
	SubClasserr error          `recordtype:"error" gorm:"-"`

	RegionName    sql.NullString `gorm:"column:RegionName"`
	RegionNameerr error          `recordtype:"error" gorm:"-"`

	RegionNameLong    sql.NullString `gorm:"column:RegionNameLong"`
	RegionNameLongerr error          `recordtype:"error" gorm:"-"`

	ParentRegionID    int64 `gorm:"column:ParentRegionID"`
	ParentRegionIDerr error `recordtype:"error" gorm:"-"`

	ParentRegionType    sql.NullString `gorm:"column:ParentRegionType"`
	ParentRegionTypeerr error          `recordtype:"error" gorm:"-"`

	ParentRegionName    sql.NullString `gorm:"column:ParentRegionName"`
	ParentRegionNameerr error          `recordtype:"error" gorm:"-"`

	ParentRegionNameLong    sql.NullString `gorm:"column:ParentRegionNameLong"`
	ParentRegionNameLongerr error          `recordtype:"error" gorm:"-"`

	TimeStamp time.Time `comparison:"-" gorm:"column:TimeStamp"`
}

func (m *ParentRegion) TableName() string {
	return "parentregionlist"
}

func validateParentRegionRecord(reader *csvreader.CsvFileReader) *ParentRegion {

	var parentRegion *ParentRegion = &ParentRegion{}

	parentRegion.RegionID, parentRegion.RegionIDerr = strconv.ParseInt(reader.GetCurrent("RegionID"), 10, 64)
	parentRegion.RegionType, parentRegion.RegionTypeerr = ReadNullableString(reader.GetCurrent("RegionType"))
	parentRegion.RelativeSignificance, parentRegion.RelativeSignificanceerr = ReadNullableString(reader.GetCurrent("RelativeSignificance"))
	parentRegion.SubClass, parentRegion.SubClasserr = ReadNullableString(reader.GetCurrent("SubClass"))
	parentRegion.RegionName, parentRegion.RegionNameerr = ReadNullableString(reader.GetCurrent("RegionName"))
	parentRegion.RegionNameLong, parentRegion.RegionNameLongerr = ReadNullableString(reader.GetCurrent("RegionNameLong"))

	parentRegion.ParentRegionID, parentRegion.ParentRegionIDerr = strconv.ParseInt(reader.GetCurrent("ParentRegionID"), 10, 64)
	parentRegion.ParentRegionType, parentRegion.ParentRegionTypeerr = ReadNullableString(reader.GetCurrent("ParentRegionType"))
	parentRegion.ParentRegionName, parentRegion.ParentRegionNameerr = ReadNullableString(reader.GetCurrent("ParentRegionName"))

	parentRegion.ParentRegionNameLong, parentRegion.ParentRegionNameLongerr = ReadNullableString(reader.GetCurrent("ParentRegionNameLong"))

	parentRegion.TimeStamp = time.Now()

	return parentRegion
}

type HotelAttributeLink struct {
	EANHotelID    int   `gorm:"column:EANHotelID"`
	EANHotelIDerr error `recordtype:"error" gorm:"-"`

	AttributeId    int   `gorm:";column:AttributeID"`
	AttributeIderr error `recordtype:"error" gorm:"-"`

	LanguageCode    string `gorm:"column:LanguageCode"`
	LanguageCodeerr error  `recordtype:"error" gorm:"-"`

	AppendTxt     string `gorm:"column:AppendTxt"`
	AppendTxtcerr error  `recordtype:"error" gorm:"-"`

	TimeStamp time.Time `comparison:"-" gorm:"column:TimeStamp"`
}

func (m *HotelAttributeLink) TableName() string {
	return "propertyattributelink"
}

func validateHotelAttributeRecord(reader *csvreader.CsvFileReader) *HotelAttributeLink {

	var hotelAttributeLink *HotelAttributeLink = &HotelAttributeLink{}

	hotelAttributeLink.EANHotelID, hotelAttributeLink.EANHotelIDerr = strconv.Atoi(reader.GetCurrent("EANHotelID"))
	hotelAttributeLink.AttributeId, hotelAttributeLink.AttributeIderr = strconv.Atoi(reader.GetCurrent("AttributeId"))
	hotelAttributeLink.LanguageCode = reader.GetCurrent("LanguageCode")
	hotelAttributeLink.AppendTxt = reader.GetCurrent("AppendTxt")

	hotelAttributeLink.TimeStamp = time.Now()

	return hotelAttributeLink
}

type Attribute struct {
	AttributeId    int   `gorm:"primary_key;column:AttributeID"`
	AttributeIderr error `recordtype:"error" gorm:"-"`

	LanguageCode    string `gorm:"column:LanguageCode"`
	LanguageCodeerr error  `recordtype:"error" gorm:"-"`

	AttributeDesc    string `gorm:"column:AttributeDesc"`
	AttributeDescerr error  `recordtype:"error" gorm:"-"`

	Type        string `gorm:"column:Type"`
	TypeDescerr error  `recordtype:"error" gorm:"-"`

	SubType    string `gorm:"column:SubType"`
	SubTypeerr error  `recordtype:"error" gorm:"-"`

	TimeStamp time.Time `comparison:"-" gorm:"column:TimeStamp"`
}

func (m *Attribute) TableName() string {
	return "attributelist"
}

func validateAttributeRecord(reader *csvreader.CsvFileReader) *Attribute {

	var attribute *Attribute = &Attribute{}

	attribute.AttributeId, attribute.AttributeIderr = strconv.Atoi(reader.GetCurrent("AttributeId"))
	attribute.LanguageCode = reader.GetCurrent("LanguageCode")
	attribute.AttributeDesc = reader.GetCurrent("AttributeDesc")
	attribute.Type = reader.GetCurrent("Type")
	attribute.SubType = reader.GetCurrent("SubType")

	attribute.TimeStamp = time.Now()

	return attribute
}

type HotelDescription struct {
	EANHotelID    int   `gorm:"primary_key;column:EANHotelID"`
	EANHotelIDerr error `recordtype:"error" gorm:"-"`

	LanguageCode    string `gorm:"column:LanguageCode"`
	LanguageCodeerr error  `recordtype:"error" gorm:"-"`

	PropertyDescription    string `gorm:"column:PropertyDescription"`
	PropertyDescriptionerr error  `recordtype:"error" gorm:"-"`

	TimeStamp time.Time `comparison:"-" gorm:"column:TimeStamp"`
}

func (m *HotelDescription) TableName() string {
	return "propertydescriptionlist"
}

func validateHotelDescriptionRecord(reader *csvreader.CsvFileReader) *HotelDescription {

	var hotelDescription *HotelDescription = &HotelDescription{}

	hotelDescription.EANHotelID, hotelDescription.EANHotelIDerr = strconv.Atoi(reader.GetCurrent("EANHotelID"))
	hotelDescription.LanguageCode = reader.GetCurrent("LanguageCode")
	hotelDescription.PropertyDescription = reader.GetCurrent("PropertyDescription")

	hotelDescription.TimeStamp = time.Now()

	return hotelDescription
}

type HotelImage struct {
	EANHotelID    int   `gorm:"column:EANHotelID"`
	EANHotelIDerr error `recordtype:"error" gorm:"-"`

	Caption    sql.NullString `gorm:"column:Caption"`
	Captionerr error          `recordtype:"error" gorm:"-"`

	ImageUrl    string `gorm:"column:URL"`
	ImageUrlerr error  `recordtype:"error" gorm:"-"`

	Width    int   `gorm:"column:Width"`
	Widtherr error `recordtype:"error" gorm:"-"`

	Height    int   `gorm:"column:Height"`
	Heighterr error `recordtype:"error" gorm:"-"`

	ByteSize    sql.NullInt64 `gorm:"column:ByteSize"`
	ByteSizeerr error         `recordtype:"error" gorm:"-"`

	ThumbnailURL    sql.NullString `gorm:"column:ThumbnailURL"`
	ThumbnailURLerr error          `recordtype:"error" gorm:"-"`

	DefaultImage    bool  `gorm:"column:DefaultImage"`
	DefaultImageerr error `recordtype:"error" gorm:"-"`

	TimeStamp time.Time `comparison:"-" gorm:"column:TimeStamp"`
}

func (m *HotelImage) TableName() string {
	return "hotelimagelist"
}

func validateHotelImageRecord(reader *csvreader.CsvFileReader) *HotelImage {

	var hotelImage *HotelImage = &HotelImage{}

	hotelImage.EANHotelID, hotelImage.EANHotelIDerr = strconv.Atoi(reader.GetCurrent("EANHotelID"))
	hotelImage.Caption, hotelImage.Captionerr = ReadNullableString(reader.GetCurrent("Caption"))
	hotelImage.ImageUrl = reader.GetCurrent("URL")
	hotelImage.Width, hotelImage.Widtherr = strconv.Atoi(reader.GetCurrent("Width"))
	hotelImage.Height, hotelImage.Heighterr = strconv.Atoi(reader.GetCurrent("Height"))
	hotelImage.ByteSize, hotelImage.ByteSizeerr = ReadNullableInt(reader.GetCurrent("ByteSize"))
	hotelImage.ThumbnailURL, hotelImage.ThumbnailURLerr = ReadNullableString(reader.GetCurrent("ThumbnailURL"))
	hotelImage.DefaultImage, hotelImage.DefaultImageerr = strconv.ParseBool(reader.GetCurrent("DefaultImage"))

	hotelImage.TimeStamp = time.Now()

	return hotelImage
}

type FileRecord struct {
	EANHotelID    int   `gorm:"primary_key;column:EANHotelID"`
	EANHotelIDerr error `recordtype:"error" gorm:"-"`

	SequenceNumber    int   `comparison:"-"`
	SequenceNumbererr error `recordtype:"error" gorm:"-" comparison:"-"`

	Name    sql.NullString `gorm:"column:Name"`
	Nameerr error          `recordtype:"error" gorm:"-"`

	Address1    sql.NullString `gorm:"column:Address1"`
	Address1err error          `recordtype:"error" gorm:"-"`

	Address2    sql.NullString `gorm:"column:Address2"`
	Address2err error          `recordtype:"error" gorm:"-"`

	City    sql.NullString `comparison:"-"`
	Cityerr error          `recordtype:"error" gorm:"-" comparison:"-"`

	StateProvince    sql.NullString `comparison:"-"`
	StateProvinceerr error          `recordtype:"error" gorm:"-" comparison:"-"`

	PostalCode    sql.NullString `comparison:"-"`
	PostalCodeerr error          `recordtype:"error" gorm:"-" comparison:"-"`

	Country    sql.NullString `comparison:"-"`
	Countryerr error          `recordtype:"error" comparison:"-"`

	Latitude    sql.NullFloat64 `comparison:"-"`
	Latitudeerr error           `recordtype:"error" gorm:"-" comparison:"-"`

	Longitude    sql.NullFloat64 `comparison:"-"`
	Longitudeerr error           `recordtype:"error" gorm:"-" comparison:"-"`

	AirportCode    sql.NullString `comparison:"-"`
	AirportCodeerr error          `recordtype:"error" gorm:"-" comparison:"-"`

	PropertyCategory    sql.NullInt64 `comparison:"-"`
	PropertyCategoryerr error         `recordtype:"error" gorm:"-" comparison:"-"`

	PropertyCurrency    sql.NullString `comparison:"-"`
	PropertyCurrencyerr error          `recordtype:"error" gorm:"-" comparison:"-"`

	StarRating    sql.NullFloat64 `comparison:"-"`
	StarRatingerr error           `recordtype:"error" gorm:"-" comparison:"-"`

	Confidence    sql.NullInt64 `comparison:"-"`
	Confidenceerr error         `recordtype:"error" gorm:"-" comparison:"-"`

	SupplierType    sql.NullString `comparison:"-"`
	SupplierTypeerr error          `recordtype:"error" gorm:"-" comparison:"-"`

	Location    sql.NullString `comparison:"-"`
	Locationerr error          `recordtype:"error" gorm:"-" comparison:"-"`

	ChainCodeID    sql.NullInt64 `comparison:"-"`
	ChainCodeIDerr error         `recordtype:"error" gorm:"-" comparison:"-"`

	RegionID    sql.NullInt64 `comparison:"-"`
	RegionIDerr error         `recordtype:"error" gorm:"-" comparison:"-"`

	HighRate    sql.NullFloat64 `comparison:"-"`
	HighRateerr error           `recordtype:"error" gorm:"-" comparison:"-"`

	LowRate    sql.NullFloat64 `comparison:"-"`
	LowRateerr error           `recordtype:"error" gorm:"-" comparison:"-"`

	CheckInTime    sql.NullString `comparison:"-" gorm:"column:CheckInTime"`
	CheckInTimeerr error          `recordtype:"error" gorm:"-"`

	CheckOutTime    sql.NullString `comparison:"-" gorm:"column:CheckOutTime"`
	CheckOutTimeerr error          `recordtype:"error" gorm:"-"`

	TimeStamp time.Time `comparison:"-" gorm:"column:TimeStamp"`
}

func (m *FileRecord) TableName() string {
	return "activepropertylist"
}

func ReadNullableString(value string) (nullableValue sql.NullString, err error) {

	return sql.NullString{String: value, Valid: value != ""}, nil
}

func ReadNullableInt(value string) (nullableValue sql.NullInt64, err error) {

	valueInt, err := strconv.ParseInt(value, 10, 64)

	return sql.NullInt64{Int64: valueInt, Valid: value != ""}, err
}

func ReadNullableFloat(value string) (nullableValue sql.NullFloat64, err error) {

	valueFloat, err := strconv.ParseFloat(value, 64)

	return sql.NullFloat64{Float64: valueFloat, Valid: value != ""}, err
}

func validatePropertyRecord(reader *csvreader.CsvFileReader) *FileRecord {

	var fileRecord *FileRecord = &FileRecord{}

	fileRecord.EANHotelID, fileRecord.EANHotelIDerr = strconv.Atoi(reader.GetCurrent("EANHotelID"))
	fileRecord.SequenceNumber, fileRecord.SequenceNumbererr = strconv.Atoi(reader.GetCurrent("SequenceNumber"))
	fileRecord.Name, fileRecord.Nameerr = ReadNullableString(reader.GetCurrent("Name"))
	fileRecord.Address1, fileRecord.Address1err = ReadNullableString(reader.GetCurrent("Address1"))
	fileRecord.Address2, fileRecord.Address2err = ReadNullableString(reader.GetCurrent("Address2"))
	fileRecord.City, fileRecord.Cityerr = ReadNullableString(reader.GetCurrent("City"))
	fileRecord.StateProvince, fileRecord.StateProvinceerr = ReadNullableString(reader.GetCurrent("StateProvince"))
	fileRecord.PostalCode, fileRecord.PostalCodeerr = ReadNullableString(reader.GetCurrent("PostalCode"))
	fileRecord.Country, fileRecord.Cityerr = ReadNullableString(reader.GetCurrent("Country"))
	fileRecord.Latitude, fileRecord.Latitudeerr = ReadNullableFloat(reader.GetCurrent("Latitude"))
	fileRecord.Longitude, fileRecord.Longitudeerr = ReadNullableFloat(reader.GetCurrent("Longitude"))
	fileRecord.AirportCode, fileRecord.AirportCodeerr = ReadNullableString(reader.GetCurrent("AirportCode"))
	fileRecord.PropertyCategory, fileRecord.PropertyCategoryerr = ReadNullableInt(reader.GetCurrent("PropertyCategory"))
	fileRecord.PropertyCurrency, fileRecord.PropertyCurrencyerr = ReadNullableString(reader.GetCurrent("PropertyCurrency"))
	fileRecord.StarRating, fileRecord.StarRatingerr = ReadNullableFloat(reader.GetCurrent("StarRating"))
	fileRecord.Confidence, fileRecord.Confidenceerr = ReadNullableInt(reader.GetCurrent("Confidence"))
	fileRecord.SupplierType, fileRecord.SupplierTypeerr = ReadNullableString(reader.GetCurrent("SupplierType"))
	fileRecord.Location, fileRecord.Locationerr = ReadNullableString(reader.GetCurrent("Location"))
	fileRecord.ChainCodeID, fileRecord.ChainCodeIDerr = ReadNullableInt(reader.GetCurrent("Location"))
	fileRecord.RegionID, fileRecord.RegionIDerr = ReadNullableInt(reader.GetCurrent("RegionID"))
	fileRecord.HighRate, fileRecord.HighRateerr = ReadNullableFloat(reader.GetCurrent("HighRate"))
	fileRecord.LowRate, fileRecord.LowRateerr = ReadNullableFloat(reader.GetCurrent("LowRate"))
	fileRecord.CheckInTime, fileRecord.CheckInTimeerr = ReadNullableString(reader.GetCurrent("CheckInTime"))
	fileRecord.CheckOutTime, fileRecord.CheckOutTimeerr = ReadNullableString(reader.GetCurrent("CheckOutTime"))

	/*var valueType = reflect.TypeOf(fileRecord)

	if value.Kind() == reflect.Interface {
		fmt.Printf("qqq")
	}*/

	return fileRecord
}
