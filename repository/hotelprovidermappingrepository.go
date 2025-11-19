package repository

import (
	"roomres/utils"
	"time"
)

const (
	UNICA_ENABLED  int = 1
	UNICA_DISABLED int = 2
)

type HotelProviderMapping struct {
	Id                int64  `json:"id" gorm:"column:id"`
	MappingId         int64  `json:"mappingId" gorm:"column:mapping_id"`
	ProviderId        int    `json:"providerId" gorm:"column:provider_id"`
	ProviderHotelId   string `json:"providerHotelId" gorm:"column:provider_hotel_id"`
	RRProviderHotelId string `json:"rrProviderHotelId" gorm:"column:rr_provider_hotel_id"`

	HotelName            string  `json:"HotelName" gorm:"column:hotel_name"`
	HotelAddressLine1    string  `json:"HotelAddressLine1" gorm:"column:hotel_address_line1"`
	HotelAddressLine2    string  `json:"HotelAddressLine2" gorm:"column:hotel_address_line2"`
	HotelRating          float32 `json:"HotelRating" gorm:"column:hotel_rating"`
	HotelCountryCode     string  `json:"HotelCountryCode" gorm:"column:hotel_country_code"`
	HotelCity            string  `json:"HotelCity" gorm:"column:hotel_city"`
	HotelCityCode        string  `json:"HotelCityCode" gorm:"column:hotel_city_code"`
	HotelStateCode       string  `json:"HotelStateCode" gorm:"column:hotel_state_code"`
	HotelPostalCode      string  `json:"HotelPostalCode" gorm:"column:hotel_postal_code"`
	HotelDestinationCode string  `json:"HotelDestinationCode" gorm:"column:hotel_destination_code"`
	HotelLat             float64 `json:"HotelLat" gorm:"column:hotel_lat"`
	HotelLon             float64 `json:"HotelLon" gorm:"column:hotel_lon"`
	HotelContact         string  `json:"HotelContact" gorm:"column:hotel_contact"`

	Status           int            `json:"status" gorm:"column:status"`
	CreatedAt        utils.NullTime `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt        utils.NullTime `json:"updatedAt" gorm:"column:updated_at"`
	DetailsUpdatedAt utils.NullTime `json:"detailsUpdatedAt" gorm:"column:details_updated_at"`
}

func (m *HotelProviderMapping) TableName() string {

	return "hotelprovidermapping"
}

type HotelProviderMappingLight struct {
	Id                int64  `gorm:"primary_key;column:id"`
	MappingId         int64  `gorm:"column:mapping_id"`
	ProviderId        int    `gorm:"column:provider_id"`
	ProviderHotelId   string `gorm:"column:provider_hotel_id"`
	RRProviderHotelId string `gorm:"column:rr_provider_hotel_id"`

	Status    int            `gorm:"column:status"`
	CreatedAt utils.NullTime `gorm:"column:created_at"`
	UpdatedAt utils.NullTime `gorm:"column:updated_at"`
}

func (m *HotelProviderMappingLight) TableName() string {

	return "hotelprovidermapping"
}

type IHotelProviderMappingRepository interface {
	Save(data *HotelProviderMapping) error
	Get(mappingId int64, providerId int, providerHotelId string) *HotelProviderMapping

	SaveLight(data *HotelProviderMappingLight) error
	GetLight(mappingId int64, providerId int, providerHotelId string) *HotelProviderMappingLight

	Disable(mappingId int64, providerId int, providerHotelId string, updatedAt time.Time)

	ListDetailedUpdates(providerIds []int, limit int) []*HotelProviderMapping

	PopulateHotelProviderMappingTmp_Step1()
	PopulateHotelProviderMappingTmp_Step2_1()
	PopulateHotelProviderMappingTmp_Step2_2()
	PopulateHotelProviderMappingTmp_Step2_3()
	PopulateHotelProviderMappingTmp_Step3()
	PopulateHotelProviderMappingTmp_Step4()
	PopulateHotelProviderMappingTmp_Step5_1()
	PopulateHotelProviderMappingTmp_Step5_2()
	PopulateHotelProviderMappingTmp_Step6()

	UpdateMissingBookingProviderHotelIds()
}

type HotelProviderMappingRepository struct {
	BaseRepository
}

func NewHotelProviderMappingRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *HotelProviderMappingRepository {

	rep := &HotelProviderMappingRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *HotelProviderMappingRepository) Save(data *HotelProviderMapping) error {

	ormDb := m.GetConnection()

	var hotelProviderMapping = m.Get(data.MappingId, data.ProviderId, data.ProviderHotelId)

	if hotelProviderMapping != nil {
		data.Id = hotelProviderMapping.Id
		data.CreatedAt = hotelProviderMapping.CreatedAt
		ormDb.Save(data)
	} else {
		ormDb.Create(data)
	}

	//ormDb.Create(data)
	return nil
	/*var temp HotelProviderMapping
	return ormDb.Where(&HotelProviderMapping{
		MappingId:       data.MappingId,
		ProviderId:      data.ProviderId,
		ProviderHotelId: data.ProviderHotelId,
	}).Assign(data).FirstOrCreate(&temp).Error*/
}

func (m *HotelProviderMappingRepository) Get(mappingId int64, providerId int, providerHotelId string) *HotelProviderMapping {
	ormDb := m.GetConnection()

	var result HotelProviderMapping

	if ormDb.Where("mapping_id=? and provider_id=? and provider_hotel_id=?", mappingId, providerId, providerHotelId).First(&result).RecordNotFound() {
		return nil
	} else {
		return &result
	}
}

func (m *HotelProviderMappingRepository) SaveLight(data *HotelProviderMappingLight) error {

	ormDb := m.GetConnection()

	var hotelProviderMapping = m.GetLight(data.MappingId, data.ProviderId, data.ProviderHotelId)

	if hotelProviderMapping != nil {
		data.Id = hotelProviderMapping.Id
		data.CreatedAt = hotelProviderMapping.CreatedAt
		data.RRProviderHotelId = hotelProviderMapping.RRProviderHotelId

		ormDb.Save(data)
	} else {
		ormDb.Create(data)
	}

	//ormDb.Create(data)
	return nil
	/*var temp HotelProviderMapping
	return ormDb.Where(&HotelProviderMapping{
		MappingId:       data.MappingId,
		ProviderId:      data.ProviderId,
		ProviderHotelId: data.ProviderHotelId,
	}).Assign(data).FirstOrCreate(&temp).Error*/
}

func (m *HotelProviderMappingRepository) GetLight(mappingId int64, providerId int, providerHotelId string) *HotelProviderMappingLight {
	ormDb := m.GetConnection()

	var result HotelProviderMappingLight

	if ormDb.Where("mapping_id=? and provider_id=? and provider_hotel_id=?", mappingId, providerId, providerHotelId).First(&result).RecordNotFound() {
		return nil
	} else {
		return &result
	}
}

func (m *HotelProviderMappingRepository) ListDetailedUpdates(providerIds []int, limit int) []*HotelProviderMapping {

	ormDb := m.GetConnection()

	var mappings []*HotelProviderMapping

	ormDb.Raw(`
		select m1.*
		from hotelprovidermapping m1
			join (
				select mapping_id, provider_id, max(details_updated_at) as max_details_updated_at
				from hotelprovidermapping
				where provider_id in (?) and status in (?)
				group by mapping_id, provider_id
			) m2 on m1.mapping_id = m2.mapping_id and m1.provider_id = m2.provider_id
		where m2.max_details_updated_at is null or m1.updated_at > m2.max_details_updated_at
		limit ?
	`, providerIds, []int{UNICA_ENABLED}, limit).Find(&mappings)

	/*for _, mapping := range mappings {
		fmt.Println(mapping)
	}*/

	//log.Fatal("qq")

	return mappings
}

func (m *HotelProviderMappingRepository) Disable(mappingId int64, providerId int, providerHotelId string, updatedAt time.Time) {

	ormDb := m.GetConnection()

	ormDb.Exec(`
		update hotelprovidermapping 
		set
			status = ?,
			updated_at = ?
		where mapping_id = ? and provider_id = ? and provider_hotel_id = ?
		`, UNICA_DISABLED, updatedAt, mappingId, providerId, providerHotelId)

}
