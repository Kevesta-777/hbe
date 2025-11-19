package repository

import (
	"encoding/json"
	"encoding/xml"
	"log"

	//"github.com/jinzhu/gorm"
)

type ProviderHotelContent struct {
	Id                       int              `gorm:"primary_key;column:id"`
	ProviderId               int              `gorm:"column:providerid"`
	ProviderHotelId          string           `gorm:"column:providerhotelid"`
	LanguageCode             string           `gorm:"column:languagecode"`
	HotelRemark              string           `gorm:"column:hotelremark"`
	HotelContentObjectJson   string           `gorm:"column:hotelcontentobject"`
	HotelRoomTypesObjectJson string           `gorm:"column:hotelroomtypesobject"`
	HotelContentObject       *HotelContent    `gorm:"-"`
	HotelRoomTypesObject     []*HotelRoomType `gorm:"-"`
}

func (m *ProviderHotelContent) TableName() string {
	return "providerhotelcontent"
}

type HotelFeed struct {
	XMLName xml.Name `xml:"Hotel_feed"`

	HotelContentItems []*HotelContent `xml:"hotels>hotel"`
}

type HotelContent struct {
	HotelId                    string                           `xml:"hotel_id"`
	Remark                     string                           `xml:"remark"`
	ChildAndExtraBeddingPolicy *HotelChildAndExtraBeddingPolicy `xml:"child_and_extra_bed_policy"`
}

type HotelChildAndExtraBeddingPolicy struct {
	InfantAge        string `xml:"infant_age"`
	ChildrenAgeFrom  string `xml:"children_age_from"`
	ChildrenAgeTo    string `xml:"children_age_to"`
	ChildrenStayFree string `xml:"children_stay_free"`
	MinGuestAge      string `xml:"min_guest_age"`
}

type HotelRoomTypeFeed struct {
	XMLName xml.Name `xml:"Roomtype_feed"`

	RoomTypes []*HotelRoomType `xml:"roomtypes>roomtype"`
}

type HotelRoomType struct {
	HotelId     string `xml:"hotel_id"`
	RoomTypeId  string `xml:"hotel_room_type_id"`
	MaxPax      string `xml:"max_occupancy_per_room"`
	NoOfRooms   string `xml:"no_of_room"`
	SizeOfRooms string `xml:"size_of_room"`
	ExtraBeds   string `xml:"max_extrabeds"`
	MaxInfants  string `xml:"max_infant_in_room"`
	MaxChildren string `xml:"max_children_in_room"`
}

type IProviderHotelContentRepository interface {
	Get(id int) *ProviderHotelContent
	Save(providerHotelContent *ProviderHotelContent)
	GetHotelContentByProviderHotelLanguage(providerId int, providerHotelId string, languageCode string) *ProviderHotelContent
	GetHotelContentByProviderLanguageHotels(providerId int, languageCode string, providerHotelIds []string) []*ProviderHotelContent
}

type ProviderHotelContentRepository struct {
	BaseRepository
}

func NewProviderHotelContentRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ProviderHotelContentRepository {

	rep := &ProviderHotelContentRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ProviderHotelContentRepository) Encode(providerHotelContent *ProviderHotelContent) *ProviderHotelContent {

	b, err := json.Marshal(providerHotelContent.HotelContentObject)
	if err != nil {
		log.Print(err)
	} else {
		providerHotelContent.HotelContentObjectJson = string(b)
	}

	b, err = json.Marshal(providerHotelContent.HotelRoomTypesObject)
	if err != nil {
		log.Print(err)
	} else {
		providerHotelContent.HotelRoomTypesObjectJson = string(b)
	}

	return providerHotelContent
}

func (m *ProviderHotelContentRepository) Decode(providerHotelContent *ProviderHotelContent) *ProviderHotelContent {

	err := json.Unmarshal([]byte(providerHotelContent.HotelContentObjectJson), &providerHotelContent.HotelContentObject)
	if err != nil {
		log.Print(err)
	}

	err = json.Unmarshal([]byte(providerHotelContent.HotelRoomTypesObjectJson), &providerHotelContent.HotelRoomTypesObject)
	if err != nil {
		log.Print(err)
	}

	return providerHotelContent
}

func (m *ProviderHotelContentRepository) Get(id int) *ProviderHotelContent {

	ormDb := m.GetConnection()

	var providerHotelContent *ProviderHotelContent = &ProviderHotelContent{}

	notFound := ormDb.Where("Id=?", id).First(providerHotelContent).RecordNotFound()

	//defer ormDb.Close()

	if notFound {
		return nil
	} else {
		return m.Decode(providerHotelContent)
	}
}

func (m *ProviderHotelContentRepository) GetHotelContentByProviderHotelLanguage(
	providerId int,
	providerHotelId string,
	languageCode string) *ProviderHotelContent {

	ormDb := m.GetConnection()

	var providerHotelContent *ProviderHotelContent = &ProviderHotelContent{}

	notFound := ormDb.Where(
		"ProviderId=? and ProviderHotelId=? and LanguageCode=?",
		providerId,
		providerHotelId,
		languageCode).First(providerHotelContent).RecordNotFound()

	//defer ormDb.Close()

	if notFound {
		return nil
	} else {
		return m.Decode(providerHotelContent)
	}
}

func (m *ProviderHotelContentRepository) GetHotelContentByProviderLanguageHotels(
	providerId int,
	languageCode string,
	providerHotelIds []string) []*ProviderHotelContent {

	ormDb := m.GetConnection()
	//defer ormDb.Close()

	var providerHotelContentItems []*ProviderHotelContent

	ormDb.Where(
		"ProviderId=? and LanguageCode=? and ProviderHotelId in (?)",
		providerId,
		languageCode,
		providerHotelIds,
	).Find(&providerHotelContentItems)

	for _, contentItem := range providerHotelContentItems {
		m.Decode(contentItem)
	}

	return providerHotelContentItems
}

func (m *ProviderHotelContentRepository) Save(providerHotelContent *ProviderHotelContent) {

	m.Encode(providerHotelContent)

	ormDb := m.GetConnection()

	current := m.Get(providerHotelContent.Id)

	if current == nil {
		ormDb.Create(providerHotelContent)

		if ormDb.Error != nil {
			log.Print(ormDb.Error)
		}
	} else {
		ormDb.Save(providerHotelContent)

		if ormDb.Error != nil {
			log.Print(ormDb.Error)
		}
	}

	//defer ormDb.Close()
}
