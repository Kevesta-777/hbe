package repository

import (
	"log"
	"time"
)

const (
	ContentItemEnum_General            int = 1
	ContentItemEnum_Description        int = 2
	ContentItemEnum_Images             int = 3
	ContentItemEnum_Rooms              int = 4
	ContentItemEnum_Facilities         int = 5
	ContentItemEnum_Destinations       int = 6
	ContentItemEnum_WebSite            int = 7
	ContentItemEnum_WebSiteDescription int = 8
	ContentItemEnum_HotelPolicies      int = 9
)

type HotelProviderContent struct {
	Id              int       `gorm:"primary_key;column:id"`
	ProviderId      int       `gorm:"column:provider_id"`
	HotelRef        string    `gorm:"column:hotel_ref"`
	ContentItemEnum int       `gorm:"column:content_item_enum"`
	ContentItemData string    `gorm:"column:content_item_data"`
	UpdatedAt       time.Time `gorm:"column:updated_at"`
}

func (m *HotelProviderContent) TableName() string {
	return "hotel"
}

type IHotelProviderContentRepository interface {
	Get(id int) *HotelProviderContent
	ListShortByProviderHotelRef(providerId int, hotelRef string) []*HotelProviderContent
	GetByProviderHotelRefItemEnum(providerId int, hotelRef string, contentItemEnum int) *HotelProviderContent
	ListByProviderHotelRefsItemEnum(providerId int, hotelRef []string, contentItemEnum int) []*HotelProviderContent
	Create(item *HotelProviderContent) (*HotelProviderContent, error)
	UpdateData(item *HotelProviderContent) error

	ListByProviderItemEnumCallback(providerId, contentItemEnum int, callback func(hotelProviderContent *HotelProviderContent))
}

type HotelProviderContentRepository struct {
	BaseRepository
}

func NewHotelProviderContentRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *HotelProviderContentRepository {

	rep := &HotelProviderContentRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *HotelProviderContentRepository) Get(id int) *HotelProviderContent {

	ormDb := m.GetConnection()

	var item = &HotelProviderContent{}

	notFound := ormDb.Where(`id = ?`, id).First(item).RecordNotFound()

	if notFound {
		return nil
	} else {
		return item
	}
}

func (m *HotelProviderContentRepository) ListShortByProviderHotelRef(providerId int, hotelRef string) []*HotelProviderContent {

	ormDb := m.GetConnection()

	var hotelProviderContents []*HotelProviderContent

	ormDb.Raw(`
			select id, provider_id, hotel_ref, content_item_enum 
			from hotel where provider_id = ? and hotel_ref = ?`, providerId, hotelRef).Find(&hotelProviderContents)

	return hotelProviderContents
}

func (m *HotelProviderContentRepository) Create(item *HotelProviderContent) (*HotelProviderContent, error) {

	ormDb := m.GetConnection()

	err := ormDb.Create(item)

	if err.Error != nil {

		return nil, err.Error
	}

	return item, nil
}

func (m *HotelProviderContentRepository) UpdateData(item *HotelProviderContent) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update hotel set content_item_data = ?, updated_at = ? where id = ?`,
		item.ContentItemData, item.UpdatedAt, item.Id)

	if err.Error != nil {
		return err.Error
	}

	return nil
}

func (m *HotelProviderContentRepository) GetByProviderHotelRefItemEnum(
	providerId int,
	hotelRef string,
	contentItemEnum int) *HotelProviderContent {

	hotelProviderContents := m.ListByProviderHotelRefsItemEnum(providerId, []string{hotelRef}, contentItemEnum)

	if len(hotelProviderContents) > 0 {
		return hotelProviderContents[0]
	}

	return nil
}

func (m *HotelProviderContentRepository) ListByProviderHotelRefsItemEnum(
	providerId int,
	hotelRef []string,
	contentItemEnum int) []*HotelProviderContent {

	ormDb := m.GetConnection()

	var hotelProviderContents []*HotelProviderContent

	ormDb.Where(`provider_id = ? and hotel_ref in (?) and content_item_enum = ?`,
		providerId, hotelRef, contentItemEnum).Find(&hotelProviderContents)

	return hotelProviderContents
}

func (m *HotelProviderContentRepository) ListByProviderItemEnumCallback(
	providerId, contentItemEnum int,
	callback func(hotelProviderContent *HotelProviderContent),
) {

	ormDb := m.GetConnection()

	rows, err := ormDb.Raw(`
		select id, provider_id, hotel_ref, content_item_enum 
		from hotel 
		where provider_id = ? and content_item_enum = ?`, providerId, contentItemEnum).Rows()

	if err != nil {
		log.Print(err)
	}

	defer rows.Close()
	for rows.Next() {

		var hotelProviderContent HotelProviderContent

		err1 := ormDb.ScanRows(rows, &hotelProviderContent)

		if err1 != nil {
			log.Print(err1)
		}

		callback(&hotelProviderContent)
	}
}
