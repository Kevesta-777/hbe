package repository

import (
	"fmt"
	"strings"
	"time"

	. "github.com/ahmetb/go-linq"
)

type Hotel struct {
	HotelId    int     `gorm:"primary_key;column:EANHotelID"`
	StarRating float32 `gorm:"column:StarRating" json:"starRating"`
	Name       string  `gorm:"column:Name" json:"name"`
	Address1   string  `gorm:"column:Address1" json:"address1"`
	Address2   string  `gorm:"column:Address2" json:"address2"`
	City       string  `gorm:"column:City" json:"city"`
	Country    string  `gorm:"column:Country" json:"country"`
	PostalCode string  `gorm:"column:PostalCode"`
	State      string  `gorm:"column:StateProvince"`
	Lat        float32 `gorm:"column:Latitude"`
	Lon        float32 `gorm:"column:Longitude"`

	HotelImages            []*HotelImage     `gorm:"-"`
	HotelAttributes        []*HotelAttribute `gorm:"-"`
	FullAddressFromContent string            `gorm:"-"`
	GuestRating            *GuestRating      `gorm:"-" json:"guestRating"`
}

type GuestRating struct {
	Count                 int                `gorm:"column:count" json:"count"`
	RecommendationPercent float64            `gorm:"column:recommendationPercent" json:"recommendationPercent"`
	OverallRating         float64            `gorm:"column:overallRating" json:"overallRating"`
	Items                 []*GuestRatingItem `gorm:"column:items" json:"items"`
}

type GuestRatingItem struct {
	Name          string  `gorm:"column:name" json:"name"`
	Rating        float64 `gorm:"column:rating" json:"rating"`
	RatingPresent bool    `gorm:"column:ratingPresent" json:"ratingPresent"`
}

func (m *Hotel) TableName() string {
	return "activepropertylist"
}

func (m *Hotel) Address() string {
	return fmt.Sprintf("%s %s", m.Address1, m.Address2)
}

func (m *Hotel) FullAddress() string {

	fullAddressItems := []string{}

	fullAddressItems = append(fullAddressItems, m.Address1)

	if m.Address2 != "" {
		fullAddressItems = append(fullAddressItems, m.Address2)
	}

	fullAddressItems = append(fullAddressItems, m.City)

	if m.State != "" {
		fullAddressItems = append(fullAddressItems, m.State)
	}

	fullAddressItems = append(fullAddressItems, m.PostalCode)
	fullAddressItems = append(fullAddressItems, m.Country)

	return strings.Join(fullAddressItems, ", ")

	//return fmt.Sprintf("%s, %s, %s, %s, %s", m.Address1, m.Address2, m.City, m.PostalCode, m.Country)
}

func (m *Hotel) GetDefaultImagesOrFirst() []*HotelImage {

	defaultImages := []*HotelImage{}
	for _, hotelImage := range m.HotelImages {

		if hotelImage.DefaultImage {
			defaultImages = append(defaultImages, hotelImage)
		}
	}

	if len(defaultImages) == 0 && len(m.HotelImages) > 0 {

		defaultImages = append(defaultImages, m.HotelImages[0])
	}

	return defaultImages
}

type HotelExt struct {
	HotelId    int     `gorm:"primary_key;column:EANHotelID"`
	StarRating float32 `gorm:"column:StarRating"`
	Name       string  `gorm:"column:Name"`
	Address1   string  `gorm:"column:Address1"`
	Address2   string  `gorm:"column:Address2"`
	City       string  `gorm:"column:City"`
	Country    string  `gorm:"column:Country"`
	State      string  `gorm:"column:StateProvince"`
	Lat        float32 `gorm:"column:Latitude"`
	Lon        float32 `gorm:"column:Longitude"`

	SequenceNumber   int    `gorm:"column:SequenceNumber"`
	PostalCode       string `gorm:"column:PostalCode"`
	AirportCode      string `gorm:"column:AirportCode"`
	PropertyCategory int    `gorm:"column:PropertyCategory"`
	PropertyCurrency string `gorm:"column:PropertyCurrency"`
	Confidence       int    `gorm:"column:Confidence"`
	SupplierType     string `gorm:"column:SupplierType"`
	Location         string `gorm:"column:Location"`
	CheckInTime      string `gorm:"column:CheckInTime"`
	CheckOutTime     string `gorm:"column:CheckOutTime"`
}

func (m *HotelExt) TableName() string {
	return "activepropertylist"
}

type HotelLocal struct {
	HotelExt

	ChainCodeId int `gorm:"column:ChainCodeID"`

	CustomTableName string `gorm:"-"`
}

func (m *HotelLocal) TableName() string {

	if m.CustomTableName == "" {
		return "activepropertylist"
	}

	return m.CustomTableName
}

type HotelExtView struct {
	HotelId    int     `gorm:"primary_key;column:EANHotelID"`
	StarRating float32 `gorm:"column:StarRating"`
	Name       string  `gorm:"column:Name"`
	Address1   string  `gorm:"column:Address1"`
	Address2   string  `gorm:"column:Address2"`
	City       string  `gorm:"column:City"`
	Country    string  `gorm:"column:Country"`
	State      string  `gorm:"column:StateProvince"`
	Lat        float32 `gorm:"column:Latitude"`
	Lon        float32 `gorm:"column:Longitude"`

	SequenceNumber   int    `gorm:"column:SequenceNumber"`
	PostalCode       string `gorm:"column:PostalCode"`
	AirportCode      string `gorm:"column:AirportCode"`
	PropertyCategory int    `gorm:"column:PropertyCategory"`
	PropertyCurrency string `gorm:"column:PropertyCurrency"`
	Confidence       int    `gorm:"column:Confidence"`
	SupplierType     string `gorm:"column:SupplierType"`
	Location         string `gorm:"column:Location"`
	CheckInTime      string `gorm:"column:CheckInTime"`
	CheckOutTime     string `gorm:"column:CheckOutTime"`

	CountryName string `gorm:"column:CountryName"`
}

func (m *HotelExtView) TableName() string {
	return "activepropertylist"
}

type HotelBasicInfo struct {
	HotelId    int     `gorm:"primary_key;column:EANHotelID"`
	StarRating float32 `gorm:"column:StarRating"`
}

func (m *HotelBasicInfo) TableName() string {
	return "activepropertylist"
}

type HotelBasicUpdate struct {
	HotelId int    `gorm:"primary_key;column:EANHotelID"`
	Name    string `gorm:"column:Name"`
}

func (m *HotelBasicUpdate) TableName() string {
	return "activepropertylist"
}

type IHotelRepository interface {
	SaveExt(hotel *HotelExt) *HotelExt
	Get(hotelId int) *Hotel
	GetExt(hotelId int) *HotelExt
	GetExtView(hotelId int) *HotelExtView
	ListByHotelIds(hotelIds []int) []*Hotel
	//GetFullInfo(hotelId int) *Hotel
	//ListFullInfoByHotelIds(hotelIds []int) map[int]*Hotel
	ListFullInfoByHotelIds_NoImagesNoAttr(hotelIds []int) map[int]*Hotel
	MapByHotelIds(hotelIds []int) map[int]*Hotel
	ListAllHotels() []*HotelBasicInfo
	SaveLocal(data *HotelLocal) error
	ListBasicWithCallback(callback func(hotelBasic *HotelBasicInfoSearch), hbeSearchHotels string)
	SaveBasicUpdate(hotelBasicUpdate *HotelBasicUpdate) error
	UpdateHotelNameSearchIndex() error
}

type HotelRepository struct {
	BaseRepository
}

func NewHotelRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *HotelRepository {

	rep := &HotelRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *HotelRepository) ListAllHotels() []*HotelBasicInfo {

	ormDb := m.GetConnection()
	//defer ormDb.Close()

	var hotels []*HotelBasicInfo

	ormDb.Find(&hotels)

	return hotels
}

func (m *HotelRepository) SaveExt(hotel *HotelExt) *HotelExt {

	ormDb := m.GetConnection()

	if m.Get(hotel.HotelId) == nil {

		ormDb.Create(hotel)
	} else {

		ormDb.Save(hotel)
	}

	return hotel
}

func (m *HotelRepository) SaveBasicUpdate(hotelBasicUpdate *HotelBasicUpdate) error {

	ormDb := m.GetConnection()

	errDb := ormDb.Save(hotelBasicUpdate)

	return errDb.Error
}

func (m *HotelRepository) GetExt(hotelId int) *HotelExt {

	ormDb := m.GetConnection()

	var hotel HotelExt

	notFound := ormDb.Where(hotelId).First(&hotel).RecordNotFound()

	if notFound {
		return nil
	} else {
		return &hotel
	}
}

func (m *HotelRepository) GetExtView(hotelId int) *HotelExtView {

	ormDb := m.GetConnection()

	var hotel HotelExtView

	err := ormDb.Raw(`select a.*, cl."CountryName" from activepropertylist a
	left join countrylist cl on a."Country" = cl."CountryCode" where "EANHotelID" = ?`, hotelId).Scan(&hotel)

	if err.Error != nil {

		return nil
	} else {
		return &hotel
	}
}

func (m *HotelRepository) Get(hotelId int) *Hotel {

	ormDb := m.GetConnection()

	var hotel *Hotel = &Hotel{}

	notFound := ormDb.Where(hotelId).First(hotel).RecordNotFound()

	if notFound {
		return nil
	} else {
		return hotel
	}
}

func (m *HotelRepository) ListByHotelIds(hotelIds []int) []*Hotel {

	time1 := time.Now()

	ormDb := m.GetConnection()
	//defer ormDb.Close()

	var hotels []*Hotel

	ormDb.Where(hotelIds).Find(&hotels)

	time2 := time.Now()

	fmt.Printf("hotel records %.3f\n", time2.Sub(time1).Seconds())

	return hotels
}

func (m *HotelRepository) ListByHotelIdsChannel(hotelIds []int, channel chan []*Hotel) {

	channel <- m.ListByHotelIds(hotelIds)
}

/*
func (m *HotelRepository) GetFullInfo(hotelId int) *Hotel {

	hotels := m.ListFullInfoByHotelIds([]int{hotelId})

	if len(hotels) > 0 {
		return hotels[hotelId]
	}

	return nil
}
*/

func (m *HotelRepository) MapByHotelIds(hotelIds []int) map[int]*Hotel {

	hotels := m.ListByHotelIds(hotelIds)

	hotelsIndexed := map[int]*Hotel{}
	From(hotels).ForEach(func(item interface{}) {
		hotelsIndexed[item.(*Hotel).HotelId] = item.(*Hotel)
	})

	return hotelsIndexed
}

func (m *HotelRepository) ListFullInfoByHotelIds_NoImagesNoAttr(hotelIds []int) map[int]*Hotel {

	hotelChannel := make(chan []*Hotel)
	go m.ListByHotelIdsChannel(hotelIds, hotelChannel)

	hotels := <-hotelChannel
	hotelsIndexed := map[int]*Hotel{}
	From(hotels).ForEach(func(item interface{}) {
		hotelsIndexed[item.(*Hotel).HotelId] = item.(*Hotel)
	})

	return hotelsIndexed
}

/*
func (m *HotelRepository) ListFullInfoByHotelIds(hotelIds []int) map[int]*Hotel {

	hotelChannel := make(chan []*Hotel)
	go m.ListByHotelIdsChannel(hotelIds, hotelChannel)
	//hotels := <-hotelChannel

	hotelImageRepository := m.BaseRepository.RepositoryFactory.CreateHotelImageRepository()
	hotelImageChannel := make(chan []*HotelImage)
	go hotelImageRepository.ListByHotelIdsChannel(hotelIds, hotelImageChannel)
	//hotelImages := <-hotelImageChannel

	hotelAttributeRepository := m.BaseRepository.RepositoryFactory.CreateHotelAttributeRepository()
	hotelAttributeChannel := make(chan []*HotelAttribute)
	go hotelAttributeRepository.ListByHotelIdsChannel(hotelIds, hotelAttributeChannel)
	//hotelAttributes := <-hotelAttributeChannel

	hotels := <-hotelChannel
	hotelsIndexed := map[int]*Hotel{}
	From(hotels).ForEach(func(item interface{}) {
		hotelsIndexed[item.(*Hotel).HotelId] = item.(*Hotel)
	})

	hotelImages := <-hotelImageChannel
	From(hotelImages).GroupBy(
		func(hotelImage interface{}) interface{} { return hotelImage.(*HotelImage).HotelId },
		func(hotelImage interface{}) interface{} { return hotelImage.(*HotelImage) },
	).ForEach(func(group interface{}) {
		key := group.(Group).Key.(int)
		groupItems := group.(Group).Group

		if hotel, ok := hotelsIndexed[key]; ok {

			for _, value := range groupItems {

				hotel.HotelImages = append(hotel.HotelImages, value.(*HotelImage))
			}
		}
	})

	hotelAttributes := <-hotelAttributeChannel
	From(hotelAttributes).GroupBy(
		func(hotelAttr interface{}) interface{} { return hotelAttr.(*HotelAttribute).HotelId },
		func(hotelAttr interface{}) interface{} { return hotelAttr.(*HotelAttribute) },
	).ForEach(func(group interface{}) {
		key := group.(Group).Key.(int)
		groupItems := group.(Group).Group

		if hotel, ok := hotelsIndexed[key]; ok {

			for _, value := range groupItems {

				hotel.HotelAttributes = append(hotel.HotelAttributes, value.(*HotelAttribute))
			}
		}
	})

	return hotelsIndexed
}

*/

func (m *HotelRepository) SaveLocal(data *HotelLocal) error {

	ormDb := m.GetConnection()

	return ormDb.Create(data).Error

}

func (m *HotelRepository) UpdateHotelNameSearchIndex() error {

	ormDb := m.GetConnection()

	return ormDb.Exec(`update activepropertylist set "search_tsv" = to_tsvector("Name" || ' ' || "City" )`).Error
}
