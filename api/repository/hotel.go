package repository

import (
	"strings"

	. "roomres/api/model"

	"github.com/jinzhu/gorm"
)

type HotelRepository struct {
	BaseRepository
}

func NewHotelRepository(db *gorm.DB) *HotelRepository {
	rep := &HotelRepository{}
	rep.Db = db
	return rep
}

func (m *HotelRepository) FindHotels(providerId string, query string, starRating string, offset int, limit int) (hotels []*Hotel, err error) {
	db := m.GetConnection()
	err = db.Order("id ASC").Limit(limit).Offset(offset).Where(`provider_id = ?
	and content_item_enum = 1 
	and (UPPER(content_item_data->>'Name') like ? or hotel_ref like ?)  
	and content_item_data->>'StarRating' >= ?
	`, providerId, "%"+strings.ToUpper(query)+"%", "%"+strings.ToUpper(query)+"%", starRating).Find(&hotels).Error
	return
}

func (m *HotelRepository) GetTotalHotelCount(providerId string, query string, starRating string) (count int, err error) {
	db := m.GetConnection()
	err = db.Model(&Hotel{}).Where(`provider_id = ?
	and content_item_enum = 1 
	and (UPPER(content_item_data->>'Name') like ? or hotel_ref like ?) 
	and content_item_data->>'StarRating' >= ?
	`, providerId, "%"+strings.ToUpper(query)+"%", "%"+strings.ToUpper(query)+"%", starRating).Count(&count).Error
	return
}

func (m *HotelRepository) GetHotelGeneral(providerId string, hotelId string) (hotel *Hotel, err error) {
	db := m.GetConnection()
	u := &Hotel{}
	err = db.Where(`provider_id = ?
	and content_item_enum = 1 
	and hotel_ref = ?`, providerId, hotelId).First(&u).Error
	return u, err
}

func (m *HotelRepository) GetHotelDescriptions(providerId string, hotelId string) (hotel *Hotel, err error) {
	db := m.GetConnection()
	u := &Hotel{}
	err = db.Where(`provider_id = ?
	and content_item_enum = 2
	and hotel_ref = ?`, providerId, hotelId).First(&u).Error
	return u, err
}

func (m *HotelRepository) GetHotelImages(providerId string, hotelId string) (hotel *Hotel, err error) {
	db := m.GetConnection()
	u := &Hotel{}
	err = db.Where(`provider_id = ?
	and content_item_enum = 3 
	and hotel_ref = ?`, providerId, hotelId).First(&u).Error
	return u, err
}

func (m *HotelRepository) GetHotelRooms(providerId string, hotelId string) (hotel *Hotel, err error) {
	db := m.GetConnection()
	u := &Hotel{}
	err = db.Where(`provider_id = ?
	and content_item_enum = 4
	and hotel_ref = ?`, providerId, hotelId).First(&u).Error
	return u, err
}

func (m *HotelRepository) GetHotelFacilities(providerId string, hotelId string) (hotel *Hotel, err error) {
	db := m.GetConnection()
	u := &Hotel{}
	err = db.Where(`provider_id = ?
	and content_item_enum = 5
	and hotel_ref = ?`, providerId, hotelId).First(&u).Error
	return u, err
}

func (m *HotelRepository) GetHotelDestinations(providerId string, hotelId string) (hotel *Hotel, err error) {
	db := m.GetConnection()
	u := &Hotel{}
	err = db.Where(`provider_id = ?
	and content_item_enum = 6
	and hotel_ref = ?`, providerId, hotelId).First(&u).Error
	return u, err
}
