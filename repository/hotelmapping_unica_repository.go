package repository

import (
	"fmt"
	"strconv"

	. "github.com/ahmetb/go-linq"
)

type HotelMapping struct {

	//Id int `gorm:"primary_key;column:id"`

	SystemHotelId int64   `gorm:"column:mapping_id"`
	SupplierId    string  `gorm:"column:rr_provider_hotel_id"`
	ProviderId    int     `gorm:"column:provider_id"`
	IsEnabled     bool    `gorm:"column:is_enabled"`
	Status        int     `gorm:"column:status"`
	StarRating    float32 `gorm:"column:hotel_rating"`
}

func (m *HotelMapping) TableName() string {
	return "hotelprovidermapping"
}

func (m *HotelMapping) SetEnable() {
	m.IsEnabled = m.Status == 1
}

type HotelMappingPrimary struct {
	HotelMapping

	PrimarySupplierId string `gorm:"column:primary_supplier_id"`
}

type HotelMappingUnicaRepository struct {
	BaseRepository
}

func NewHotelMappingUnicaRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *HotelMappingUnicaRepository {

	rep := &HotelMappingUnicaRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *HotelMappingUnicaRepository) SetEnable(hotelMappings []*HotelMapping) []*HotelMapping {

	for _, mapping := range hotelMappings {
		mapping.SetEnable()
	}

	return hotelMappings
}

func (m *HotelMappingUnicaRepository) SetEnableHotelMappingPrimary(hotelMappings []*HotelMappingPrimary) []*HotelMappingPrimary {

	for _, mapping := range hotelMappings {
		mapping.SetEnable()
	}

	return hotelMappings
}

func (m *HotelMappingUnicaRepository) ListHotelMappingByProviderAndSupplier(providerId int, supplierIds []string) []*HotelMapping {

	ormDb := m.GetConnection()
	//defer ormDb.Close()

	var hotelMappings []*HotelMapping

	ormDb.Where(
		"provider_id = ? and rr_provider_hotel_id in (?)",
		providerId,
		supplierIds,
	).Find(&hotelMappings)

	m.SetEnable(hotelMappings)

	return hotelMappings
}

func (m *HotelMappingUnicaRepository) ListHotelMappingByProviderAndEanHotelId(providerId int, eanHotelId int) []*HotelMapping {

	eanHotelMappings := m.ListHotelMappingByProviderAndSupplier(1, []string{strconv.Itoa(eanHotelId)})

	if len(eanHotelMappings) == 0 {
		return eanHotelMappings
	}

	var systemHotelIds []int64

	From(eanHotelMappings).Select(func(arg1 interface{}) interface{} {
		return arg1.(*HotelMapping).SystemHotelId
	}).ToSlice(&systemHotelIds)

	hotelMappings := m.ListHotelMappingByProviderAndHotelId(providerId, systemHotelIds)

	return hotelMappings
}

func (m *HotelMappingUnicaRepository) ListHotelMappingByProviderAndEanHotelId_EnabledOnly(providerId int, eanHotelId int) []*HotelMapping {

	allHotelMappings := m.ListHotelMappingByProviderAndEanHotelId(providerId, eanHotelId)

	var hotelMappings []*HotelMapping

	From(allHotelMappings).Where(func(arg1 interface{}) bool {
		return arg1.(*HotelMapping).IsEnabled
	}).ToSlice(&hotelMappings)

	return hotelMappings
}

func (m *HotelMappingUnicaRepository) ListHotelMappingByClarifiAndProviderAndSupplier(clarifiId int64, providerId int, supplierIds []string) []*HotelMapping {

	ormDb := m.GetConnection()
	//defer ormDb.Close()

	var hotelMappings []*HotelMapping

	ormDb.Where(
		`mapping_id = ? and provider_id = ? and rr_provider_hotel_id in (?)`,
		clarifiId,
		providerId,
		supplierIds,
	).Find(&hotelMappings)

	m.SetEnable(hotelMappings)

	return hotelMappings
}

func (m *HotelMappingUnicaRepository) ListHotelMappingByProviderAndHotelId(providerId int, systemIds []int64) []*HotelMapping {

	ormDb := m.GetConnection()
	//defer ormDb.Close()

	var hotelMappings []*HotelMapping

	ormDb.Where(
		"provider_id = ? and mapping_id in (?)",
		providerId,
		systemIds,
	).Find(&hotelMappings)

	m.SetEnable(hotelMappings)

	return hotelMappings
}

func (m *HotelMappingUnicaRepository) ListHotelIdBySystemId(systemIds []int64) ([]int, map[int]int64) {

	mappings := m.ListHotelMappingByProviderAndHotelId(1, systemIds)

	hotelIds := []int{}
	hotelIdsIndex := map[int]int64{}

	for _, mapping := range mappings {

		hotelId, err := strconv.Atoi(mapping.SupplierId)

		if err != nil {
			continue
		}

		hotelIds = append(hotelIds, hotelId)
		hotelIdsIndex[hotelId] = mapping.SystemHotelId
	}

	return hotelIds, hotelIdsIndex
}

func (m *HotelMappingUnicaRepository) ListHotelMappingByProviderAndPrimaryProviderId(providerId int, primaryProviderId int, primaryProviderHotelIds []string) []*HotelMapping {

	ormDb := m.GetConnection()

	var hotelMappings []*HotelMapping

	errors := ormDb.Table(`hotelprovidermapping as p`).
		Select(`p.mapping_id, p.provider_id, p.rr_provider_hotel_id, p.status, p.hotel_rating`).
		Joins(`join hotelprovidermapping pr on p.mapping_id = pr.mapping_id`).
		Where(`p.provider_id = ? and p.status = 1 and pr.status = 1 and pr.provider_id = ? and pr.rr_provider_hotel_id in (?)`, providerId, primaryProviderId, primaryProviderHotelIds).
		Find(&hotelMappings).GetErrors()

	if len(errors) > 0 {
		for _, err := range errors {
			fmt.Printf(err.Error())
		}
	}

	m.SetEnable(hotelMappings)

	return hotelMappings
}

func (m *HotelMappingUnicaRepository) ListHotelMappingByProviderAndPrimaryProviderIdWithPrimarySupplierId(
	providerId int,
	primaryProviderId int,
	primaryProviderHotelIds []string,
) []*HotelMappingPrimary {

	ormDb := m.GetConnection()

	var hotelMappings []*HotelMappingPrimary

	ormDb.Raw(`
		select p.mapping_id, p.provider_id, p.rr_provider_hotel_id, p.status, p.hotel_rating, pr.rr_provider_hotel_id as primary_supplier_id
		from hotelprovidermapping as p
			join hotelprovidermapping pr on p.mapping_id = pr.mapping_id
		where p.provider_id = ? and p.status = 1 and pr.status = 1 and pr.provider_id = ? and pr.rr_provider_hotel_id in (?)
		`, providerId, primaryProviderId, primaryProviderHotelIds).Find(&hotelMappings)

	m.SetEnableHotelMappingPrimary(hotelMappings)

	return hotelMappings
}

func (m *HotelMappingUnicaRepository) ListProviderHotelMapping(providerId int) []*HotelMapping {

	ormDb := m.GetConnection()
	//defer ormDb.Close()

	var hotelMappings []*HotelMapping

	ormDb.Where(
		"provider_id = ?",
		providerId,
	).Find(&hotelMappings)

	m.SetEnable(hotelMappings)

	return hotelMappings
}

func (m *HotelMappingUnicaRepository) ListProviderHotelMappingSpecificHotelIds(providerId int, hotelIds []string) []*HotelMapping {

	ormDb := m.GetConnection()
	//defer ormDb.Close()

	var hotelMappings []*HotelMapping

	ormDb.Raw(
		`
			select p.*
			from hotelprovidermapping as p
				join hotelprovidermapping pr on p.mapping_id = pr.mapping_id
			where p.provider_id = ? and pr.provider_id = 1 and pr.provider_hotel_id in (?)`,
		providerId, hotelIds,
	).Find(&hotelMappings)

	m.SetEnable(hotelMappings)

	return hotelMappings
}

func (m *HotelMappingUnicaRepository) ListMissingMapping(providerId int, missingProviderId int) []*HotelMapping {

	ormDb := m.GetConnection()

	var hotelMappings []*HotelMapping

	errors := ormDb.Table("hotelprovidermapping as p").
		Select(`p.mapping_id, p.provider_id, p.rr_provider_hotel_id, p.status, p.hotel_rating`).
		Joins(fmt.Sprintf(`left outer join hotelprovidermapping ean on p.mapping_id = ean.mapping_id and ean.status = 1 and ean.provider_id = %d`, missingProviderId)).
		Where(`p.provider_id = ? and p.status = 1 and ean.mapping_id is null`, providerId).
		Find(&hotelMappings).GetErrors()

	if len(errors) > 0 {
		for _, err := range errors {
			fmt.Printf(err.Error())
		}
	}

	m.SetEnable(hotelMappings)

	return hotelMappings
}

func (m *HotelMappingUnicaRepository) CreateMappingRecordUsingBase(
	clarifiId int64,
	baseProviderId int,
	baseSupplierId string,
	providerIdToCreate int,
	supplierIdToCreate string,
) *HotelMapping {

	/*
		ormDb := m.GetConnection()

		ormDb.Exec(`
			insert into clarifi_propertymapping
			SELECT "ClarifiId", ?, ?, "HotelName", "Address1",
			       "Address2", "CityName", "StateCode", "CountryCode", "ZipCode",
			       "Latitude", "Longitude", "StarRating", "PhoneNumber", "FaxNumber",
			       "Website", "MondayCheckIn", "TuesdayCheckIn", "WednesdayCheckIn",
			       "ThursdayCheckIn", "FridayCheckIn", "SaturdayCheckIn", "SundayCheckIn",
			       "MondayCheckOut", "TuesdayCheckOut", "WednesdayCheckOut", "ThursdayCheckOut",
			       "FridayCheckOut", "SaturdayCheckOut", "SundayCheckOut", "AddedDate",
			       "ModifiedDate", "IsEnabled", "LanguageCode", "DestinationCode",
			       "TimeStamp"
			FROM clarifi_propertymapping
			where "ClarifiId" = ? and "ProviderId" = ? and "SupplierId" = ? and
				not exists(
					select *
					from clarifi_propertymapping
					where "ClarifiId" = ? and "ProviderId" = ? and "SupplierId" = ?
				)
		`, supplierIdToCreate, providerIdToCreate,
			clarifiId, baseProviderId, baseSupplierId,
			clarifiId, supplierIdToCreate, providerIdToCreate)
	*/

	hotelMappings := m.ListHotelMappingByClarifiAndProviderAndSupplier(clarifiId, providerIdToCreate, []string{supplierIdToCreate})

	if len(hotelMappings) > 0 {
		return hotelMappings[0]
	} else {
		return nil
	}
}

func (m *HotelMappingUnicaRepository) SaveHotelRegionMapping(mapping *HotelRegionMapping) *HotelRegionMapping {

	ormDb := m.GetConnection()

	var currentMapping HotelRegionMapping

	if ormDb.Where(`"RegionID"=? and "EANHotelID"=?`, mapping.RegionId, mapping.HotelId).First(&currentMapping).RecordNotFound() {
		ormDb.Save(mapping)
	}

	return mapping
}

func (m *HotelMappingUnicaRepository) ListMissingEans() []int {

	ormDb := m.GetConnection()

	rows, err := ormDb.Raw(`
		select rr_provider_hotel_id
		from hotelprovidermapping as cpm
			left outer join activepropertylist as apl on cpm.rr_provider_hotel_id = cast(apl."EANHotelID" as varchar(40))
			left outer join ean_allocation as ea on cpm.rr_provider_hotel_id = cast(ea.eanhotelid as varchar(40))
		where cpm.provider_id = 1 and cpm.status = 1 and apl."EANHotelID" is null and ea.eanhotelid is null
	`).Rows()

	if err != nil {
		panic(err)
	}

	defer rows.Close()

	var missingEans []int

	for rows.Next() {

		var supplierId string

		rows.Scan(&supplierId)

		ean, err_ean := strconv.Atoi(supplierId)

		if err_ean == nil {

			missingEans = append(missingEans, ean)
		}
	}

	return missingEans
}
