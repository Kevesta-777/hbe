package repository

type AttractionDestination struct {
	Id          string `gorm:"column:id" json:"id"`
	Type        string `gorm:"column:type" json:"type"`
	Code        string `gorm:"column:code" json:"code"`
	Name        string `gorm:"column:name" json:"name"`
	CountryCode string `gorm:"column:country_code" json:"countryCode"`
	CountryName string `gorm:"column:country_name" json:"countryName"`
	GeoCodes    string `gorm:"column:geo_codes" json:"geoCodes"`
}

func (m *AttractionDestination) TableName() string {
	return "attr_destinations"
}

type IAttractionDestinationRepository interface {
	Search(query string) []*AttractionDestination
	SearchAll() []*AttractionDestination
	ListByNameAndCountryCode(name, countryCode string) []*AttractionDestination
	SearchByNameAndCountryCode(name, countryCode string) []*AttractionDestination
	Save(attractionDestination *AttractionDestination) *AttractionDestination
	UpdateIndexes()
}

type AttractionDestinationRepository struct {
	BaseRepository
}

func NewAttractionDestinationRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *AttractionDestinationRepository {

	rep := &AttractionDestinationRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *AttractionDestinationRepository) Search(query string) []*AttractionDestination {

	ormDb := m.GetConnection()

	var destinations []*AttractionDestination

	ormDb.Raw(`select a.code, a.type, a.name, a.country_name, a.country_code, ts_rank_cd(search_tsv, q, 32)+1.0 as rank
				FROM 
					to_tsquery(
						'english', 
						regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
					) AS q, 
					attr_destinations a
				WHERE search_tsv @@ q
				order by rank desc limit 10`,
		query).Find(&destinations)

	return destinations
}

func (m *AttractionDestinationRepository) SearchAll() []*AttractionDestination {

	ormDb := m.GetConnection()

	var destinations []*AttractionDestination

	ormDb.Where("type=?", "DESTINATION").Find(&destinations)

	return destinations
}

func (m *AttractionDestinationRepository) SearchByNameAndCountryCode(name, countryCode string) []*AttractionDestination {

	destinations := []*AttractionDestination{}

	if name == "" {
		return destinations
	}

	foundDestinations := m.Search(name)

	//fmt.Printf("found destinations ->> %v, %s", *foundDestinations[0], foundDestinations[0].CountryCode)

	for _, destination := range foundDestinations {

		if destination.CountryCode == countryCode {

			destinations = append(destinations, destination)
		}
	}

	return destinations
}

func (m *AttractionDestinationRepository) ListByNameAndCountryCode(name, countryCode string) []*AttractionDestination {

	ormDb := m.GetConnection()

	var destinations []*AttractionDestination

	ormDb.Where("country_code=? and name=?", countryCode, name).Find(&destinations)

	return destinations
}

// func (m *AttractionDestinationRepository) GetPickupLocations(query string, pickup *AttractionDestination2) []*AttractionDestination2 {

// 	ormDb := m.GetConnection()

// 	var destinations []*AttractionDestination2

// 	if pickup == nil {
// 		ormDb.Raw(`select
// 						category, type, code, type_code, description1, description2, description3, description4, lat, lon, rank
// 					from
// 					(
// 					select 'Airport' as category, CASE WHEN type_code = 'IATA' then 'air' else 'prt' end as type, a.code, a.type_code, a.name as description1, '' as description2, '' as description3, '' as description4, null as lat, null as lon, ts_rank_cd(search_tsv, q, 32)+1.0 as rank
// 					FROM
// 						to_tsquery(
// 							'english',
// 							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
// 						) AS q,
// 						attraction_destinations a
// 					WHERE type='Airport' and type_code in ('IATA', 'PRT') and search_tsv @@ q
// 					union
// 					select 'Resort' as category, 'htl' as type, cast(a."EANHotelID" as varchar(50)) as code, 'GEO' as type_code, a."Name" as description1, a."Address1" as description2, a."Address2" as description3, a."City" as description4, "Latitude" as lat, "Longitude" as lon, ts_rank_cd(search_tsv, q, 32) as rank
// 					FROM
// 						to_tsquery(
// 							'english',
// 							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
// 						) AS q,
// 						activepropertylist a
// 					WHERE search_tsv @@ q
// 					) q
// 					order by rank desc limit 10`, query, query).Find(&destinations)
// 	} else if pickup.Type == "htl" {
// 		ormDb.Raw(`select  category, type, code, type_code, description1, description2, lat, lon, rank
// 					from
// 					(
// 					select 'Airport' as category, 'air' as type, a.code, a.type_code, a.name as description1, '' as description2, null as lat, null as lon, ts_rank_cd(search_tsv, q, 32) as rank
// 					FROM
// 						to_tsquery(
// 							'english',
// 							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
// 						) AS q,
// 						attraction_destinations a
// 					WHERE type='Airport' and type_code = 'IATA' and search_tsv @@ q
// 					union
// 					select 'Airport' as category, 'prt' as type, a.code, a.type_code, a.name as description1, '' as description2, null as lat, null as lon, ts_rank_cd(search_tsv, q, 32) as rank
// 					FROM
// 						to_tsquery(
// 							'english',
// 							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
// 						) AS q,
// 						attraction_destinations a
// 					WHERE type='Airport' and type_code = 'PRT' and search_tsv @@ q
// 					) q
// 					order by rank desc limit 10`, query, query).Find(&destinations)
// 	} else if pickup.Type == "air" {
// 		ormDb.Raw(`select category, type, code, type_code, description1, description2, lat, lon, rank
// 					from
// 					(
// 					select 'Resort' as category, 'htl' as type, cast(a."EANHotelID" as varchar(50)) as code, 'GEO' as type_code, a."Name" as description1, a."Address1" as description2, "Latitude" as lat, "Longitude" as lon, ts_rank_cd(a.search_tsv, q, 32) as rank
// 					FROM
// 						to_tsquery(
// 							'english',
// 							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
// 						) AS q,
// 						activepropertylist a,
// 						attraction_destinations td
// 					WHERE td.code = ? and (td.country_code is null or a."Country" = td.country_code)  and a.search_tsv @@ q
// 					union
// 					select 'Airport' as category, 'prt' as type, a.code, a.type_code, a.name as description1, '' as description2, null as lat, null as lon, ts_rank_cd(search_tsv, q, 32)+1.0 as rank
// 					FROM
// 						to_tsquery(
// 							'english',
// 							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
// 						) AS q,
// 						attraction_destinations a
// 					WHERE type='Airport' and type_code = 'PRT' and search_tsv @@ q
// 					) q
// 					order by rank desc limit 10`, query, pickup.Code, query).Find(&destinations)
// 	} else if pickup.Type == "prt" {
// 		ormDb.Raw(`select category, type, code, type_code, description1, description2, lat, lon, rank
// 					from
// 					(
// 					select 'Resort' as category, 'htl' as type, cast(a."EANHotelID" as varchar(50)) as code, 'GEO' as type_code, a."Name" as description1, a."Address1" as description2, "Latitude" as lat, "Longitude" as lon, ts_rank_cd(a.search_tsv, q, 32) as rank
// 					FROM
// 						to_tsquery(
// 							'english',
// 							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
// 						) AS q,
// 						activepropertylist a,
// 						attraction_destinations td
// 					WHERE td.code = ? and (td.country_code is null or a."Country" = td.country_code)  and a.search_tsv @@ q
// 					union
// 					select 'Airport' as category, 'air' as type, a.code, a.type_code, a.name as description1, '' as description2, null as lat, null as lon, ts_rank_cd(search_tsv, q, 32)+1.0 as rank
// 					FROM
// 						to_tsquery(
// 							'english',
// 							regexp_replace(regexp_replace(trim(regexp_replace(regexp_replace(?, '\&+|\,+|\.+|\-+|\(+|\)+', ' ', 'g'), '\s+', ' ', 'g')), '\W+\s+', '', 'g'), '\s+', ':*&', 'g') || ':*'
// 						) AS q,
// 						attraction_destinations a
// 					WHERE type='Airport' and type_code = 'IATA' and search_tsv @@ q
// 					) q
// 					order by rank desc limit 10`, query, pickup.Code, query).Find(&destinations)
// 	}

// 	return destinations
// }

func (m *AttractionDestinationRepository) Save(destination *AttractionDestination) *AttractionDestination {

	ormDb := m.GetConnection()
	var temp AttractionDestination
	ormDb.Where(&AttractionDestination{
		Type: destination.Type,
		Code: destination.Code,
	}).Assign(destination).FirstOrCreate(&temp)
	return &temp
}

func (m *AttractionDestinationRepository) UpdateIndexes() {
	ormDb := m.GetConnection()
	ormDb.Exec(`update attr_destinations set search_tsv = to_tsvector(name || ' ' || code)`)
}
