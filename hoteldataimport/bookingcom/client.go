package bookingcom

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/jinzhu/gorm"
	"roomres/hoteldataimport/utils"
)

var BOOKING_URL_HOTELS string = "https://distribution-xml.booking.com/2.4/json/hotels?language=en&city_ids=-1603135&extras=hotel_info"

const ProviderID = 17

type BookingClient struct {
	DB    *gorm.DB
	Token string
}

func InitClient(db *gorm.DB, token string) *BookingClient {
	return &BookingClient{
		DB:    db,
		Token: token,
	}
}

//Hotels
func (m *BookingClient) ProcessHotels() error {
	fmt.Printf("ProcessHotels Start\n")
	respData, err := m.GetHotels()
	if err != nil {
		fmt.Printf("Error = %s\n", err)
		return err
	}
	err = m.SaveHotelsIntoDB(respData)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
		return err
	}
	fmt.Printf("ProcessHotels End\n")

	return nil
}

func (m *BookingClient) GetHotels() (*HotelResponse, error) {
	httpClient := utils.NewIntegrationHttp(BOOKING_URL_HOTELS, m.CreateHttpHeaders())

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	var searchResponse *HotelResponse

	errResponse := json.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		fmt.Println(errResponse.Error())
		return nil, errResponse
	}

	return searchResponse, nil
}

func (m *BookingClient) SaveHotelsIntoDB(data *HotelResponse) error {
	if data == nil {
		return nil
	}

	for _, item := range data.Hotels {
		var temp Bookingcom_Hotel
		hotelData := item.HotelData
		m.DB.Where(&Bookingcom_Hotel{Id: item.HotelId}).Assign(&Bookingcom_Hotel{
			Id:                    item.HotelId,
			Name:                  hotelData.Name,
			Country:               hotelData.Country,
			City:                  hotelData.City,
			Address:               hotelData.Address,
			Zip:                   hotelData.Zip,
			Class:                 hotelData.Class,
			ExactClass:            hotelData.ExactClass,
			DeepLinkUrl:           hotelData.DeepLinkUrl,
			NumberOfRooms:         hotelData.NumberOfRooms,
			MaxRoomsInReservation: hotelData.MaxRoomsInReservation,
			DefaultLanguage:       hotelData.DefaultLanguage,
			IsClosed:              hotelData.IsClosed,
			HotelTypeId:           hotelData.HotelTypeId,
			CheckInFrom:           hotelData.CheckinCheckoutTimes.CheckinFrom,
			CheckInTo:             hotelData.CheckinCheckoutTimes.CheckinTo,
			CheckOutFrom:          hotelData.CheckinCheckoutTimes.CheckoutFrom,
			CheckOutTo:            hotelData.CheckinCheckoutTimes.CheckoutTo,
			CityId:                hotelData.CityId,
			Currency:              hotelData.Currency,
			ReviewScore:           hotelData.ReviewScore,
			Latitude:              hotelData.Location.Latitude,
			Longitude:             hotelData.Location.Longitude,
			Url:                   hotelData.Url,
			Ranking:               hotelData.Ranking,
		}).FirstOrCreate(&temp)
	}

	return nil
}

// some utils
func (m *BookingClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Basic " + m.Token,
	}
}
func ConvertFloat64ToString(s float64) string {
	return fmt.Sprintf("%f", s)
}
func ConvertIntToString(s int) string {
	return strconv.Itoa(s)
}
