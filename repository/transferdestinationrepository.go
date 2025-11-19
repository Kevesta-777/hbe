package repository

import (
	"strings"
)

type TransferDestination struct {
	Id       string `json:"id" gorm:"column:id"`
	Name     string `json:"name" gorm:"column:name"`
	Type     string `json:"type" gorm:"column:type"`
	Code     string `json:"code" gorm:"column:code"`
	TypeCode string `json:"typeCode" gorm:"column:type_code"`
	GeoCodes string `json:"geoCodes" gorm:"column:geo_codes"`
}

type TransferDestination2 struct {
	Type         string `json:"type" gorm:"column:type"`
	Code         string `json:"code" gorm:"column:code"`
	Code2        string `json:"code2" gorm:"column:code2"`
	TypeCode     string `json:"typeCode" gorm:"column:type_code"`
	Category     string `json:"category" gorm:"column:category"`
	Description1 string `json:"description1" gorm:"column:description1"`
	Description2 string `json:"description2" gorm:"column:description2"`
	Description3 string `json:"description3" gorm:"column:description3"`
	Description4 string `json:"description4" gorm:"column:description4"`
	Lat          string `json:"lat" gorm:"column:lat"`
	Lon          string `json:"lon" gorm:"column:lon"`
	Rank         string `json:"rank" gorm:"column:rank"`
}

func (m *TransferDestination) TableName() string {
	return "transfer_destinations"
}

type ITransferDestinationRepository interface {
	Search(query string) []*TransferDestination
	GetPickupLocations(query string, pickup *TransferDestination2) []*TransferDestination2
	GetDropoffLocations(query string, pickup *TransferDestination2) []*TransferDestination2
	GetTransferDestinationByGeoCode(geoCode string, typeCode string) *TransferDestination
	GetTransferResortByAirportCode(code string) *TransferDestination
	Save(transferDestination *TransferDestination) *TransferDestination
	UpdateCountries()
	UpdateIndexes()
}

type TransferDestinationRepository struct {
	BaseRepository
}

func NewTransferDestinationRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *TransferDestinationRepository {

	rep := &TransferDestinationRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *TransferDestinationRepository) Search(query string) []*TransferDestination {

	ormDb := m.GetConnection()

	var destinations []*TransferDestination

	ormDb.Raw(`select * from transfer_destinations where type_code = 'IATA' and LOWER(name) like ?`,
		"%"+strings.ToLower(query)+"%").Find(&destinations)

	return destinations
}

func (m *TransferDestinationRepository) GetTransferDestinationByGeoCode(geoCode string, typeCode string) *TransferDestination {

	ormDb := m.GetConnection()

	var destination TransferDestination

	if ormDb.Where(`type_code = ? and geo_codes = ?`, typeCode, geoCode).First(&destination).RecordNotFound() {
		return nil
	}

	return &destination
}

func (m *TransferDestinationRepository) GetTransferResortByAirportCode(code string) *TransferDestination {

	ormDb := m.GetConnection()

	var destination TransferDestination

	if ormDb.Where(`name in (select name from transfer_destinations where code= ? and type='Airport') and type = 'Resort'`, code).First(&destination).RecordNotFound() {
		return nil
	}

	return &destination
}

func (m *TransferDestinationRepository) GetPickupLocations(query string, pickup *TransferDestination2) []*TransferDestination2 {

	ormDb := m.GetConnection()

	var destinations []*TransferDestination2

	if pickup == nil {
		ormDb.Raw(`select 
						category, type, code, type_code, description1, description2, description3, description4, lat, lon, rank
					from
					(
					select 'Airport' as category, CASE WHEN type_code = 'IATA' then 'air' else 'prt' end as type, a.code, a.type_code, a.name as description1, '' as description2, '' as description3, '' as description4, null as lat, null as lon, ts_rank_cd(search_tsv, q, 32)+1.0 as rank
					FROM 
						to_tsquery(
							'english', 
							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
						) AS q, 
						transfer_destinations a
					WHERE type='Airport' and type_code in ('IATA', 'PRT') and search_tsv @@ q
					union
					select 'Resort' as category, 'htl' as type, cast(a."EANHotelID" as varchar(50)) as code, 'GEO' as type_code, a."Name" as description1, a."Address1" as description2, a."Address2" as description3, a."City" as description4, "Latitude" as lat, "Longitude" as lon, ts_rank_cd(search_tsv, q, 32) as rank
					FROM 
						to_tsquery(
							'english', 
							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
						) AS q, 
						activepropertylist a
					WHERE search_tsv @@ q
					) q
					order by rank desc limit 10`, query, query).Find(&destinations)
	} else if pickup.Type == "htl" {
		ormDb.Raw(`select  category, type, code, type_code, description1, description2, lat, lon, rank
					from
					(
					select 'Airport' as category, 'air' as type, a.code, a.type_code, a.name as description1, '' as description2, null as lat, null as lon, ts_rank_cd(search_tsv, q, 32) as rank
					FROM 
						to_tsquery(
							'english', 
							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
						) AS q, 
						transfer_destinations a
					WHERE type='Airport' and type_code = 'IATA' and search_tsv @@ q
					union
					select 'Airport' as category, 'prt' as type, a.code, a.type_code, a.name as description1, '' as description2, null as lat, null as lon, ts_rank_cd(search_tsv, q, 32) as rank
					FROM 
						to_tsquery(
							'english', 
							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
						) AS q, 
						transfer_destinations a
					WHERE type='Airport' and type_code = 'PRT' and search_tsv @@ q
					) q
					order by rank desc limit 10`, query, query).Find(&destinations)
	} else if pickup.Type == "air" {
		ormDb.Raw(`select category, type, code, type_code, description1, description2, lat, lon, rank
					from
					(
					select 'Resort' as category, 'htl' as type, cast(a."EANHotelID" as varchar(50)) as code, 'GEO' as type_code, a."Name" as description1, a."Address1" as description2, "Latitude" as lat, "Longitude" as lon, ts_rank_cd(a.search_tsv, q, 32) as rank
					FROM 
						to_tsquery(
							'english', 
							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
						) AS q, 
						activepropertylist a,
						transfer_destinations td 
					WHERE td.code = ? and (td.country_code is null or a."Country" = td.country_code)  and a.search_tsv @@ q
					union
					select 'Airport' as category, 'prt' as type, a.code, a.type_code, a.name as description1, '' as description2, null as lat, null as lon, ts_rank_cd(search_tsv, q, 32)+1.0 as rank
					FROM 
						to_tsquery(
							'english', 
							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
						) AS q, 
						transfer_destinations a
					WHERE type='Airport' and type_code = 'PRT' and search_tsv @@ q
					) q
					order by rank desc limit 10`, query, pickup.Code, query).Find(&destinations)
	} else if pickup.Type == "prt" {
		ormDb.Raw(`select category, type, code, type_code, description1, description2, lat, lon, rank
					from
					(
					select 'Resort' as category, 'htl' as type, cast(a."EANHotelID" as varchar(50)) as code, 'GEO' as type_code, a."Name" as description1, a."Address1" as description2, "Latitude" as lat, "Longitude" as lon, ts_rank_cd(a.search_tsv, q, 32) as rank
					FROM 
						to_tsquery(
							'english', 
							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
						) AS q, 
						activepropertylist a,
						transfer_destinations td 
					WHERE td.code = ? and (td.country_code is null or a."Country" = td.country_code)  and a.search_tsv @@ q
					union
					select 'Airport' as category, 'air' as type, a.code, a.type_code, a.name as description1, '' as description2, null as lat, null as lon, ts_rank_cd(search_tsv, q, 32)+1.0 as rank
					FROM 
						to_tsquery(
							'english', 
							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
						) AS q, 
						transfer_destinations a
					WHERE type='Airport' and type_code = 'IATA' and search_tsv @@ q
					) q
					order by rank desc limit 10`, query, pickup.Code, query).Find(&destinations)
	}

	return destinations
}

func (m *TransferDestinationRepository) GetDropoffLocations(query string, pickup *TransferDestination2) []*TransferDestination2 {

	ormDb := m.GetConnection()

	var destinations []*TransferDestination2

	if pickup == nil {
		ormDb.Raw(`select 
						category, type, code, type_code, description1, description2, description3, description4, lat, lon, rank
					from
					(
					select 'Resort' as category, CASE WHEN type_code = 'AIR' then 'air' else 'prt' end as type, a.code, a.type_code, a.name as description1, '' as description2, '' as description3, '' as description4, null as lat, null as lon, ts_rank_cd(search_tsv, q, 32)+1.0 as rank
					FROM 
						to_tsquery(
							'english', 
							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
						) AS q, 
						transfer_destinations a
					WHERE type='Resort' and type_code in ('AIR', 'PRT') and search_tsv @@ q
					union
					select 'Resort' as category, 'htl' as type, cast(a."EANHotelID" as varchar(50)) as code, 'GEO' as type_code, a."Name" as description1, a."Address1" as description2, a."Address2" as description3, a."City" as description4, "Latitude" as lat, "Longitude" as lon, ts_rank_cd(search_tsv, q, 32) as rank
					FROM 
						to_tsquery(
							'english', 
							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
						) AS q, 
						activepropertylist a
					WHERE search_tsv @@ q
					) q
					order by rank desc limit 10`, query, query).Find(&destinations)
	} else if pickup.Type == "htl" {
		ormDb.Raw(`select  category, type, code, type_code, description1, description2, lat, lon, rank
					from
					(
					select 'Airport' as category, 'air' as type, a.code, a.type_code, a.name as description1, '' as description2, null as lat, null as lon, ts_rank_cd(search_tsv, q, 32) as rank
					FROM 
						to_tsquery(
							'english', 
							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
						) AS q, 
						transfer_destinations a
					WHERE type='Airport' and type_code = 'IATA' and search_tsv @@ q
					union
					select 'Airport' as category, 'prt' as type, a.code, a.type_code, a.name as description1, '' as description2, null as lat, null as lon, ts_rank_cd(search_tsv, q, 32) as rank
					FROM 
						to_tsquery(
							'english', 
							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
						) AS q, 
						transfer_destinations a
					WHERE type='Airport' and type_code = 'PRT' and search_tsv @@ q
					) q
					order by rank desc limit 10`, query, query).Find(&destinations)
	} else if pickup.Type == "air" {
		ormDb.Raw(`select category, type, code, type_code, description1, description2, lat, lon, rank
					from
					(
					select 'Resort' as category, 'htl' as type, cast(a."EANHotelID" as varchar(50)) as code, 'GEO' as type_code, a."Name" as description1, a."Address1" as description2, "Latitude" as lat, "Longitude" as lon, ts_rank_cd(a.search_tsv, q, 32) as rank
					FROM 
						to_tsquery(
							'english', 
							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
						) AS q, 
						activepropertylist a,
						transfer_destinations td 
					WHERE td.code = ? and (td.country_code is null or a."Country" = td.country_code)  and a.search_tsv @@ q
					union
					select 'Resort' as category, 'prt' as type, a.code, a.type_code, a.name as description1, '' as description2, null as lat, null as lon, ts_rank_cd(search_tsv, q, 32)+1.0 as rank
					FROM 
						to_tsquery(
							'english', 
							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
						) AS q, 
						transfer_destinations a
					WHERE type='Resort' and type_code = 'PRT' and search_tsv @@ q
					) q
					order by rank desc limit 10`, query, pickup.Code, query).Find(&destinations)
	} else if pickup.Type == "prt" {
		ormDb.Raw(`select category, type, code, code2, type_code, description1, description2, lat, lon, rank
					from
					(
					select 'Resort' as category, 'htl' as type, cast(a."EANHotelID" as varchar(50)) as code, '' as code2, 'GEO' as type_code, a."Name" as description1, a."Address1" as description2, "Latitude" as lat, "Longitude" as lon, ts_rank_cd(a.search_tsv, q, 32) as rank
					FROM 
						to_tsquery(
							'english', 
							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
						) AS q, 
						activepropertylist a,
						transfer_destinations td 
					WHERE td.code = ? and (td.country_code is null or a."Country" = td.country_code)  and a.search_tsv @@ q
					union
					select 'Resort' as category, 'air' as type, a.geo_codes as code, a.code as code2, a.type_code, a.name as description1, '' as description2, null as lat, null as lon, ts_rank_cd(search_tsv, q, 32)+1.0 as rank
					FROM 
						to_tsquery(
							'english', 
							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
						) AS q, 
						transfer_destinations a
					WHERE type='Resort' and type_code = 'AIR' and search_tsv @@ q
					) q
					order by rank desc limit 10`, query, pickup.Code, query).Find(&destinations)
	}

	return destinations
}

func (m *TransferDestinationRepository) Save(destination *TransferDestination) *TransferDestination {

	ormDb := m.GetConnection()
	var temp TransferDestination
	ormDb.Where(&TransferDestination{
		Name:     destination.Name,
		Type:     destination.Type,
		Code:     destination.Code,
		TypeCode: destination.TypeCode,
	}).Assign(destination).FirstOrCreate(&temp)
	return &temp
}

func (m *TransferDestinationRepository) UpdateCountries() {
	ormDb := m.GetConnection()
	ormDb.Exec(`update transfer_destinations
	set
	 country_code = acl."CountryCode"
	from airportcoordinateslist acl
	where transfer_destinations.code = acl."AirportCode" and transfer_destinations.type_code = 'IATA'`)
}

func (m *TransferDestinationRepository) UpdateIndexes() {
	ormDb := m.GetConnection()
	ormDb.Exec(`update transfer_destinations set search_tsv = to_tsvector(name || ' ' || code)`)
}
