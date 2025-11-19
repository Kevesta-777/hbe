package hoteldo

import (
	"encoding/json"
	"fmt"
	"reflect"

	. "github.com/clbanning/mxj"
	"github.com/jinzhu/gorm"
	"roomres/hoteldataimport/utils"
)

var HOTELDO_BASE_URL string = "http://testxml.e-tsw.com/AffiliateService/AffiliateService.svc/restful/"

const ProviderID = 11

const (
	PATH_DESTINATIONS       = "GetDestinations"
	PATH_AVAILABILITYSTATUS = "GetAvailabilityStatus"
	PATH_MEALS              = "GetMeals"
	PATH_COUNTRIES          = "GetCountries"
	PATH_CITIES             = "GetCities"
	PATH_HOTELSCOMPLETE     = "GetHotelsComplete"
	PATH_HOTELS             = "GetHotels"
	PATH_HOTELINFORMATION   = "GetHotelInformation"
)

type HotelDOClient struct {
	DB            *gorm.DB
	AffiliateID   string
	LanguageID    string
	DestinationID string
	CountryID     string
}

func InitClient(db *gorm.DB, affiliateId string, languageId string, destinationId string, countryId string) *HotelDOClient {
	return &HotelDOClient{
		DB:            db,
		AffiliateID:   affiliateId,
		LanguageID:    languageId,
		DestinationID: destinationId,
		CountryID:     countryId,
	}
}

func (m *HotelDOClient) ProcessDestinations() error {
	content := m.GetFeedData(PATH_DESTINATIONS)

	mv, err := NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	values, err := mv.ValuesForPath("*.*")
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	//save into db
	err = m.SaveDestinationsIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}

func (m *HotelDOClient) ProcessAvailabilities() error {
	content := m.GetFeedData(PATH_AVAILABILITYSTATUS)

	mv, err := NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	values, err := mv.ValuesForPath("*.*")
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	//save into db
	err = m.SaveAvailabilitiesIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}
func (m *HotelDOClient) ProcessMeals() error {
	content := m.GetFeedData(PATH_MEALS)

	mv, err := NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	values, err := mv.ValuesForPath("*.*")
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	//save into db
	err = m.SaveMealsIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}
func (m *HotelDOClient) ProcessCountries() error {
	content := m.GetFeedData(PATH_COUNTRIES)

	mv, err := NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	values, err := mv.ValuesForPath("*.*")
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
func (m *HotelDOClient) ProcessCities() error {
	content := m.GetFeedData(PATH_CITIES)

	mv, err := NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	values, err := mv.ValuesForPath("*.*")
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
func (m *HotelDOClient) ProcessHotelComplete() error {
	//get hotels

	content := m.GetFeedData(PATH_HOTELSCOMPLETE, "&h=")

	mv, err := NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	values, err := mv.ValuesForPath("*.*")
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	//save into db
	err = m.SaveHotelCompleteIntoDB(values)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
	}
	return err
}
func (m *HotelDOClient) ProcessHotelInformations() error {
	hotels := []*HotelDO_Hotel{}
	start := 0
	limit := 10000
	for true {
		m.DB.Limit(limit).Offset(start).Select("id").Find(&hotels)
		if len(hotels) == 0 {
			break
		}

		fmt.Printf("hotels=%d\n", len(hotels))

		for _, hotel := range hotels {
			content := m.GetFeedData(PATH_HOTELINFORMATION, "&ip=201.147.113.232&c=US&h="+hotel.Id)

			fmt.Printf("content = %s\n", content)
			mv, err := NewMapXml(content)

			if err != nil {
				fmt.Println(err.Error())
				return err
			}

			values, err := mv.ValuesForPath("HotelInformation.Hotel")
			if err != nil {
				fmt.Println(err.Error())
				return err
			}

			//save into db
			err = m.SaveHotelInformationIntoDB(values)
			if err != nil {
				fmt.Printf("Error = %s\n", err)
			}
		}
		start += limit
	}
	return nil
}
func (m *HotelDOClient) ProcessHotels() error {
	content := m.GetFeedData(PATH_HOTELS)

	mv, err := NewMapXml(content)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	values, err := mv.ValuesForPath("*.*")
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
}

func (m *HotelDOClient) SaveDestinationsIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of destinations : %d\n%+v", len(datas), datas)
	for _, item := range datas {
		content, _ := json.Marshal(item)
		var id string
		v := reflect.ValueOf(item)
		if v.Kind() == reflect.Map {
			for _, key := range v.MapKeys() {
				strct := v.MapIndex(key)
				if key.Interface() == "Id" {
					id = strct.Interface().(string)
				}
			}
		}
		var temp HotelDO_Destination
		m.DB.Where(&HotelDO_Destination{Id: id}).Assign(&HotelDO_Destination{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HotelDOClient) SaveAvailabilitiesIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of availabilities : %d\n%+v", len(datas), datas)
	for _, item := range datas {
		content, _ := json.Marshal(item)
		var id string
		v := reflect.ValueOf(item)
		if v.Kind() == reflect.Map {
			for _, key := range v.MapKeys() {
				strct := v.MapIndex(key)
				if key.Interface() == "Id" {
					id = strct.Interface().(string)
				}
			}
		}
		var temp HotelDO_AvailabilityStatus
		m.DB.Where(&HotelDO_AvailabilityStatus{Id: id}).Assign(&HotelDO_AvailabilityStatus{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HotelDOClient) SaveMealsIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of meals : %d\n%+v", len(datas), datas)
	for _, item := range datas {
		content, _ := json.Marshal(item)
		var id string
		v := reflect.ValueOf(item)
		if v.Kind() == reflect.Map {
			for _, key := range v.MapKeys() {
				strct := v.MapIndex(key)
				if key.Interface() == "Id" {
					id = strct.Interface().(string)
				}
			}
		}
		var temp HotelDO_Meal
		m.DB.Where(&HotelDO_Meal{Id: id}).Assign(&HotelDO_Meal{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HotelDOClient) SaveCountriesIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of countries : %d\n%+v", len(datas), datas)
	for _, item := range datas {
		content, _ := json.Marshal(item)
		var id string
		v := reflect.ValueOf(item)
		if v.Kind() == reflect.Map {
			for _, key := range v.MapKeys() {
				strct := v.MapIndex(key)
				if key.Interface() == "Id" {
					id = strct.Interface().(string)
				}
			}
		}
		var temp HotelDO_Country
		m.DB.Where(&HotelDO_Country{Id: id}).Assign(&HotelDO_Country{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HotelDOClient) SaveCitiesIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of cities : %d\n%+v", len(datas), datas)
	for _, item := range datas {
		content, _ := json.Marshal(item)
		var id string
		v := reflect.ValueOf(item)
		if v.Kind() == reflect.Map {
			for _, key := range v.MapKeys() {
				strct := v.MapIndex(key)
				if key.Interface() == "Id" {
					id = strct.Interface().(string)
				}
			}
		}
		var temp HotelDO_City
		m.DB.Where(&HotelDO_City{Id: id}).Assign(&HotelDO_City{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HotelDOClient) SaveHotelCompleteIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of HotelComplete : %d\n%+v", len(datas), datas)
	for _, item := range datas {
		content, _ := json.Marshal(item)
		var id string
		v := reflect.ValueOf(item)
		if v.Kind() == reflect.Map {
			for _, key := range v.MapKeys() {
				strct := v.MapIndex(key)
				if key.Interface() == "Id" {
					id = strct.Interface().(string)
				}
			}
		}
		var temp HotelDO_HotelComplete
		m.DB.Where(&HotelDO_HotelComplete{Id: id}).Assign(&HotelDO_HotelComplete{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HotelDOClient) SaveHotelsIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of hotels : %d\n%+v", len(datas), datas)
	for _, item := range datas {
		content, _ := json.Marshal(item)
		var id string
		v := reflect.ValueOf(item)
		if v.Kind() == reflect.Map {
			for _, key := range v.MapKeys() {
				strct := v.MapIndex(key)
				if key.Interface() == "Id" {
					id = strct.Interface().(string)
				}
			}
		}
		var temp HotelDO_Hotel
		m.DB.Where(&HotelDO_Hotel{Id: id}).Assign(&HotelDO_Hotel{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&temp)
	}

	return nil
}

func (m *HotelDOClient) SaveHotelInformationIntoDB(datas []interface{}) error {
	if len(datas) == 0 {
		return nil
	}
	fmt.Printf("Count of HotelInformation : %d\n%+v\n", len(datas), datas)
	for _, item := range datas {
		content, _ := json.Marshal(item)
		var id string
		v := reflect.ValueOf(item)
		if v.Kind() == reflect.Map {
			for _, key := range v.MapKeys() {
				strct := v.MapIndex(key)
				if key.Interface() == "Id" {
					id = strct.Interface().(string)
				}
			}
		}
		var hotel HotelDO_HotelInformation
		m.DB.Where(&HotelDO_HotelInformation{Id: id}).Assign(&HotelDO_HotelInformation{
			Id:      id,
			Content: string(content),
		}).FirstOrCreate(&hotel)
	}

	return nil
}

func (m *HotelDOClient) GetFeedData(feedPath string, additional ...string) []byte {
	full_url := HOTELDO_BASE_URL + feedPath

	httpClient := utils.NewIntegrationHttp(full_url, m.CreateHttpHeaders())

	// urlParameters := fmt.Sprintf("?a=%s&l=%s&d=%s&ic=%s",
	// 	m.AffiliateID,
	// 	m.LanguageID,
	// 	m.DestinationID,
	// 	m.CountryID)
	urlParameters := fmt.Sprintf("?a=%s&l=%s",
		m.AffiliateID,
		m.LanguageID,
	)
	if len(additional) > 0 {
		for _, addition := range additional {
			urlParameters += addition
		}
	}

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: urlParameters,
		})

	return httpResponse.ResponseBody
}

// some utils
func (m *HotelDOClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
}
func ConvertFloat64ToString(s float64) string {
	return fmt.Sprintf("%f", s)
}
