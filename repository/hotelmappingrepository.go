package repository

import (
	"fmt"
	"strconv"

	. "github.com/ahmetb/go-linq"
)

type HotelMapping_clarifi struct {
	SystemHotelId int64   `gorm:"column:ClarifiId"`
	SupplierId    string  `gorm:"column:SupplierId"`
	ProviderId    int     `gorm:"column:ProviderId"`
	IsEnabled     bool    `gorm:"column:IsEnabled"`
	StarRating    float32 `gorm:"column:StarRating"`
}

func (m *HotelMapping_clarifi) TableName() string {
	return "clarifi_propertymapping"
}

func (m *HotelMapping_clarifi) SetEnable() {
}

type HotelMappingPrimary_clarifi struct {
	HotelMapping_clarifi

	PrimarySupplierId string `gorm:"column:primary_supplier_id"`
}

type HotelRegionMapping struct {
	RegionId int64 `gorm:"column:RegionID"`
	HotelId  int   `gorm:"column:EANHotelID"`
}

func (m *HotelRegionMapping) TableName() string {
	return "regioneanhotelidmapping"
}

type IHotelMappingRepository interface {
	ListHotelMappingByProviderAndSupplier(providerId int, supplierIds []string) []*HotelMapping
	ListHotelMappingByProviderAndEanHotelId(providerId int, eanHotelId int) []*HotelMapping
	ListHotelMappingByProviderAndEanHotelId_EnabledOnly(providerId int, eanHotelId int) []*HotelMapping
	ListHotelMappingByClarifiAndProviderAndSupplier(clarifiId int64, providerId int, supplierIds []string) []*HotelMapping
	ListHotelMappingByProviderAndHotelId(providerId int, hotelIds []int64) []*HotelMapping
	ListHotelIdBySystemId(systemIds []int64) ([]int, map[int]int64)
	ListProviderHotelMapping(providerId int) []*HotelMapping
	ListProviderHotelMappingSpecificHotelIds(providerId int, hotelIds []string) []*HotelMapping
	ListMissingMapping(providerId int, missingProviderId int) []*HotelMapping
	CreateMappingRecordUsingBase(
		clarifiId int64,
		baseProviderId int,
		baseSupplierId string,
		providerIdToCreate int,
		supplierIdToCreate string,
	) *HotelMapping
	SaveHotelRegionMapping(mapping *HotelRegionMapping) *HotelRegionMapping
	ListMissingEans() []int
	ListHotelMappingByProviderAndPrimaryProviderId(providerId int, primaryProviderId int, primaryProviderHotelIds []string) []*HotelMapping
	ListHotelMappingByProviderAndPrimaryProviderIdWithPrimarySupplierId(
		providerId int,
		primaryProviderId int,
		primaryProviderHotelIds []string,
	) []*HotelMappingPrimary
}

type HotelMappingRepository struct {
	BaseRepository
}

func NewHotelMappingRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *HotelMappingRepository {

	rep := &HotelMappingRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *HotelMappingRepository) ListHotelMappingByProviderAndSupplier(providerId int, supplierIds []string) []*HotelMapping {

	ormDb := m.GetConnection()
	//defer ormDb.Close()

	var hotelMappings []*HotelMapping

	ormDb.Where(
		"\"ProviderId\"=? and \"SupplierId\" in (?)",
		providerId,
		supplierIds,
	).Find(&hotelMappings)

	return hotelMappings
}

func (m *HotelMappingRepository) ListHotelMappingByProviderAndEanHotelId(providerId int, eanHotelId int) []*HotelMapping {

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

func (m *HotelMappingRepository) ListHotelMappingByProviderAndEanHotelId_EnabledOnly(providerId int, eanHotelId int) []*HotelMapping {

	allHotelMappings := m.ListHotelMappingByProviderAndEanHotelId(providerId, eanHotelId)

	var hotelMappings []*HotelMapping

	From(allHotelMappings).Where(func(arg1 interface{}) bool {
		return arg1.(*HotelMapping).IsEnabled
	}).ToSlice(&hotelMappings)

	return hotelMappings
}

func (m *HotelMappingRepository) ListHotelMappingByClarifiAndProviderAndSupplier(clarifiId int64, providerId int, supplierIds []string) []*HotelMapping {

	ormDb := m.GetConnection()
	//defer ormDb.Close()

	var hotelMappings []*HotelMapping

	ormDb.Where(
		`"ClarifiId"=? and "ProviderId"=? and "SupplierId" in (?)`,
		clarifiId,
		providerId,
		supplierIds,
	).Find(&hotelMappings)

	return hotelMappings
}

func (m *HotelMappingRepository) ListHotelMappingByProviderAndHotelId(providerId int, systemIds []int64) []*HotelMapping {

	ormDb := m.GetConnection()
	//defer ormDb.Close()

	var hotelMappings []*HotelMapping

	ormDb.Where(
		"\"ProviderId\"=? and \"ClarifiId\" in (?)",
		providerId,
		systemIds,
	).Find(&hotelMappings)

	return hotelMappings
}

func (m *HotelMappingRepository) ListHotelIdBySystemId(systemIds []int64) ([]int, map[int]int64) {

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

func (m *HotelMappingRepository) ListHotelMappingByProviderAndPrimaryProviderId(providerId int, primaryProviderId int, primaryProviderHotelIds []string) []*HotelMapping {

	ormDb := m.GetConnection()

	var hotelMappings []*HotelMapping

	errors := ormDb.Table(`clarifi_propertymapping as p`).
		Select(`p."ClarifiId", p."ProviderId", p."SupplierId", p."IsEnabled", p."StarRating"`).
		Joins(`join clarifi_propertymapping pr on p."ClarifiId" = pr."ClarifiId"`).
		Where(`p."ProviderId" = ? and p."IsEnabled" and pr."IsEnabled" and pr."ProviderId" = ? and pr."SupplierId" in (?)`, providerId, primaryProviderId, primaryProviderHotelIds).
		Find(&hotelMappings).GetErrors()

	if len(errors) > 0 {
		for _, err := range errors {
			fmt.Printf(err.Error())
		}
	}

	return hotelMappings
}

func (m *HotelMappingRepository) ListHotelMappingByProviderAndPrimaryProviderIdWithPrimarySupplierId(
	providerId int,
	primaryProviderId int,
	primaryProviderHotelIds []string,
) []*HotelMappingPrimary {

	ormDb := m.GetConnection()

	var hotelMappings []*HotelMappingPrimary

	ormDb.Raw(`
		select p."ClarifiId", p."ProviderId", p."SupplierId", p."IsEnabled", p."StarRating", pr."SupplierId" as primary_supplier_id
		from clarifi_propertymapping as p
			join clarifi_propertymapping pr on p."ClarifiId" = pr."ClarifiId"
		where p."ProviderId" = ? and p."IsEnabled" and pr."IsEnabled" and pr."ProviderId" = ? and pr."SupplierId" in (?)
		`, providerId, primaryProviderId, primaryProviderHotelIds).Find(&hotelMappings)

	return hotelMappings
}

func (m *HotelMappingRepository) ListProviderHotelMapping(providerId int) []*HotelMapping {

	ormDb := m.GetConnection()
	//defer ormDb.Close()

	var hotelMappings []*HotelMapping

	ormDb.Where(
		"\"ProviderId\"=?",
		providerId,
	).Find(&hotelMappings)

	return hotelMappings
}

func (m *HotelMappingRepository) ListProviderHotelMappingSpecificHotelIds(providerId int, hotelIds []string) []*HotelMapping {
	return []*HotelMapping{}
}

func (m *HotelMappingRepository) ListMissingMapping(providerId int, missingProviderId int) []*HotelMapping {

	ormDb := m.GetConnection()

	var hotelMappings []*HotelMapping

	errors := ormDb.Table("clarifi_propertymapping as p").
		Select(`p."ClarifiId", p."ProviderId", p."SupplierId", p."IsEnabled", p."StarRating"`).
		Joins(fmt.Sprintf(`left outer join clarifi_propertymapping ean on p."ClarifiId" = ean."ClarifiId" and ean."IsEnabled" and ean."ProviderId" = %d`, missingProviderId)).
		Where(`p."ProviderId" = ? and p."IsEnabled" and ean."ClarifiId" is null`, providerId).
		Find(&hotelMappings).GetErrors()

	if len(errors) > 0 {
		for _, err := range errors {
			fmt.Printf(err.Error())
		}
	}

	return hotelMappings
}

func (m *HotelMappingRepository) CreateMappingRecordUsingBase(
	clarifiId int64,
	baseProviderId int,
	baseSupplierId string,
	providerIdToCreate int,
	supplierIdToCreate string,
) *HotelMapping {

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

	hotelMappings := m.ListHotelMappingByClarifiAndProviderAndSupplier(clarifiId, providerIdToCreate, []string{supplierIdToCreate})

	if len(hotelMappings) > 0 {
		return hotelMappings[0]
	} else {
		return nil
	}
}

func (m *HotelMappingRepository) SaveHotelRegionMapping(mapping *HotelRegionMapping) *HotelRegionMapping {

	ormDb := m.GetConnection()

	var currentMapping HotelRegionMapping

	if ormDb.Where(`"RegionID"=? and "EANHotelID"=?`, mapping.RegionId, mapping.HotelId).First(&currentMapping).RecordNotFound() {
		ormDb.Save(mapping)
	}

	return mapping
}

func (m *HotelMappingRepository) ListMissingEans() []int {

	ormDb := m.GetConnection()

	rows, err := ormDb.Raw(`
		select "SupplierId"
		from clarifi_propertymapping as cpm
			left outer join activepropertylist as apl on cpm."SupplierId" = cast(apl."EANHotelID" as varchar(40))
			left outer join ean_allocation as ea on cpm."SupplierId" = cast(ea.eanhotelid as varchar(40))
		where cpm."ProviderId" = 1 and cpm."IsEnabled" and apl."EANHotelID" is null and ea.eanhotelid is null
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
