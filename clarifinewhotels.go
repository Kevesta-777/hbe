package main

import (
	"fmt"
	"log"
	"math"
	"os"
	repository "roomres/repository"
	"strconv"
	"strings"
	"time"
	//"time"

	. "github.com/ahmetb/go-linq"
	//"github.com/jinzhu/gorm"
	//_ "github.com/jinzhu/gorm/dialects/sqlite"
	"github.com/joho/godotenv"
)

var (
	repositoryFactory        *repository.RepositoryFactory
	contentRepositoryFactory *repository.RepositoryFactory

	hotelsPerBatch int  = math.MaxInt32
	readOnly       bool = true

	selectedProviderId int = 0

	includedHotels map[int64]bool /*= map[int64]bool{
		1172662: true,
		1114050: true,
		445450:  true,
		47053:   true,
		47054:   true,
		83454:   true,
	}*/
)

func main() {

	if len(os.Args) > 1 {
		var err error
		hotelsPerBatch, err = strconv.Atoi(os.Args[1])
		if err != nil {
			panic(err)
		}
	}

	if len(os.Args) > 2 {
		readOnlyNum, err := strconv.Atoi(os.Args[2])
		if err != nil {
			panic(err)
		}

		readOnly = readOnlyNum == 1
	}

	var ean bool = true
	if len(os.Args) > 3 {
		eanNum, err := strconv.Atoi(os.Args[3])
		if err != nil {
			panic(err)
		}

		ean = eanNum == 1
	}

	if len(os.Args) > 4 {
		pId, err := strconv.Atoi(os.Args[4])
		if err != nil {
			panic(err)
		}

		selectedProviderId = pId
	}

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	if selectedProviderId == 0 {
		log.Fatal("ProviderId is not selected")
	}

	repositoryFactory = repository.NewRepositoryFactoryWithDefaults()
	contentRepositoryFactory = repository.NewRepositoryFactoryByName("CONTENT")

	if ean {
		ImportEans()
	} else {
		Import()
	}
}

var CurrentProviderName string

type Property struct {
	ClarifiId  string `gorm:"column:clarifiid"`
	SupplierId string `gorm:"column:supplierid"`

	HotelName   string `gorm:"column:hotelname"`
	Address1    string `gorm:"column:address1"`
	Address2    string `gorm:"column:address2"`
	CityName    string `gorm:"column:cityname"`
	StateCode   string `gorm:"column:statecode"`
	CountryCode string `gorm:"column:countrycode"`
	Latitude    string `gorm:"column:latitude"`
	Longitude   string `gorm:"column:longitude"`
	StarRating  string `gorm:"column:starrating"`
	PhoneNumber string `gorm:"column:phonenumber"`
}

func (m *Property) TableName() string {
	return fmt.Sprintf("%s", CurrentProviderName)
}

func ParseFloat32(strValue string) (float32, error) {

	value, err := strconv.ParseFloat(strValue, 32)

	return float32(value), err
}

func mapping_property_hotel(property *Property, hotel *repository.HotelExt) {

	var err error

	hotel.StarRating, err = ParseFloat32(property.StarRating)
	if err != nil {
		panic(err)
	}

	hotel.Name = property.HotelName
	hotel.Address1 = property.Address1
	hotel.Address2 = property.Address2
	hotel.City = property.CityName
	hotel.Country = property.CountryCode

	hotel.Lat, err = ParseFloat32(property.Latitude)
	if err != nil {
		panic(err)
	}

	hotel.Lon, err = ParseFloat32(property.Longitude)
	if err != nil {
		panic(err)
	}

	hotel.SequenceNumber = 0
	hotel.PostalCode = ""
	hotel.AirportCode = ""
	hotel.PropertyCategory = 1
	hotel.PropertyCurrency = ""
	hotel.Confidence = 100
	hotel.SupplierType = "ESR"
	hotel.Location = ""
	hotel.CheckInTime = ""
	hotel.CheckOutTime = ""
}

type ProviderImage struct {
	ClarifiId      string `gorm:"column:clarifiid"`
	SupplierId     string `gorm:"column:supplierid"`
	ProviderUrl    string `gorm:"column:supplierurl"`
	IsEnabled      string `gorm:"column:isenabled"`
	Caption        string `gorm:"column:caption"`
	ImageDimension string `gorm:"column:imagedimension"`
}

func (m *ProviderImage) TableName() string {
	return fmt.Sprintf("%s_images", CurrentProviderName)
}

func (m *ProviderImage) Enabled() bool {
	return strings.ToLower(m.IsEnabled) == "true"
}

func mapping_clarifiimage_hotelimage(providerId int, clarifiImage *ProviderImage, hotelImage *repository.HotelImage) {

	hotelImage.Caption = clarifiImage.Caption

	if providerId == 6 {
		hotelImage.ImageUrl = fmt.Sprintf("%s&prd=%d", clarifiImage.ProviderUrl, providerId)
	} else if providerId == 3 {
		hotelImage.ImageUrl = fmt.Sprintf("%s?prd=%d", clarifiImage.ProviderUrl, providerId)
	} else if providerId == 1 {
		hotelImage.ImageUrl = strings.Replace(clarifiImage.ProviderUrl, "_z", "_b", 1)
	} else {
		hotelImage.ImageUrl = clarifiImage.ProviderUrl
	}
}

type ProviderDescription struct {
	ClarifiId        string `gorm:"column:clarifiid"`
	SupplierId       string `gorm:"column:supplierid"`
	DescriptionType  string `gorm:"column:descriptiontype"`
	DescriptionValue string `gorm:"column:descriptionvalue"`
}

func (m *ProviderDescription) TableName() string {
	return fmt.Sprintf("%s_description", CurrentProviderName)
}

func mapping_clarifi_description(clarifiDescription *ProviderDescription, hotelDescription *repository.HotelDescription) {

	hotelDescription.LanguageCode = "en_US"
	hotelDescription.PropertyDescription = clarifiDescription.DescriptionValue

}

type ClarifiMapping struct {
	Mappings []*repository.HotelMapping
}

func (m *ClarifiMapping) Exists(providerId int) bool {

	for _, mapping := range m.Mappings {
		if mapping.ProviderId == providerId {
			return true
		}
	}

	return false
}

func RecoverSupplierId(providerId int, supplierId string) string {

	switch providerId {

	case 6:
		return strings.Split(supplierId, "_")[1]
	case 7:
		return strings.Split(supplierId, "_")[1]
	default:
		return supplierId
	}

}

func ImportEans() {
	/*	clarifiDb, err := gorm.Open("sqlite3", "/Users/dmitrymarenkin/golibs/src/roomres/clarifi/clarifi.db")

		if err != nil {
			panic(err)
		}

		defer clarifiDb.Close()
	*/

	clarifiDb := contentRepositoryFactory.GetConnection()

	// identify ean properties missing in active property list
	// go prop by prop -> get content ( if any ) and ImportHOtel

	hotelMappingRepository := repositoryFactory.CreateHotelMappingRepository()
	hotelIds := hotelMappingRepository.ListMissingEans()

	CurrentProviderName = "ean"

	var counter int = 0
	for i, hotelId := range hotelIds {

		var properties []*Property
		var descriptions []*ProviderDescription
		var images []*ProviderImage

		fmt.Printf("\n %d", hotelId)

		hotelIdStr := strconv.Itoa(hotelId)

		clarifiDb.Where("SupplierId = ?", hotelIdStr).Find(&properties)
		clarifiDb.Where("SupplierId = ?", hotelIdStr).Find(&images)
		clarifiDb.Where("SupplierId = ?", hotelIdStr).Find(&descriptions)

		//fmt.Printf("\n %v --->%v<---", properties[0], b)

		//fmt.Printf(" 2- %v \n", properties)
		//fmt.Printf(" 3- %v \n", descriptions)
		//fmt.Printf(" 4- %v \n", images)

		{
			var imagesTmp []*ProviderImage
			From(images).Where(func(item interface{}) bool {
				return item.(*ProviderImage).Enabled()
			}).DistinctBy(func(item interface{}) interface{} {
				return item.(*ProviderImage).ProviderUrl
			}).ToSlice(&imagesTmp)

			images = imagesTmp
		}

		if len(properties) > 0 && len(images) > 0 && len(descriptions) > 0 {

			clarifiId, err := strconv.ParseInt(properties[0].ClarifiId, 10, 64)

			if err != nil {
				panic(err)
			}

			fmt.Printf("\n (%d out of %d)    EAN %d , %v", i, len(hotelIds), clarifiId, properties[0])

			if !readOnly {
				res := ImportHotel(clarifiId, strconv.Itoa(hotelId), 1, properties, descriptions, images, true)

				if res {
					counter++
				}
			} else {
				fmt.Printf("\n Read-Only - no import")
			}

		} else {
			fmt.Printf("CONTENT NOT FOUND")
		}

		//<-time.After(time.Second * 5)

		if counter >= hotelsPerBatch {
			break
		}
	}

}

func GetProviderShortName(providerId int) string {

	if providerId == 1 {
		return "ean"
	} else if providerId == 3 {
		return "hb"
	} else if providerId == 6 {
		return "agoda"
	}

	return ""
}

func Import() {

	/*
		clarifiDb, err := gorm.Open("sqlite3", "/Users/dmitrymarenkin/golibs/src/roomres/clarifi/clarifi.db")

		if err != nil {
			panic(err)
		}

		defer clarifiDb.Close()
	*/

	clarifiDb := contentRepositoryFactory.GetConnection()

	CurrentProviderName = GetProviderShortName(selectedProviderId)

	/*var providerImages []*ProviderImage

	clarifiDb.Where("ClarifiId = ?", "14").Find(&providerImages)

	fmt.Printf("%v", providerImages)*/

	// prerequisites of th eimport step
	// - refresh clarifi mappings
	// - import content into temporary sqlite tables

	// get hotels with missing eans from 6, 3, 7, 2
	// to thru hotels
	// - allocate next ean id
	// - get content { description , images } from clarifi files
	// - save content
	// - add hotel for indexing by name and by region -> use city name / country code to index

	hotelMappingRepository := repositoryFactory.CreateHotelMappingRepository()

	var clarifiMappings []*ClarifiMapping

	{
		clarifi := map[int64]*ClarifiMapping{}

		clarifi = AddToClarifi(clarifi, hotelMappingRepository.ListMissingMapping(6, 1))
		clarifi = AddToClarifi(clarifi, hotelMappingRepository.ListMissingMapping(3, 1))
		clarifi = AddToClarifi(clarifi, hotelMappingRepository.ListMissingMapping(7, 1))
		clarifi = AddToClarifi(clarifi, hotelMappingRepository.ListMissingMapping(2, 1))

		clarifi = FilterClarifiCombinations(clarifi, map[int]bool{selectedProviderId: true /*, 3: true, 2: true, 7: true*/}, 0.0)

		for _, clarifiMapping := range clarifi {
			clarifiMappings = append(clarifiMappings, clarifiMapping)
		}

		var clarifiMappingsSorted []*ClarifiMapping

		From(clarifiMappings).OrderByDescending(func(item interface{}) interface{} {

			return From(item.(*ClarifiMapping).Mappings).DistinctBy(func(item interface{}) interface{} {
				return item.(*repository.HotelMapping).ProviderId
			}).Count()

		}).ToSlice(&clarifiMappingsSorted)

		clarifiMappings = clarifiMappingsSorted
	}

	fmt.Printf("\n%d", len(clarifiMappings))

	// analyse most prefered hotel mapping to load first and a source of content

	var counter int = 0
	for i, clarifiMapping := range clarifiMappings {

		if len(includedHotels) > 0 {
			if _, ok := includedHotels[clarifiMapping.Mappings[0].SystemHotelId]; !ok {
				continue
			}
		}

		fmt.Printf("\n%d-%d", clarifiMapping.Mappings[0].SystemHotelId, len(clarifiMapping.Mappings))

		var supplierMappings []*repository.HotelMapping

		From(clarifiMapping.Mappings).Where(func(item interface{}) bool {
			return item.(*repository.HotelMapping).ProviderId == selectedProviderId
		}).ToSlice(&supplierMappings)

		if len(supplierMappings) == 0 {
			continue
		}

		var properties []*Property
		var descriptions []*ProviderDescription
		var images []*ProviderImage

		clarifiId := fmt.Sprintf("%d", supplierMappings[0].SystemHotelId)
		supplierId := RecoverSupplierId(supplierMappings[0].ProviderId, supplierMappings[0].SupplierId)

		clarifiDb.Where("ClarifiId = ? and SupplierId = ?", clarifiId, supplierId).Find(&properties)
		clarifiDb.Where("ClarifiId = ? and SupplierId = ? and IsEnabled = 'True'", clarifiId, supplierId).Find(&images)
		clarifiDb.Where("ClarifiId = ? and SupplierId = ?", clarifiId, supplierId).Find(&descriptions)

		/*
			fmt.Printf("\n 1- %v \n", supplierMappings[0])
			fmt.Printf(" 2- %v \n", properties)
			fmt.Printf(" 3- %v \n", descriptions)
			fmt.Printf(" 4- %v \n", images)
		*/

		if len(properties) > 0 && len(images) > 0 && len(descriptions) > 0 {
			fmt.Printf("\n (%d out of %d)    EAN %d , %v", i, len(clarifiMappings), supplierMappings[0].SystemHotelId, properties[0])

			if !readOnly {
				res := ImportHotel(supplierMappings[0].SystemHotelId, supplierMappings[0].SupplierId, supplierMappings[0].ProviderId, properties, descriptions, images, false)

				if res {
					counter++
				}
			} else {
				fmt.Printf("Readonly - NO Import")
			}

		} else {
			fmt.Printf("CONTENT NOT FOUND")
		}

		//<-time.After(time.Second * 5)

		if counter >= hotelsPerBatch {
			break
		}
	}
}

func AddToClarifi(clarifi map[int64]*ClarifiMapping, hotelMappings []*repository.HotelMapping) map[int64]*ClarifiMapping {

	for _, hotelMapping := range hotelMappings {

		if !hotelMapping.IsEnabled {
			continue
		}

		var clarifiMapping *ClarifiMapping
		var ok bool

		if clarifiMapping, ok = clarifi[hotelMapping.SystemHotelId]; !ok {
			clarifiMapping = &ClarifiMapping{}
			clarifi[hotelMapping.SystemHotelId] = clarifiMapping
		}

		clarifiMapping.Mappings = append(clarifiMapping.Mappings, hotelMapping)
	}

	return clarifi
}

func FilterClarifiCombinations(clarifi map[int64]*ClarifiMapping, filter map[int]bool, minStarRating float32) map[int64]*ClarifiMapping {

	combinations := map[int64]*ClarifiMapping{}

	for systemHotelId, clarifiMapping := range clarifi {

		accepted := true

		for providerId, present := range filter {

			if present {
				if !clarifiMapping.Exists(providerId) {
					accepted = false
					break
				}
			} else {
				if clarifiMapping.Exists(providerId) {
					accepted = false
					break
				}
			}
		}

		if accepted && len(clarifiMapping.Mappings) > 0 {
			accepted = clarifiMapping.Mappings[0].StarRating >= minStarRating
		}

		if accepted {
			combinations[systemHotelId] = clarifiMapping
		}
	}

	return combinations
}

func StringReplaceMulti(original string, replacements map[string]string) string {

	modified := original

	for key, value := range replacements {

		modified = strings.Replace(original, key, value, -1)
	}

	return modified
}

func GenerateDestinationNameVariations(destinationName string) []string {

	variations := []string{destinationName}

	variation := StringReplaceMulti(destinationName, map[string]string{
		"St ":  "St. ",
		"st ":  "st. ",
		"St. ": "St ",
		"st. ": "st "})

	if strings.ToLower(variation) != strings.ToLower(destinationName) {
		variations = append(variations, destinationName)
	}

	return variations

	/*
		tokens := strings.Split(destinationName, " ")

		variations := []string{destinationName}

		for i, _ := range tokens {

			if strings.ToLower(tokens[i]) == "st" {

				remainingTokens := tokens[i]
				remainingValue := strings.Join(remainingTokens, " ")

				parts := GenerateDestinationNameVariations(remainingValue)


			}
		}
	*/
}

func ImportHotel(clarifiId int64, supplierId string, providerId int, properties []*Property, descriptions []*ProviderDescription, images []*ProviderImage, importNewDestinations bool) bool {

	autocompleteRepository := repositoryFactory.CreateAutocompleteRepository()
	eanAllocationRepository := repositoryFactory.CreateEanAllocationRepository()
	regionRepository := repositoryFactory.CreateRegionRepository()

	property := properties[0]

	var hotel repository.HotelExt
	mapping_property_hotel(property, &hotel)

	/// find a current destinations to link
	countryRepository := repositoryFactory.CreateCountryRepository()
	country := countryRepository.GetByCode(property.CountryCode)

	if country == nil {
		fmt.Printf("\n Country not found : >>>%s<<<", property.CountryCode)
		return false
	}

	// destination autocomplete
	// find a right region using city / country
	var regionalAutocompleteItems []*repository.Autocomplete
	{
		cityNameVariations := GenerateDestinationNameVariations(property.CityName)

		var items []*repository.Autocomplete

		for _, variation := range cityNameVariations {
			items = autocompleteRepository.ListByCountryDestination(country.Name, variation)

			if len(items) > 0 {
				break
			}
		}

		From(items).OrderByDescending(func(item interface{}) interface{} {
			return item.(*repository.Autocomplete).EanHotelCount
		}).ToSlice(&regionalAutocompleteItems)
	}

	if len(regionalAutocompleteItems) == 0 {
		fmt.Printf("\n destination: %s / %s / %s  not found", property.CountryCode, country.Name, property.CityName)

		regionName := GenerateRegionName(property.CityName, country.Name)

		regions := regionRepository.ListByName(regionName)

		if len(regions) == 0 {
			if !importNewDestinations {
				fmt.Printf("\n New Destinations are NOT allowed")
				return false
			}

		}
	}

	///////////////////////////////////////

	thumbnailUrl := ""
	hotelImages := []*repository.HotelImage{}
	for _, image := range images {

		if !image.Enabled() {
			continue
		}

		hotelImage := &repository.HotelImage{}
		mapping_clarifiimage_hotelimage(providerId, image, hotelImage)

		if strings.ToLower(image.ImageDimension) == "thumbnail" {

			thumbnailUrl = hotelImage.ImageUrl

			if providerId == 6 {
				continue
			}
		}

		//fmt.Printf("\n %v", hotelImage)

		//hotelImage.HotelId = hotel.HotelId
		hotelImage.DefaultImage = false

		hotelImages = append(hotelImages, hotelImage)
	}

	var defaultImageFound bool = false
	if len(thumbnailUrl) > 0 {

		for i, _ := range hotelImages {

			if hotelImages[i].ImageUrl == thumbnailUrl {
				hotelImages[i].DefaultImage = true
				defaultImageFound = true
				break
			}
		}
	}

	if len(hotelImages) == 0 {
		fmt.Printf("\n hotel images are missing : clarifi id %s", property.ClarifiId)
		return false
	}

	if !defaultImageFound {
		hotelImages[0].DefaultImage = true
	}

	if providerId != 1 {
		// allocate new hotel ean id
		eanAllocation := eanAllocationRepository.AllocateNewEan(clarifiId)

		hotel.HotelId = eanAllocation.EanHotelId
	} else {

		hotelId, err := strconv.Atoi(supplierId)

		if err != nil {
			panic(err)
		}

		hotel.HotelId = hotelId
	}

	hotelRepository := repositoryFactory.CreateHotelRepository()
	hotelRepository.SaveExt(&hotel)

	for i, _ := range hotelImages {
		hotelImages[i].HotelId = hotel.HotelId
	}

	hotelImageRepository := repositoryFactory.CreateHotelImageRepository()
	hotelImageRepository.SaveAll(hotel.HotelId, hotelImages)

	if len(descriptions) > 0 {

		description := descriptions[0]

		hotelDescription := &repository.HotelDescription{}
		mapping_clarifi_description(description, hotelDescription)
		hotelDescription.HotelId = hotel.HotelId

		hotelDescriptionRepository := repositoryFactory.CreateHotelDescriptionRepository()
		hotelDescriptionRepository.Save(hotelDescription)
	}

	hotelExt := hotelRepository.GetExtView(hotel.HotelId)

	fmt.Printf("\n %v", *hotelExt)

	if len(regionalAutocompleteItems) == 0 {
		fmt.Printf("\n destination: %s / %s / %s  not found", property.CountryCode, country.Name, property.CityName)

		regionName := GenerateRegionName(property.CityName, country.Name)

		regions := regionRepository.ListByName(regionName)

		if len(regions) == 0 {

			if !importNewDestinations {
				fmt.Printf("\n New Destinations are NOT allowed")
				return false
			}

			region := &repository.Region{}

			region.Name = regionName
			region.CenterLat = hotelExt.Lat
			region.CenterLon = hotelExt.Lon

			regionRepository.Save(region)

			regions = append(regions, region)
		}

		region := regions[0]

		autocomplete := &repository.Autocomplete{}

		autocomplete.RegionId = region.Id
		autocomplete.HotelIdsList = "" // it will be updated on next step
		autocomplete.EanHotelCount = 1
		autocomplete.State = ""
		autocomplete.Country = hotelExt.CountryName
		autocomplete.AirportCode = ""
		autocomplete.Destination = property.CityName

		autocomplete.Latitude = hotelExt.Lat
		autocomplete.Longitude = hotelExt.Lon

		autocomplete.Type = "Cities"

		autocompleteRepository.Save(autocomplete)

		regionalAutocompleteItems = append(regionalAutocompleteItems, autocomplete)
	}

	// hotel autocomplete
	autocomplete := &repository.Autocomplete{}
	mapping_autocomplete(hotelExt, autocomplete)

	items := autocompleteRepository.ListByTypeAndHotelList("Hotels", autocomplete.HotelIdsList)
	if len(items) == 0 {
		autocompleteRepository.Save(autocomplete)
	}

	// destination autocomplete
	// find a right region using city / country
	// add hotel to region - hotel mapping and to EANHotelIdList
	/*
		var regionalAutocompleteItems []*repository.Autocomplete
		{
			items := autocompleteRepository.ListByCountryDestination(hotelExt.CountryName, hotelExt.City)

			From(items).OrderByDescending(func(item interface{}) interface{} {
				return item.(*repository.Autocomplete).EanHotelCount
			}).ToSlice(&regionalAutocompleteItems)
		}
	*/

	hotelMappingRepository := repositoryFactory.CreateHotelMappingRepository()

	fmt.Printf("\n regions found: %d", len(regionalAutocompleteItems))

	if len(regionalAutocompleteItems) > 0 {

		for i, _ := range regionalAutocompleteItems {

			item := regionalAutocompleteItems[i]

			hotelIds := item.GetHotelIds()
			hotelIds = append(hotelIds, strconv.Itoa(hotel.HotelId))
			var distinctHotelIds []string
			From(hotelIds).Distinct().ToSlice(&distinctHotelIds)
			item.SetHotelIds(distinctHotelIds)

			autocompleteRepository.Save(item)

			hotelRegionMapping := &repository.HotelRegionMapping{}
			hotelRegionMapping.RegionId = item.RegionId
			hotelRegionMapping.HotelId = hotel.HotelId

			hotelMappingRepository.SaveHotelRegionMapping(hotelRegionMapping)
		}
	}

	// update mapping record

	if providerId != 1 {
		hotelMappingRepository.CreateMappingRecordUsingBase(
			clarifiId,
			providerId,
			supplierId,
			1,
			strconv.Itoa(hotel.HotelId),
		)
	}

	return true
}

func GenerateRegionName(destinationName, countryName string) string {
	return fmt.Sprintf("%s, %s", destinationName, countryName)
}

func mapping_autocomplete(hotelExt *repository.HotelExtView, autocomplete *repository.Autocomplete) {

	autocomplete.HotelIdsList = strconv.Itoa(hotelExt.HotelId)
	autocomplete.EanHotelCount = 1
	autocomplete.State = ""
	autocomplete.Country = hotelExt.CountryName
	autocomplete.AirportCode = ""
	autocomplete.Destination = hotelExt.Name + ", " + hotelExt.City

	autocomplete.Latitude = hotelExt.Lat
	autocomplete.Longitude = hotelExt.Lon

	autocomplete.Type = "Hotels"
	autocomplete.TimeStamp = time.Now()
}

/*


type Autocomplete struct {
	Id           int64  `gorm:"primary_key;column:ID"`
	RegionId     int64  `gorm:"column:RegionID"`
	HotelIdsList string `gorm:"column:EANHotelIDList"`

	State         string  `gorm:"column:State"`
	Country       string  `gorm:"column:Country"`
	AirportCode   string  `gorm:"column:AirportCode"`
	Destination   string  `gorm:"column:Destination"`
	Latitude      float32 `gorm:"column:Latitude"`
	Longitude     float32 `gorm:"column:Longitude"`
	EanHotelCount int     `gorm:"column:EANHotelCount"`
	Type          string  `gorm:"column:Type"`
}


SELECT
  ap."RegionID",
  ap."Latitude",
  ap."Longitude",
  1::int AS "EANHotelCount",
  ap."EANHotelID"::text AS "EANHotelIDList",
  'Hotels'::varchar(20) AS "Type",
  cl."CountryName" AS "Country",
  rr_ean_au_state(ap."StateProvince") AS "State",
  ap."Name" || ', ' || ap."City" AS "Destination",
  NULL::varchar(3) AS "AirportCode"
FROM activepropertylist ap
LEFT JOIN countrylist cl ON cl."CountryCode" = ap."Country"
WHERE ap."SupplierType" = 'ESR'


*/
