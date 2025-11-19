package repository

import (
	"strings"
)

type HotelImage struct {
	HotelId      int    `gorm:"primary_key;column:EANHotelID"`
	Caption      string `gorm:"column:Caption"`
	ImageUrl     string `gorm:"column:URL"`
	ThumbnailUrl string `gorm:"column:ThumbnailURL"`
	DefaultImage bool   `gorm:"column:DefaultImage"`

	SkipUrlChange bool `gorm:"-"`
}

func (m *HotelImage) TableName() string {
	return "hotelimagelist"
}

func (m *HotelImage) GetImageUrl() string {
	if m.SkipUrlChange {
		return m.ImageUrl
	} else {
		return strings.Replace(m.ImageUrl, "http://", "https://", 1)
	}
}

type IHotelImageRepository interface {
	//ListByHotelIds(hotelIds []int) []*HotelImage
	//ListByHotelIdsChannel(hotelIds []int, channel chan []*HotelImage)
	SaveAll(hotelId int, items []*HotelImage) []*HotelImage
}

type HotelImageRepository struct {
	BaseRepository
}

func NewHotelImageRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *HotelImageRepository {

	rep := &HotelImageRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *HotelImageRepository) SaveAll(hotelId int, items []*HotelImage) []*HotelImage {

	savedItems := []*HotelImage{}

	ormDb := m.GetConnection()

	tx := ormDb.Begin()

	ormDb.Where(hotelId).Delete(&HotelImage{})

	for i, _ := range items {

		items[i].HotelId = hotelId

		ormDb.Create(items[i])

		savedItems = append(savedItems, items[i])
	}

	tx.Commit()

	return savedItems
}

/*
func (m *HotelImageRepository) ListByHotelIds(hotelIds []int) []*HotelImage {

	time1 := time.Now()

	ormDb := m.GetConnection()
	//defer ormDb.Close()

	var hotelImages []*HotelImage

	ormDb.Where(hotelIds).Find(&hotelImages)

	time2 := time.Now()

	fmt.Printf("hotel image records %.3f\n", time2.Sub(time1).Seconds())

	return hotelImages
}

func (m *HotelImageRepository) ListByHotelIdsChannel(hotelIds []int, channel chan []*HotelImage) {

	channel <- m.ListByHotelIds(hotelIds)
}

*/
