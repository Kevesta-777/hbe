package agoda

import (
	"encoding/json"
	"fmt"
	"time"

	"roomres/hoteldataimport/utils"

	. "github.com/clbanning/mxj"
	"github.com/jinzhu/gorm"
)

//var AGODA_BASE_URL string = "http://xml.agoda.com/datafeeds/Feed.asmx/GetFeed"
var AGODA_BASE_URL string = "http://affiliatefeed.agoda.com/datafeeds/feed/getfeed"

const ProviderID = 6

const (
	FEED_CONTINENTS           = 1
	FEED_COUNTRIES            = 2
	FEED_CITIES               = 3
	FEED_AREAS                = 4
	FEED_HOTELS               = 5
	FEED_ROOMTYPES            = 6
	FEED_HOTELPICTURES        = 7
	FEED_HOTELFACILITIES      = 9
	FEED_LANGUAGES            = 13
	FEED_HOTELCHAINS          = 15
	FEED_HOTELDESCRIPTIONS    = 17
	FEED_HOTELADDRESSES       = 18
	FEED_FULLHOTELINFORMATION = 19
	FEED_HOTELBRANDS          = 20
	FEED_STATES               = 21
	FEED_BENEFITS             = 22
)

const (
	PATH_CONTINENTS           = "Continent_feed.continents.continent"
	PATH_COUNTRIES            = "Country_feed.countries.country"
	PATH_CITIES               = "City_feed.cities.city"
	PATH_AREAS                = "Area_feed.areas.area"
	PATH_HOTELS               = "Hotel_feed.hotels.hotel"
	PATH_ROOMTYPES            = "Roomtype_feed.roomtypes.roomtype"
	PATH_HOTELPICTURES        = "Picture_feed.pictures.picture"
	PATH_HOTELFACILITIES      = "Facility_feed.facilities.facility"
	PATH_HOTELDESCRIPTIONS    = "Hotel_description_feed.hotel_descriptions.hotel_description"
	PATH_HOTELADDRESSES       = "Hotel_address_feed.hotel_addresses.hotel_address"
	PATH_LANGUAGES            = "Language_feed.languages.language"
	PATH_HOTELCHAINS          = "Hotel_chains_feed.hotel_chains.hotel_chain"
	PATH_FULLHOTELINFORMATION = "Hotel_feed_full.hotels.hotel"
	PATH_HOTELBRANDS          = "Hotel_brands_feed.hotel_brands.hotel_brand"
	PATH_STATES               = "State_feed.states.state"
	PATH_BENEFITS             = "Benefit_feed.benefits.benefit"
)

type AgodaClient struct {
	DB     *gorm.DB
	ApiKey string
}

func InitClient(db *gorm.DB, apiKey string) *AgodaClient {
	return &AgodaClient{
		DB:     db,
		ApiKey: apiKey,
	}
}

func (m *AgodaClient) ProcessContinents() error {
	content := m.GetFeedData(FEED_CONTINENTS)
	mv, err := NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	values, err := mv.ValuesForPath(PATH_CONTINENTS)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	//save into db
	err = m.SaveContinentsIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *AgodaClient) ProcessCountries() error {

	content := m.GetFeedData(FEED_COUNTRIES)
	mv, err := NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	values, err := mv.ValuesForPath(PATH_COUNTRIES)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	//save into db
	err = m.SaveCountriesIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *AgodaClient) ProcessCities() error {

	content := m.GetFeedData(FEED_CITIES)
	mv, err := NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	values, err := mv.ValuesForPath(PATH_CITIES)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	//save into db
	err = m.SaveCitiesIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *AgodaClient) ProcessAreas() error {
	cities, err := m.GetCities()
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	fmt.Printf("cities count = %d\n", len(cities))

	for idx, city := range cities {
		go func() error {
			fmt.Printf("Processing city - %d of %d\n", idx+1, len(cities))
			content := m.GetFeedData(FEED_AREAS, "&mcity_id="+city.Id)
			mv, err := NewMapXml(content)

			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			values, err := mv.ValuesForPath(PATH_AREAS)
			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			//save into db
			err = m.SaveAreasIntoDB(values)
			if err != nil {
				fmt.Printf("Error = %s\n", err)
			}

			return nil
		}()
		time.Sleep(time.Second)
	}

	return err
}

func (m *AgodaClient) ProcessHotels() error {
	cities, err := m.GetCities()
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	fmt.Printf("total cities count = %d\n", len(cities))

	for idx, city := range cities {
		go func() error {
			fmt.Printf("Processing city - %d of %d\n", idx+1, len(cities))
			content := m.GetFeedData(FEED_HOTELS, "&mcity_id="+city.Id)

			//fmt.Printf("total cities count = %s\n", content)

			mv, err := NewMapXml(content)

			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			values, err := mv.ValuesForPath(PATH_HOTELS)
			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			//save into db
			err = m.SaveHotelsIntoDB(values)
			if err != nil {
				fmt.Printf("Error = %s\n", err)
			}
			return err
		}()

		time.Sleep(time.Second)
	}

	return nil
}

func (m *AgodaClient) ProcessHotelDescriptions() error {
	cities, err := m.GetCities()
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	fmt.Printf("total cities count = %d\n", len(cities))

	for idx, city := range cities {
		go func() error {
			fmt.Printf("Processing city - %d of %d\n", idx+1, len(cities))
			content := m.GetFeedData(FEED_HOTELDESCRIPTIONS, "&mcity_id="+city.Id)
			mv, err := NewMapXml(content)

			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			values, err := mv.ValuesForPath(PATH_HOTELDESCRIPTIONS)
			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			//save into db
			err = m.SaveHotelDescriptionsIntoDB(values)
			if err != nil {
				fmt.Printf("Error = %s\n", err)
			}
			return err
		}()

		time.Sleep(time.Second)
	}

	return nil
}

func (m *AgodaClient) ProcessHotelAddresses() error {
	cities, err := m.GetCities()
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	fmt.Printf("total cities count = %d\n", len(cities))

	for idx, city := range cities {
		go func() error {
			fmt.Printf("Processing city - %d of %d\n", idx+1, len(cities))
			content := m.GetFeedData(FEED_HOTELADDRESSES, "&mcity_id="+city.Id)
			mv, err := NewMapXml(content)

			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			values, err := mv.ValuesForPath(PATH_HOTELADDRESSES)
			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			//save into db
			err = m.SaveHotelAddressesIntoDB(values)
			if err != nil {
				fmt.Printf("Error = %s\n", err)
			}
			return err
		}()

		time.Sleep(time.Second)
	}

	return nil
}

func (m *AgodaClient) ProcessHotelRoomTypes() error {
	hotelIds, err := m.GetHotelIDs()
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	fmt.Printf("registered hotel count = %d\n", len(hotelIds))

	for idx, hotelId := range hotelIds {
		func() error {
			fmt.Printf("Processing hotel - %d of %d - %s\n", idx+1, len(hotelIds), hotelId)
			content := m.GetFeedData(FEED_ROOMTYPES, "&mhotel_id="+hotelId)
			mv, err := NewMapXml(content)

			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			values, err := mv.ValuesForPath(PATH_ROOMTYPES)
			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			//save into db
			err = m.SaveHotelRoomTypesIntoDB(hotelId, values)
			if err != nil {
				fmt.Printf("Error = %s\n", err)
			}
			return err
		}()

		//time.Sleep(time.Second)
	}

	return nil
}

func (m *AgodaClient) ProcessHotelPictures() error {
	hotelIds, err := m.GetHotelIDs()
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	fmt.Printf("registered hotel count = %d\n", len(hotelIds))

	for idx, hotelId := range hotelIds {
		go func() error {
			fmt.Printf("Processing hotel - %d of %d\n", idx+1, len(hotelIds))
			content := m.GetFeedData(FEED_HOTELPICTURES, "&mhotel_id="+hotelId)
			mv, err := NewMapXml(content)

			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			values, err := mv.ValuesForPath(PATH_HOTELPICTURES)
			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			//save into db
			err = m.SaveHotelPicturesIntoDB(hotelId, values)
			if err != nil {
				fmt.Printf("Error = %s\n", err)
			}
			return err
		}()

		time.Sleep(time.Second)
	}

	return nil
}

func (m *AgodaClient) ProcessHotelFacilities() error {
	hotelIds, err := m.GetHotelIDs()
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	fmt.Printf("registered hotel count = %d\n", len(hotelIds))

	for idx, hotelId := range hotelIds {
		go func() error {
			fmt.Printf("Processing hotel - %d of %d\n", idx+1, len(hotelIds))
			content := m.GetFeedData(FEED_HOTELFACILITIES, "&mhotel_id="+hotelId)
			mv, err := NewMapXml(content)

			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			values, err := mv.ValuesForPath(PATH_HOTELFACILITIES)
			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			//save into db
			err = m.SaveHotelFacilitiesIntoDB(hotelId, values)
			if err != nil {
				fmt.Printf("Error = %s\n", err)
			}
			return err
		}()

		time.Sleep(time.Second)
	}

	return nil
}

func (m *AgodaClient) ProcessLanguages() error {

	content := m.GetFeedData(FEED_LANGUAGES)
	mv, err := NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	values, err := mv.ValuesForPath(PATH_LANGUAGES)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	//save into db
	err = m.SaveLanguagesIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *AgodaClient) ProcessHotelChains() error {

	content := m.GetFeedData(FEED_HOTELCHAINS)
	mv, err := NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	values, err := mv.ValuesForPath(PATH_HOTELCHAINS)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	//save into db
	err = m.SaveHotelChainsIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *AgodaClient) ProcessHotelBrands() error {

	content := m.GetFeedData(FEED_HOTELBRANDS)
	mv, err := NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	values, err := mv.ValuesForPath(PATH_HOTELBRANDS)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	//save into db
	err = m.SaveHotelBrandsIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *AgodaClient) ProcessStates() error {

	content := m.GetFeedData(FEED_STATES)
	mv, err := NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	values, err := mv.ValuesForPath(PATH_STATES)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	//save into db
	err = m.SaveStatesIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *AgodaClient) ProcessBenefits() error {

	content := m.GetFeedData(FEED_BENEFITS)
	mv, err := NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	values, err := mv.ValuesForPath(PATH_BENEFITS)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	//save into db
	err = m.SaveBenefitsIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *AgodaClient) SaveContinentsIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of continents : %d\n", len(datas))
	for _, item := range datas {
		//fmt.Printf("Continent : %s\n", item)
		content, _ := json.Marshal(item)
		id := item.(map[string]interface{})["continent_id"].(string)
		m.DB.Where(&AGODA_Continent{Id: id}).FirstOrCreate(&AGODA_Continent{
			Id:      id,
			Content: string(content),
		})
	}

	return nil
}

func (m *AgodaClient) SaveCountriesIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of countries : %d\n", len(datas))
	for _, item := range datas {
		//fmt.Printf("Country : %s\n", item)
		content, _ := json.Marshal(item)
		id := item.(map[string]interface{})["country_id"].(string)
		m.DB.Where(&AGODA_Country{Id: id}).FirstOrCreate(&AGODA_Country{
			Id:      id,
			Content: string(content),
		})
	}

	return nil
}

func (m *AgodaClient) GetCities() ([]*AGODA_City, error) {
	cities := []*AGODA_City{}
	m.DB.Find(&cities)

	return cities, nil
}

func (m *AgodaClient) GetHotelIDs() ([]string, error) {
	ids := []string{}
	m.DB.Table("agoda_hotels").Order("id").Pluck("id", &ids)

	return ids, nil
}

func (m *AgodaClient) SaveCitiesIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of cities : %d\n", len(datas))
	for _, item := range datas {
		//fmt.Printf("Country : %s\n", item)
		content, _ := json.Marshal(item)
		id := item.(map[string]interface{})["city_id"].(string)
		m.DB.Where(&AGODA_City{Id: id}).FirstOrCreate(&AGODA_City{
			Id:      id,
			Content: string(content),
		})
	}

	return nil
}

func (m *AgodaClient) SaveAreasIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of areas : %d\n", len(datas))
	for _, item := range datas {
		//fmt.Printf("Country : %s\n", item)
		content, _ := json.Marshal(item)
		id := item.(map[string]interface{})["area_id"].(string)
		m.DB.Where(&AGODA_Area{Id: id}).FirstOrCreate(&AGODA_Area{
			Id:      id,
			Content: string(content),
		})
	}

	return nil
}

func (m *AgodaClient) SaveHotelsIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of hotels : %d\n", len(datas))
	for _, item := range datas {
		//fmt.Printf("Country : %s\n", item)
		content, _ := json.Marshal(item)
		id := item.(map[string]interface{})["hotel_id"].(string)
		m.DB.Where(&AGODA_Hotel{Id: id}).FirstOrCreate(&AGODA_Hotel{
			Id:      id,
			Content: string(content),
		})
	}

	return nil
}

func (m *AgodaClient) SaveHotelDescriptionsIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of hotel descriptions : %d\n", len(datas))
	for _, item := range datas {
		//fmt.Printf("Country : %s\n", item)
		content, _ := json.Marshal(item)
		id := item.(map[string]interface{})["hotel_id"].(string)
		m.DB.Model(&AGODA_Hotel{Id: id}).Update(&AGODA_Hotel{
			Description: string(content),
		})
	}

	return nil
}

func (m *AgodaClient) SaveHotelAddressesIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of hotel addresses : %d\n", len(datas))
	for _, item := range datas {
		content, _ := json.Marshal(item)
		id := item.(map[string]interface{})["hotel_id"].(string)
		m.DB.Model(&AGODA_Hotel{Id: id}).Update(&AGODA_Hotel{
			Address: string(content),
		})
	}

	return nil
}

func (m *AgodaClient) SaveHotelRoomTypesIntoDB(id string, datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of hotel room types : %d\n", len(datas))
	content, _ := json.Marshal(datas)
	m.DB.Model(&AGODA_Hotel{Id: id}).Update(&AGODA_Hotel{
		RoomTypes: string(content),
	})

	return nil
}

func (m *AgodaClient) SaveHotelPicturesIntoDB(id string, datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of hotel pictures : %d\n", len(datas))
	content, _ := json.Marshal(datas)
	m.DB.Model(&AGODA_Hotel{Id: id}).Update(&AGODA_Hotel{
		Pictures: string(content),
	})

	return nil
}

func (m *AgodaClient) SaveHotelFacilitiesIntoDB(id string, datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of hotel facilities : %d\n", len(datas))
	content, _ := json.Marshal(datas)
	m.DB.Model(&AGODA_Hotel{Id: id}).Update(&AGODA_Hotel{
		Facilities: string(content),
	})

	return nil
}

func (m *AgodaClient) SaveLanguagesIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of languages : %d\n", len(datas))
	for _, item := range datas {
		//fmt.Printf("Country : %s\n", item)
		content, _ := json.Marshal(item)
		id := item.(map[string]interface{})["language_id"].(string)
		m.DB.Where(&AGODA_Language{Id: id}).FirstOrCreate(&AGODA_Language{
			Id:      id,
			Content: string(content),
		})
	}

	return nil
}

func (m *AgodaClient) SaveHotelChainsIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of hotel chain : %d\n", len(datas))
	for _, item := range datas {
		//fmt.Printf("Country : %s\n", item)
		content, _ := json.Marshal(item)
		id := item.(map[string]interface{})["chain_id"].(string)
		m.DB.Where(AGODA_HotelChain{Id: id}).FirstOrCreate(&AGODA_HotelChain{
			Id:      id,
			Content: string(content),
		})
	}

	return nil
}

func (m *AgodaClient) SaveHotelBrandsIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of brands : %d\n", len(datas))
	for _, item := range datas {
		content, _ := json.Marshal(item)
		id := item.(map[string]interface{})["brand_id"].(string)
		m.DB.Where(&AGODA_HotelBrand{Id: id}).FirstOrCreate(&AGODA_HotelBrand{
			Id:      id,
			Content: string(content),
		})
	}

	return nil
}

func (m *AgodaClient) SaveStatesIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of states : %d\n", len(datas))
	for _, item := range datas {
		content, _ := json.Marshal(item)
		id := item.(map[string]interface{})["state_id"].(string)
		m.DB.Where(&AGODA_State{Id: id}).FirstOrCreate(&AGODA_State{
			Id:      id,
			Content: string(content),
		})
	}

	return nil
}

func (m *AgodaClient) SaveBenefitsIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of benefits : %d\n", len(datas))
	for _, item := range datas {
		content, _ := json.Marshal(item)
		id := item.(map[string]interface{})["benefit_id"].(string)
		m.DB.Where(&AGODA_Benefit{Id: id}).FirstOrCreate(&AGODA_Benefit{
			Id:      id,
			Content: string(content),
		})
	}

	return nil
}

func (m *AgodaClient) GetFeedData(feedId int, params ...string) []byte {
	httpClient := utils.NewIntegrationHttp(AGODA_BASE_URL, m.CreateHttpHeaders())

	urlParameters := fmt.Sprintf("?feed_id=%d&apikey=%s",
		feedId,
		m.ApiKey)
	if len(params) > 0 {
		urlParameters += params[0]
	}

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	return httpResponse.ResponseBody
}

// some utils
func (m *AgodaClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "x-www-form-urlencorded",
		"Accept":       "application/xml",
	}
}

func (m *AgodaClient) Save() {

}

func ConvertFloat64ToString(s float64) string {
	return fmt.Sprintf("%f", s)
}
