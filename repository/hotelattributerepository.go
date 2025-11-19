package repository

import (
	"fmt"
	"time"
)

type HotelAttribute struct {
	HotelId       int    `gorm:"primary_key;column:EANHotelID"`
	AttributeId   int    `gorm:"column:AttributeID"`
	AttributeDesc string `gorm:"column:AttributeDesc"`
	Type          string `gorm:"column:Type"`
	SubType       string `gorm:"column:SubType"`
}

type IHotelAttributeRepository interface {
	ListByHotelIds(hotelIds []int) []*HotelAttribute
	ListByHotelIdsChannel(hotelIds []int, channel chan []*HotelAttribute)
}

type HotelAttributeRepository struct {
	BaseRepository
}

func NewHotelAttributeRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *HotelAttributeRepository {

	rep := &HotelAttributeRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *HotelAttributeRepository) ListByHotelIds(hotelIds []int) []*HotelAttribute {

	ormDb := m.GetConnection()
	//defer ormDb.Close()

	time1 := time.Now()
	var hotelAttributes []*HotelAttribute

	ormDb.Raw("select a.\"EANHotelID\", b.\"AttributeID\", b.\"AttributeDesc\", b.\"Type\", b.\"SubType\" from propertyattributelink a join attributelist b on a.\"AttributeID\" = b.\"AttributeID\" where \"EANHotelID\" in (?)", hotelIds).Scan(&hotelAttributes)

	time2 := time.Now()

	fmt.Printf("1 hotel attributes records %.3f\n", time2.Sub(time1).Seconds())

	fmt.Printf("%s", "select a.\"EANHotelID\", b.\"AttributeID\", b.\"AttributeDesc\", b.\"Type\", b.\"SubType\" from propertyattributelink a join attributelist b on a.\"AttributeID\" = b.\"AttributeID\" where \"EANHotelID\" in (?)")
	fmt.Printf("%v", hotelIds)

	return hotelAttributes
}

func (m *HotelAttributeRepository) ListByHotelIdsChannel(hotelIds []int, channel chan []*HotelAttribute) {

	channel <- m.ListByHotelIds(hotelIds)
}
