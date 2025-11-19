package action

import (
	"roomres/action"
	. "roomres/api/model"
	"roomres/api/repository"
	"strconv"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
)

type HotelAction struct {
	Context                       echo.Context
	HotelRepository               *repository.HotelRepository
	ProviderPriceReportRepository *repository.ProviderPriceReportRepository
}

func NewHotelAction(context echo.Context) *HotelAction {
	return &HotelAction{
		Context:                       context,
		HotelRepository:               repository.NewHotelRepository(context.Get("db").(*gorm.DB)),
		ProviderPriceReportRepository: repository.NewProviderPriceReportRepository(context.Get("db").(*gorm.DB)),
	}
}

func (m *HotelAction) GetHotels(providerId string, query string, starRating string, offset int, limit int) (hotels []*Hotel, totalCount int, err error) {
	hotels, err = m.HotelRepository.FindHotels(providerId, query, starRating, offset, limit)
	if err != nil {
		return
	}
	totalCount, err = m.HotelRepository.GetTotalHotelCount(providerId, query, starRating)
	return
}

func (m *HotelAction) GetHotelGeneral(providerId string, hotelId string) (*Hotel, error) {
	return m.HotelRepository.GetHotelGeneral(providerId, hotelId)
}
func (m *HotelAction) GetHotelDescriptions(providerId string, hotelId string) (*Hotel, error) {
	return m.HotelRepository.GetHotelDescriptions(providerId, hotelId)
}
func (m *HotelAction) GetHotelImages(providerId string, hotelId string) (*Hotel, error) {
	return m.HotelRepository.GetHotelImages(providerId, hotelId)
}
func (m *HotelAction) GetHotelRooms(providerId string, hotelId string) (*Hotel, error) {
	return m.HotelRepository.GetHotelRooms(providerId, hotelId)
}
func (m *HotelAction) GetHotelFacilities(providerId string, hotelId string) (*Hotel, error) {
	return m.HotelRepository.GetHotelFacilities(providerId, hotelId)
}
func (m *HotelAction) GetHotelDestinations(providerId string, hotelId string) (*Hotel, error) {
	return m.HotelRepository.GetHotelDestinations(providerId, hotelId)
}
func (m *HotelAction) GetHotelAll(providerId string, hotelId string) (*HotelAll, error) {

	providerIdNum, _ := strconv.Atoi(providerId)
	hotelId = action.AdjustHotelIdToMatchContent(providerIdNum, hotelId)

	hotelGeneral, _ := m.HotelRepository.GetHotelGeneral(providerId, hotelId)
	hotelDescriptions, _ := m.HotelRepository.GetHotelDescriptions(providerId, hotelId)
	hotelImages, _ := m.HotelRepository.GetHotelImages(providerId, hotelId)
	hotelRooms, _ := m.HotelRepository.GetHotelRooms(providerId, hotelId)
	hotelFacilities, _ := m.HotelRepository.GetHotelFacilities(providerId, hotelId)
	hotelDestinations, _ := m.HotelRepository.GetHotelDestinations(providerId, hotelId)

	return &HotelAll{
		ProviderId:   hotelGeneral.ProviderId,
		HotelRef:     hotelGeneral.HotelRef,
		General:      hotelGeneral.ContentItemData,
		Descriptions: hotelDescriptions.ContentItemData,
		Images:       hotelImages.ContentItemData,
		Rooms:        hotelRooms.ContentItemData,
		Facilities:   hotelFacilities.ContentItemData,
		Destinations: hotelDestinations.ContentItemData,
	}, nil
}

func (m *HotelAction) GetProviderPrices(hotelId int) ([]*ProviderPriceReport, error) {
	return m.ProviderPriceReportRepository.GetProviderPrices(hotelId)
}
