package local

import (
	"encoding/json"
	"fmt"
	"roomres/model/rapid"
	"roomres/repository"
	"strconv"
)

func (m *LocalContentAction) ImportHotel(hotelData string) {

	var hotel *rapid.Hotel

	err := json.Unmarshal([]byte(hotelData), &hotel)

	if err != nil || hotel == nil || !hotel.Valid() {

		fmt.Printf("error parsing %s / %s \n", hotelData, err)

		return
	}

	rapidHotelId, _ := strconv.Atoi(hotel.PropertyId)

	var hotelIds, found = RapidToEanMappings[rapidHotelId]

	if !found || len(hotelIds) == 0 {
		fmt.Println("Rapid mapping to EAN not found", rapidHotelId)

		return
	}

	hotelLocal := m.ProduceHotelRecordFromRapid(hotelIds[0], hotel)

	hotelLocal.CustomTableName = hotelLocal.TableName() + "_tmp"

	errSave := m.HotelRepository.SaveLocal(hotelLocal)

	if errSave != nil {

		fmt.Println("Saving Error", hotel.PropertyId, errSave)

		return
	}

}

func (m *LocalContentAction) ProduceHotelRecordFromRapid(hotelId int, hotel *rapid.Hotel) *repository.HotelLocal {

	//rapidId, _ := strconv.Atoi(hotel.PropertyId)
	/*mappings := m.HotelRapidMappingRepository.ListByHotelId(rapidId)

	if len(mappings) == 0 {
		return nil
	}

	*/

	localHotel := &repository.HotelLocal{}

	//localHotel.HotelId = mappings[0].HotelId

	localHotel.HotelId = hotelId

	localHotel.Name = hotel.Name

	if hotel.Address != nil {

		localHotel.Address1 = hotel.Address.Line1
		localHotel.Address2 = hotel.Address.Line2
		localHotel.City = hotel.Address.City
		localHotel.State = hotel.Address.State
		localHotel.PostalCode = hotel.Address.PostalCode
		localHotel.Country = hotel.Address.CountryCode
	}

	if hotel.Location != nil && hotel.Location.Coordinates != nil {

		localHotel.Lat = float32(hotel.Location.Coordinates.Latitude)
		localHotel.Lon = float32(hotel.Location.Coordinates.Longitude)
	}

	// where is the airport code ?

	if hotel.Category != nil {
		localHotel.PropertyCategory, _ = strconv.Atoi(hotel.Category.Id)
	}

	if hotel.Ratings != nil && hotel.Ratings.Property != nil && hotel.Ratings.Property.Type == "Star" {

		starRating, _ := strconv.ParseFloat(hotel.Ratings.Property.Rating, 64)
		localHotel.StarRating = float32(starRating)
	}

	if hotel.OnsitePayment != nil {

		localHotel.PropertyCurrency = hotel.OnsitePayment.Currency
	}

	if hotel.Chain != nil {

		localHotel.ChainCodeId, _ = strconv.Atoi(hotel.Chain.Id)
	}

	if hotel.CheckIn != nil {

		localHotel.CheckInTime = hotel.CheckIn.BeginTime
	}

	if hotel.CheckOut != nil {

		localHotel.CheckOutTime = hotel.CheckOut.Time
	}

	return localHotel
}
