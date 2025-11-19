package repository

import (
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	. "github.com/ahmetb/go-linq"
)

type Autocomplete struct {
	Id           int64  `gorm:"primary_key;column:ID"`
	RegionId     int64  `gorm:"column:RegionID"`
	HotelIdsList string `gorm:"column:EANHotelIDList"`

	State         string  `gorm:"column:State"`
	Country       string  `gorm:"column:Country"`
	City          string  `gorm:"column:City"`
	AirportCode   string  `gorm:"column:AirportCode"`
	Destination   string  `gorm:"column:Destination"`
	Latitude      float32 `gorm:"column:Latitude"`
	Longitude     float32 `gorm:"column:Longitude"`
	EanHotelCount int     `gorm:"column:EANHotelCount"`
	Type          string  `gorm:"column:Type"`
	AirportName   string  `gorm:"column:airport_name"`

	FreeTextIndexEnglish string `gorm:"column:English_tsv"`

	TimeStamp time.Time `gorm:"column:TimeStamp"`
}

func (m *Autocomplete) TableName() string {
	return "autocomplete"
}

type AutocompleteShort struct {
	Id       int64 `gorm:"primary_key;column:ID"`
	RegionId int64 `gorm:"column:RegionID"`

	State         string  `gorm:"column:State"`
	Country       string  `gorm:"column:Country"`
	City          string  `gorm:"column:City"`
	AirportCode   string  `gorm:"column:AirportCode"`
	Destination   string  `gorm:"column:Destination"`
	Latitude      float32 `gorm:"column:Latitude"`
	Longitude     float32 `gorm:"column:Longitude"`
	EanHotelCount int     `gorm:"column:EANHotelCount"`
	Type          string  `gorm:"column:Type"`
	AirportName   string  `gorm:"column:airport_name"`

	TimeStamp  time.Time `gorm:"column:TimeStamp"`
	RegionName string    `gorm:"column:RegionName"`
	RegionType string    `gorm:"column:RegionType"`
}

func (m *AutocompleteShort) TableName() string {
	return "autocomplete"
}

type AutocompleteHotelList struct {
	Id            int64  `gorm:"primary_key;column:ID"`
	RegionId      int64  `gorm:"column:RegionID"`
	HotelIdsList  string `gorm:"column:EANHotelIDList"`
	EanHotelCount int    `gorm:"column:EANHotelCount"`
}

func (m *AutocompleteHotelList) TableName() string {
	return "autocomplete_tmp_20200831"
}

func (m *Autocomplete) GetHotelIds() []string {

	var hotelIds []string

	From(strings.Split(m.HotelIdsList, ",")).Select(func(item interface{}) interface{} {
		return strings.Trim(item.(string), " ")
	}).Where(func(item interface{}) bool {
		return item.(string) != ""
	}).ToSlice(&hotelIds)

	return hotelIds
}

func (m *Autocomplete) GetHotelIntIds() []int64 {

	var hotelIds []int64

	From(m.GetHotelIds()).Select(func(arg1 interface{}) interface{} {
		hotelId, err := strconv.ParseInt(arg1.(string), 10, 64)
		if err != nil {
			return 0
		}
		return hotelId
	}).Where(func(item interface{}) bool {
		return item.(int64) > 0
	}).ToSlice(&hotelIds)

	return hotelIds
}

func (m *Autocomplete) SetHotelIds(hotelIds []string) {

	var refinedHotelIds []string

	From(hotelIds).Select(func(item interface{}) interface{} {
		return strings.Trim(item.(string), " ")
	}).Where(func(item interface{}) bool {
		return item.(string) != ""
	}).ToSlice(&refinedHotelIds)

	m.HotelIdsList = strings.Join(refinedHotelIds, ",")
	m.EanHotelCount = len(refinedHotelIds)
}

type AutocompleteRegion struct {
	Autocomplete

	RapidRegionId      sql.NullInt64  `gorm:"column:region_id"`
	RapidRegionDetails sql.NullString `gorm:"column:region_details"`
}

type AutocompleteBasicUpdate struct {
	Id          int64  `gorm:"primary_key;column:ID"`
	Destination string `gorm:"column:Destination"`
}

func (m *AutocompleteBasicUpdate) TableName() string {
	return "autocomplete"
}

type IAutocompleteRepository interface {
	Get(autocompleteId int64) *Autocomplete
	GetOrNil(autocompleteId int64) *Autocomplete
	GetPreferedByHotelId(hotelId int64) *Autocomplete
	ListAll() []*Autocomplete
	ListAllCallback(callback func(autocomplete *Autocomplete))
	ListAllCallbackTest(callback func(autocomplete *Autocomplete))
	ListAllWithRegionsCallback(callback func(autocompleteRegion *AutocompleteRegion))
	ListAllWithRegionsCallbackTest(callback func(autocompleteRegion *AutocompleteRegion))
	Save(autocomplete *Autocomplete) *Autocomplete
	ListByCountryDestination(countryName, destination string) []*Autocomplete
	ListByTypeAndHotelList(typeValue string, hotelList string) []*Autocomplete
	ListByType(typeValue string) []*Autocomplete
	ListByHotelId(hotelId string) []*Autocomplete
	ListByHotelIdIndexed(hotelId int) []*Autocomplete
	ListByRegionId(regionId int64) []*Autocomplete
	ListDistinctRegionIds() []int64
	ListHotelLists() []*AutocompleteHotelList
	Delete(autocompleteId int64)
	UpdateTempRapidIds(autocompleteId int64, tmpRapidIds string, tmpRapidCount int) error
	ToTsQuery(config, queryText string) string
	CreateAutocompleteHotelList(item *AutocompleteHotelList) *AutocompleteHotelList

	ListShortNeighborhoods(parentAutocompleteId int64, limit int) []*AutocompleteShort
	ListShortByRegion(regionId int64) []*AutocompleteShort

	ListSimilarRegionIds(autocompleteId int64) []int64
	ListSimilar(autocompleteId int64) []*AutocompleteShort

	SaveAutocompleteBasicUpdate(autocompleteBasicUpdate *AutocompleteBasicUpdate) error
}

type AutocompleteRepository struct {
	BaseRepository
}

func NewAutocompleteRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *AutocompleteRepository {

	rep := &AutocompleteRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *AutocompleteRepository) Save(autocomplete *Autocomplete) *Autocomplete {

	ormDb := m.GetConnection()

	if m.GetOrNil(autocomplete.Id) == nil {

		ormDb.Create(autocomplete)
	} else {

		ormDb.Save(autocomplete)
	}

	return autocomplete
}

func (m *AutocompleteRepository) ListByTypeAndHotelList(typeValue string, hotelList string) []*Autocomplete {

	ormDb := m.GetConnection()

	var autocompletes []*Autocomplete

	ormDb.Where(`"Type"=? and "EANHotelIDList"=?`, typeValue, hotelList).Find(&autocompletes)

	return autocompletes
}

func (m *AutocompleteRepository) ListByType(typeValue string) []*Autocomplete {

	ormDb := m.GetConnection()

	var autocompletes []*Autocomplete

	ormDb.Where(`"Type"=?`, typeValue).Find(&autocompletes)

	return autocompletes
}

func (m *AutocompleteRepository) GetOrNil(autocompleteId int64) *Autocomplete {

	ormDb := m.GetConnection()

	var autocomplete *Autocomplete = &Autocomplete{}

	notFound := ormDb.First(autocomplete, autocompleteId).RecordNotFound()

	if notFound {
		return nil
	} else {
		return autocomplete
	}
}

func (m *AutocompleteRepository) ListAll() []*Autocomplete {

	ormDb := m.GetConnection()

	var autocompletes []*Autocomplete

	ormDb.Find(&autocompletes)

	return autocompletes
}

func (m *AutocompleteRepository) ToTsQuery(config, queryText string) string {

	ormDb := m.GetConnection()

	rows, err := ormDb.Raw(`select to_tsquery(?, ?);`, config, queryText).Rows()

	if err != nil {
		log.Print(err)
	}

	defer func() {
		if rows != nil {
			rows.Close()
		}
	}()

	var query string

	if rows == nil {

		fmt.Println("AutocompleteRepository -> ToTsQuery failed >>", queryText, "<<")

		return query
	}

	for rows.Next() {

		errScn := rows.Scan(&query)

		if errScn != nil {
			log.Print(errScn)
		}
	}

	return query
}

func (m *AutocompleteRepository) ListAllCallback(callback func(autocomplete *Autocomplete)) {

	ormDb := m.GetConnection()

	/*rows, err := ormDb.Raw(`select "ID", "RegionID",
	"State", "Country", "AirportCode", "Destination",
	"Type", "English_tsv"
	from autocomplete`).Rows()*/

	rows, err := ormDb.Raw(`select * from autocomplete`).Rows()

	if err != nil {
		log.Print(err)
	}

	defer rows.Close()
	for rows.Next() {

		var autocomplete Autocomplete

		err1 := ormDb.ScanRows(rows, &autocomplete)

		/*
			err1 := rows.Scan(&autocomplete.Id, &autocomplete.RegionId, &autocomplete.State,
				&autocomplete.Country, &autocomplete.AirportCode, &autocomplete.Destination,
				&autocomplete.Type, &autocomplete.FreeTextIndexEnglish)
		*/

		if err1 != nil {
			log.Print(err1)
		}

		callback(&autocomplete)
	}
}

func (m *AutocompleteRepository) ListAllCallbackTest(callback func(autocomplete *Autocomplete)) {

	ormDb := m.GetConnection()

	/*rows, err := ormDb.Raw(`select "ID", "RegionID",
	"State", "Country", "AirportCode", "Destination",
	"Type", "English_tsv"
	from autocomplete`).Rows()*/

	rows, err := ormDb.Raw(`select * from autocomplete where cast("English_tsv" as varchar(1000)) like '%pari%'`).Rows()

	if err != nil {
		log.Print(err)
	}

	defer rows.Close()
	for rows.Next() {

		var autocomplete Autocomplete

		err1 := ormDb.ScanRows(rows, &autocomplete)

		/*
			err1 := rows.Scan(&autocomplete.Id, &autocomplete.RegionId, &autocomplete.State,
				&autocomplete.Country, &autocomplete.AirportCode, &autocomplete.Destination,
				&autocomplete.Type, &autocomplete.FreeTextIndexEnglish)
		*/

		if err1 != nil {
			log.Print(err1)
		}

		callback(&autocomplete)
	}
}

func (m *AutocompleteRepository) ListAllWithRegionsCallback(callback func(autocompleteRegion *AutocompleteRegion)) {

	ormDb := m.GetConnection()

	/*rows, err := ormDb.Raw(`select "ID", "RegionID",
	"State", "Country", "AirportCode", "Destination",
	"Type", "English_tsv"
	from autocomplete`).Rows()*/

	rows, err := ormDb.Raw(`
select r.id as region_id, r.details as region_details, a.*  
from autocomplete a
	left outer join r_region r on cast(a."RegionID" as bigint) = r.id
	`).Rows()

	if err != nil {
		log.Print(err)
	}

	defer rows.Close()
	for rows.Next() {

		var autocompleteRegion AutocompleteRegion

		err1 := ormDb.ScanRows(rows, &autocompleteRegion)

		/*
			err1 := rows.Scan(&autocomplete.Id, &autocomplete.RegionId, &autocomplete.State,
				&autocomplete.Country, &autocomplete.AirportCode, &autocomplete.Destination,
				&autocomplete.Type, &autocomplete.FreeTextIndexEnglish)
		*/

		if err1 != nil {
			log.Print(err1)
		}

		callback(&autocompleteRegion)
	}

}

func (m *AutocompleteRepository) ListAllWithRegionsCallbackTest(callback func(autocompleteRegion *AutocompleteRegion)) {

	ormDb := m.GetConnection()

	/*rows, err := ormDb.Raw(`select "ID", "RegionID",
	"State", "Country", "AirportCode", "Destination",
	"Type", "English_tsv"
	from autocomplete`).Rows()*/

	rows, err := ormDb.Raw(`
select r.id as region_id, r.details as region_details, a.*  
from autocomplete a
	left outer join r_region r on cast(a."RegionID" as bigint) = r.id
where cast(a."English_tsv" as varchar(1000)) like '%''au'':%'
	`).Rows()

	if err != nil {
		log.Print(err)
	}

	defer rows.Close()
	for rows.Next() {

		var autocompleteRegion AutocompleteRegion

		err1 := ormDb.ScanRows(rows, &autocompleteRegion)

		/*
			err1 := rows.Scan(&autocomplete.Id, &autocomplete.RegionId, &autocomplete.State,
				&autocomplete.Country, &autocomplete.AirportCode, &autocomplete.Destination,
				&autocomplete.Type, &autocomplete.FreeTextIndexEnglish)
		*/

		if err1 != nil {
			log.Print(err1)
		}

		callback(&autocompleteRegion)
	}

}

func (m *AutocompleteRepository) ListShortNeighborhoods_old(parentRegionId int64, limit int) []*AutocompleteShort {

	ormDb := m.GetConnection()

	var items []*AutocompleteShort

	ormDb.Raw(`
		select a.*, r."RegionName", r."RegionType" 
		from autocomplete a
			join parentregionlist r on a."RegionID" = r."RegionID"
		where r."RegionType" = 'Neighborhood' and r."ParentRegionID" = ?
		order by a."EANHotelCount" desc
		limit ?
	`, parentRegionId, limit).Find(&items)

	return items
}

func (m *AutocompleteRepository) ListSimilar(autocompleteId int64) []*AutocompleteShort {

	ormDb := m.GetConnection()

	var items []*AutocompleteShort

	ormDb.Raw(`
				select similar_a.*
				from autocomplete similar_a
					join(
						select a."State", a."Country", a."Destination", a."City"
						from autocomplete a
						where a."ID" = ?			
					) a on 
						(a."State" = similar_a."State" or (a."State" is null and similar_a."State" is null))  and 
						a."Country" = similar_a."Country" and 
						a."Destination" = similar_a."Destination"
				order by similar_a."EANHotelCount" desc
		`, autocompleteId).Find(&items)

	return items
}

func (m *AutocompleteRepository) ListSimilarRegionIds(autocompleteId int64) []int64 {

	ormDb := m.GetConnection()

	type AutocompleteRegion struct {
		RegionId int64 `gorm:"column:RegionID"`
	}

	var items []*AutocompleteRegion

	ormDb.Raw(`
			select similar_a."RegionID", avg(similar_a."EANHotelCount") as hotel_count
			from autocomplete similar_a
				join(
					select a."State", a."Country", a."Destination", a."City"
					from autocomplete a
					where a."ID" = ?			
				) a on 
					(a."State" = similar_a."State" or (a."State" is null and similar_a."State" is null))  and 
					a."Country" = similar_a."Country" and 
					a."Destination" = similar_a."Destination"
			group by similar_a."RegionID"
			order by hotel_count desc
		`, autocompleteId).Find(&items)

	var regionIds []int64

	for _, item := range items {

		regionIds = append(regionIds, item.RegionId)
	}

	return regionIds
}

func (m *AutocompleteRepository) ListShortNeighborhoods(parentAutocompleteId int64, limit int) []*AutocompleteShort {

	ormDb := m.GetConnection()

	var items []*AutocompleteShort

	ormDb.Raw(`
		select distinct a.*, r."RegionName", r."RegionType" 
		from autocomplete a
		
			cross join
			(
				select similar_a."ID", similar_a."RegionID"
				from autocomplete similar_a
					join(
						select a."State", a."Country", a."Destination", a."City"
						from autocomplete a
						where a."ID" = ?			
					) a on 
						(a."State" = similar_a."State" or (a."State" is null and similar_a."State" is null))  and 
						a."Country" = similar_a."Country" and 
						a."Destination" = similar_a."Destination"
			) similar_a
		
			join parentregionlist r on 
				a."RegionID" = r."RegionID" and 
				r."RegionType" = 'Neighborhood' and 
				similar_a."RegionID" = r."ParentRegionID"
			
		where a."EANHotelCount" > 0
		order by a."EANHotelCount" desc
		limit ?
	`, parentAutocompleteId, limit).Find(&items)

	return items
}

func (m *AutocompleteRepository) ListShortByRegion(regionId int64) []*AutocompleteShort {

	ormDb := m.GetConnection()

	var items []*AutocompleteShort

	ormDb.Raw(`
		select a.*, r."RegionName", r."RegionType"  
		from autocomplete a
			join parentregionlist r on a."RegionID" = r."RegionID"
		where a."RegionID" = ?
		order by a."EANHotelCount" desc
	`, regionId).Find(&items)

	return items
}

func (m *AutocompleteRepository) Get(autocompleteId int64) *Autocomplete {

	ormDb := m.GetConnection()
	//defer ormDb.Close()

	var autocomplete Autocomplete

	ormDb.First(&autocomplete, autocompleteId)

	return &autocomplete
}

func (m *AutocompleteRepository) GetPreferedByHotelId(hotelId int64) *Autocomplete {

	ormDb := m.GetConnection()
	//defer ormDb.Close()

	var autocomplete Autocomplete

	ormDb.Table("autocomplete").Select("autocomplete.\"ID\", autocomplete.\"RegionID\", autocomplete.\"EANHotelIDList\"").
		Joins(`join regioneanhotelidmapping on regioneanhotelidmapping."RegionID" = autocomplete."RegionID"
		  join activepropertylist on activepropertylist."EANHotelID" = regioneanhotelidmapping."EANHotelID"`).
		Where("autocomplete.\"Type\" in (?) and activepropertylist.\"EANHotelID\" = ?", []string{"Areas", "Cities"}, hotelId).
		Order("autocomplete.\"EANHotelCount\" desc").
		Limit(1).
		First(&autocomplete)

	return &autocomplete
}

func (m *AutocompleteRepository) ListByCountryDestination(countryName, destination string) []*Autocomplete {

	ormDb := m.GetConnection()

	var items []*Autocomplete

	ormDb.Where(`"Country" ilike ? and "Destination" ilike ? and "Type" in ('Areas', 'Cities', 'Airports', 'Landmarks', 'Neighborhoods')`, countryName, destination).Find(&items)

	return items
}

func (m *AutocompleteRepository) ListByHotelId(hotelId string) []*Autocomplete {

	ormDb := m.GetConnection()

	var items []*Autocomplete

	ormDb.Where(`"EANHotelIDList" like ?`, "%"+fmt.Sprintf("%s", hotelId)+"%").Find(&items)

	return items
}

func (m *AutocompleteRepository) ListByHotelIdIndexed(hotelId int) []*Autocomplete {

	ormDb := m.GetConnection()

	var items []*Autocomplete

	ormDb.Raw(`select a.* from autocomplete a join autocomplete_hotel a_h on a."ID" = a_h.autocomplete_id where a_h.hotel_id =?`, hotelId).Find(&items)

	return items
}

func (m *AutocompleteRepository) ListByRegionId(regionId int64) []*Autocomplete {

	ormDb := m.GetConnection()

	var items []*Autocomplete

	ormDb.Where(`"RegionID" = ?`, regionId).Find(&items)

	return items
}

func (m *AutocompleteRepository) ListDistinctRegionIds() []int64 {

	ormDb := m.GetConnection()

	type RegionId struct {
		RegionId int64 `gorm:"column:RegionID"`
	}

	var regionIds []*RegionId

	ormDb.Raw(`select distinct "RegionID" from autocomplete where not "RegionID" is null order by "RegionID"`).Find(&regionIds)

	var ids []int64
	for _, id := range regionIds {
		ids = append(ids, id.RegionId)
	}

	return ids
}

func (m *AutocompleteRepository) Delete(autocompleteId int64) {
	ormDb := m.GetConnection()

	ormDb.Where(autocompleteId).Delete(Autocomplete{})
}

func (m *AutocompleteRepository) UpdateTempRapidIds(autocompleteId int64, tmpRapidIds string, tmpRapidCount int) error {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`
		update autocomplete 
		set 
			tmp_rapid_ids = ?, 
			tmp_rapid_count = ? 
		where "ID" = ?`, tmpRapidIds, tmpRapidCount, autocompleteId)

	return err.Error
}

func (m *AutocompleteRepository) ListHotelLists() []*AutocompleteHotelList {

	ormDb := m.GetConnection()

	var autocompletes []*AutocompleteHotelList

	ormDb.Find(&autocompletes)

	return autocompletes
}

func (m *AutocompleteRepository) CreateAutocompleteHotelList(item *AutocompleteHotelList) *AutocompleteHotelList {

	ormDb := m.GetConnection()

	ormDb.Create(item)

	return item
}

func (m *AutocompleteRepository) SaveAutocompleteBasicUpdate(autocompleteBasicUpdate *AutocompleteBasicUpdate) error {

	ormDb := m.GetConnection()

	errDb := ormDb.Save(autocompleteBasicUpdate)

	return errDb.Error
}