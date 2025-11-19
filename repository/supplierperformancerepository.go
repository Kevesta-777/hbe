package repository

import (
	"bytes"
	"fmt"
	"time"
)

var SQL_STR_FOR_SUPPLIER_PERFORMANCE_LIST_BEFORE string = `
select
	p.profile_id, pd.name as providername, a."ID" as RoomResDestinationId, 
	a."RegionID" as ExpediaRegionId, a."State", a."Country", a."Type", a."AirportCode", a."Destination", 
	p.counter_search,
	p.counter_lead, p.counter_lowest_lead,
	p.counter_lead_kpi_total,
	case
	when
		p.counter_lead = 0 then 0
	else
		round(p.counter_lead_kpi_total/p.counter_lead ::numeric, 2) 
	end as kpi,
	case
		when
			p.counter_lead = 0 then 0
		else
			round(p.counter_lead_kpi_ota_total/p.counter_lead ::numeric, 2) 
	end as kpiota,
	
	p.counter_hotel,
	p.counter_hotel_ota,
	p.counter_lowest_lead_allproviders,
	p.counter_lowest_lead_ota_allproviders,
	p.provider_lead_api,
	p.provider_lead_ota_api,
	p.lead_loss_less_1,
    p.lead_loss_1_to_3,
    p.lead_loss_3_to_5,
    p.lead_loss_5_to_10,
    p.lead_loss_more_10,
    p.lead_loss_less_1_ota,
    p.lead_loss_1_to_3_ota,
    p.lead_loss_3_to_5_ota,
    p.lead_loss_5_to_10_ota,
    p.lead_loss_more_10_ota
`

var SQL_STR_FOR_SUPPLIER_PERFORMANCE_LIST_AFTER1 string = `
from
(
select pd.destination_id, pd.provider_id, pd.profile_id, 
	allproviders.counter_lowest_lead_allproviders,
	allproviders.counter_lowest_lead_ota_allproviders,
	sum(pd.counter_search) as counter_search, 
	sum(pd.counter_lead) as counter_lead, 
	sum(pd.counter_lowest_lead) as counter_lowest_lead, 
	sum(pd.counter_lowest_lead_ota) as counter_lowest_lead_ota, 
	sum(pd.counter_lead_kpi_total) as counter_lead_kpi_total,
	sum(pd.counter_lead_kpi_ota_total) as counter_lead_kpi_ota_total,
	sum(pd.counter_hotel) as counter_hotel,
	sum(pd.counter_hotel_ota) as counter_hotel_ota,
	sum(pd.counter_lowest_lead) / (greatest(sum(pd.counter_hotel),1)*1.0) as provider_lead_api,
	sum(pd.counter_lowest_lead_ota) / (greatest(sum(pd.counter_hotel_ota),1)*1.0) as provider_lead_ota_api,

	sum(pd.lead_loss_less_1)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_less_1,
	sum(pd.lead_loss_1_to_3)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_1_to_3,
	sum(pd.lead_loss_3_to_5)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_3_to_5,
	sum(pd.lead_loss_5_to_10)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_5_to_10,
	sum(pd.lead_loss_more_10)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_more_10,
	sum(pd.lead_loss_less_1_ota)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_less_1_ota,
	sum(pd.lead_loss_1_to_3_ota)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_1_to_3_ota,
	sum(pd.lead_loss_3_to_5_ota) / (greatest(sum(pd.counter_lead),1)*1.0) lead_loss_3_to_5_ota,
	sum(pd.lead_loss_5_to_10_ota)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_5_to_10_ota,
	sum(pd.lead_loss_more_10_ota)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_more_10_ota
from bd_supplier_performance pd

join (
	select profile_id, destination_id, 
	sum(counter_lowest_lead) as counter_lowest_lead_allproviders, 
	sum(counter_lowest_lead_ota) as counter_lowest_lead_ota_allproviders
	from bd_supplier_performance
	group by profile_id, destination_id
  ) allproviders on pd.profile_id=allproviders.profile_id and pd.destination_id=allproviders.destination_id, bd_date
where pd.date_id = bd_date.id and
`
var SQL_STR_FOR_SUPPLIER_PERFORMANCE_LIST_AFTER2 string = `
group by pd.destination_id, pd.provider_id, pd.profile_id, 
		allproviders.counter_lowest_lead_allproviders,
      	allproviders.counter_lowest_lead_ota_allproviders
) p
join autocomplete a on p.destination_id = a."ID" join providers pd on p.provider_id = pd.id 
`
var SQL_STR_FOR_SUPPLIER_PERFORMANCE_EXCEL_EXPORT string = `
select
	case 
		when p.profile_id = 1 then 'AU'
		when p.profile_id = 2 then 'US'
		when p.profile_id = 3 then 'NZ'
		when p.profile_id = 4 then 'IN'
		else  'AU'
	end as profilename,
	pd.name as providername, a."ID" as RoomResDestinationId, 
	a."RegionID" as ExpediaRegionId, a."State", a."Country", a."Type", a."AirportCode", a."Destination", 
	p.counter_search,
	p.counter_lead, p.counter_lowest_lead,
	p.counter_lead_kpi_total::text,
	case
		when
			p.counter_lead = 0 then '0'
		else
			round(p.counter_lead_kpi_total/p.counter_lead ::numeric, 2)::text 
	end as kpi,
	case
		when
			p.counter_lead = 0 then '0'
		else
			round(p.counter_lead_kpi_ota_total/p.counter_lead ::numeric, 2)::text
	end as kpiota,
	p.counter_hotel,
	p.counter_hotel_ota,

	p.counter_lowest_lead_allproviders,
	p.counter_lowest_lead_ota_allproviders,


	p.provider_lead_api::text,
	p.provider_lead_ota_api::text,
	p.lead_loss_less_1::text,
    p.lead_loss_1_to_3::text,
    p.lead_loss_3_to_5::text,
    p.lead_loss_5_to_10::text,
    p.lead_loss_more_10::text,
    p.lead_loss_less_1_ota::text,
    p.lead_loss_1_to_3_ota::text,
    p.lead_loss_3_to_5_ota::text,
    p.lead_loss_5_to_10_ota::text,
    p.lead_loss_more_10_ota::text 
from
(
select pd.destination_id, pd.provider_id, pd.profile_id, 
	allproviders.counter_lowest_lead_allproviders,
    allproviders.counter_lowest_lead_ota_allproviders,
	sum(pd.counter_search) as counter_search, 
	sum(pd.counter_lead) as counter_lead, 
	sum(pd.counter_lowest_lead) as counter_lowest_lead, 
	sum(pd.counter_lowest_lead_ota) as counter_lowest_lead_ota, 
	sum(pd.counter_lead_kpi_total) as counter_lead_kpi_total,
	sum(pd.counter_lead_kpi_ota_total) as counter_lead_kpi_ota_total,
	sum(pd.counter_hotel) as counter_hotel,
	sum(pd.counter_hotel_ota) as counter_hotel_ota,
	sum(pd.counter_lowest_lead) / (greatest(sum(pd.counter_hotel),1)*1.0) as provider_lead_api,
	sum(pd.counter_lowest_lead_ota) / (greatest(sum(pd.counter_hotel_ota),1)*1.0) as provider_lead_ota_api,

	sum(pd.lead_loss_less_1)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_less_1,
	sum(pd.lead_loss_1_to_3)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_1_to_3,
	sum(pd.lead_loss_3_to_5)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_3_to_5,
	sum(pd.lead_loss_5_to_10)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_5_to_10,
	sum(pd.lead_loss_more_10)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_more_10,
	sum(pd.lead_loss_less_1_ota)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_less_1_ota,
	sum(pd.lead_loss_1_to_3_ota)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_1_to_3_ota,
	sum(pd.lead_loss_3_to_5_ota) / (greatest(sum(pd.counter_lead),1)*1.0) lead_loss_3_to_5_ota,
	sum(pd.lead_loss_5_to_10_ota)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_5_to_10_ota,
	sum(pd.lead_loss_more_10_ota)/(greatest(sum(pd.counter_lead),1)*1.0) lead_loss_more_10_ota
from bd_supplier_performance pd

join (
	select profile_id, destination_id, 
	sum(counter_lowest_lead) as counter_lowest_lead_allproviders, 
	sum(counter_lowest_lead_ota) as counter_lowest_lead_ota_allproviders
	from bd_supplier_performance
	group by profile_id, destination_id
  ) allproviders on pd.profile_id=allproviders.profile_id and pd.destination_id=allproviders.destination_id, bd_date
where pd.date_id = bd_date.id and
`

type SupplierPerformance struct {
	Id                               int        `gorm:"primary_key;column:id"`
	ProfileId                        int        `gorm:"column:profile_id"`
	RoomResDestinationId             int        `gorm:"column:roomresdestinationid"`
	ExpediaRegionId                  int        `gorm:"column:expediaregionid"`
	State                            string     `gorm:"column:State"`
	Country                          string     `gorm:"column:Country"`
	Type                             string     `gorm:"column:Type"`
	AirportCode                      string     `gorm:"column:AirportCode"`
	DestinationCountryCode           string     `gorm:"column:destination_country_code"`
	DestinationId                    int        `gorm:"column:destination_id"`
	DestinationHotelId               int        `gorm:"column:destination_hotel_id"`
	ProviderId                       int        `gorm:"column:provider_id"`
	DateId                           int        `gorm:"column:date_id"`
	CounterSearch                    int        `gorm:"column:counter_search"`
	CounterLead                      int        `gorm:"column:counter_lead"`
	CounterHotel                     int        `gorm:"column:counter_hotel"`
	CounterHotelOta                  int        `gorm:"column:counter_hotel_ota"`
	CounterLowestLead                int        `gorm:"column:counter_lowest_lead"`
	CounterLeadKpiTotal              float32    `gorm:"column:counter_lead_kpi_total"`
	CounterLeadKpiOtaTotal           float32    `gorm:"column:counter_lead_kpi_ota_total"`
	CounterLowestLeadAllProviders    float32    `gorm:"column:counter_lowest_lead_allproviders"`
	CounterLowestLeadOtaAllProviders float32    `gorm:"column:counter_lowest_lead_ota_allproviders"`
	ProviderLeadApi                  float32    `gorm:"column:provider_lead_api"`
	ProviderLeadOtaApi               float32    `gorm:"column:provider_lead_ota_api"`
	LeadLossLess1                    float32    `gorm:"column:lead_loss_less_1"`
	LeadLoss1To3                     float32    `gorm:"column:lead_loss_1_to_3"`
	LeadLoss3To5                     float32    `gorm:"column:lead_loss_3_to_5"`
	LeadLoss5To10                    float32    `gorm:"column:lead_loss_5_to_10"`
	LeadLossMore10                   float32    `gorm:"column:lead_loss_more_10"`
	LeadLossLess1Ota                 float32    `gorm:"column:lead_loss_less_1_ota"`
	LeadLoss1To3Ota                  float32    `gorm:"column:lead_loss_1_to_3_ota"`
	LeadLoss3To5Ota                  float32    `gorm:"column:lead_loss_3_to_5_ota"`
	LeadLoss5To10Ota                 float32    `gorm:"column:lead_loss_5_to_10_ota"`
	LeadLossMore10Ota                float32    `gorm:"column:lead_loss_more_10_ota"`
	UpdatedAt                        *time.Time `gorm:"column:updated_at"`

	ProfileName  string     `gorm:"column:profilename"`
	DateValueUtc *time.Time `gorm:"column:date_value_utc"`
	ProviderName string     `gorm:"column:providername"`
	Destination  string     `gorm:"column:Destination"`
	Kpi          float32    `gorm:"column:kpi"`
	KpiOta       float32    `gorm:"column:kpiota"`
}

func (m *SupplierPerformance) TableName() string {
	return "bd_supplier_performance"
}

type ISupplierPerformanceRepository interface {
	ExecuteSupplierPerformanceReport(dateFrom time.Time, dateTo time.Time, profileId int, providerId int) ([][]string, error)
	ListAll(dateFrom time.Time, dateTo time.Time, profileId int, providerId int, offset int, limit int) ([]*SupplierPerformance, int, error)
}

type SupplierPerformanceRepository struct {
	BaseRepository
}

func NewSupplierPerformanceRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *SupplierPerformanceRepository {

	rep := &SupplierPerformanceRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *SupplierPerformanceRepository) ListAll(dateFrom time.Time, dateTo time.Time, profileId int, providerId int, offset int, limit int) ([]*SupplierPerformance, int, error) {

	ormDb := m.GetConnection()

	var supplierPerformances []*SupplierPerformance
	var err error
	var count SingleCounter
	var query bytes.Buffer
	var args []interface{}
	var queryText, countText string

	query.WriteString("(bd_date.date_value_utc <= ? and bd_date.date_value_utc > ?)")

	args = append(args, dateTo)
	args = append(args, dateFrom)

	if providerId > 0 {
		query.WriteString(" and ")
		query.WriteString("pd.provider_id = ?")
		args = append(args, providerId)
	}

	if profileId > 0 {
		query.WriteString(" and ")
		query.WriteString("pd.profile_id = ?")
		args = append(args, profileId)
	}

	queryText = fmt.Sprintf("%s %s %s %s", SQL_STR_FOR_SUPPLIER_PERFORMANCE_LIST_BEFORE, SQL_STR_FOR_SUPPLIER_PERFORMANCE_LIST_AFTER1, query.String(), SQL_STR_FOR_SUPPLIER_PERFORMANCE_LIST_AFTER2)
	countText = fmt.Sprintf("%s %s %s %s", SQL_STR_FOR_COUNT, SQL_STR_FOR_SUPPLIER_PERFORMANCE_LIST_AFTER1, query.String(), SQL_STR_FOR_SUPPLIER_PERFORMANCE_LIST_AFTER2)

	ormDb.Raw(countText, args...).Find(&count)

	err = ormDb.Limit(limit).Offset(offset).Order("p.profile_id, p.counter_lead desc").Raw(queryText, args...).Find(&supplierPerformances).Error

	return supplierPerformances, count.Counter, err
}

func (m *SupplierPerformanceRepository) ExecuteSupplierPerformanceReport(dateFrom time.Time, dateTo time.Time, profileId int, providerId int) (results [][]string, err error) {
	db := m.GetConnection()

	var query bytes.Buffer
	var args []interface{}
	var queryText string

	query.WriteString("(bd_date.date_value_utc <= ? and bd_date.date_value_utc > ?)")

	args = append(args, dateTo)
	args = append(args, dateFrom)

	if providerId > 0 {
		query.WriteString(" and ")
		query.WriteString("pd.provider_id = ?")
		args = append(args, providerId)
	}

	if profileId > 0 {
		query.WriteString(" and ")
		query.WriteString("pd.profile_id = ?")
		args = append(args, profileId)
	}

	queryText = fmt.Sprintf("%s %s %s", SQL_STR_FOR_SUPPLIER_PERFORMANCE_EXCEL_EXPORT, query.String(), SQL_STR_FOR_SUPPLIER_PERFORMANCE_LIST_AFTER2)

	rows, err := db.Raw(queryText, args...).Rows()

	if err != nil {
		fmt.Println("Failed to run query", err)
		return
	}

	cols, err := rows.Columns()
	if err != nil {
		fmt.Println("Failed to get columns", err)
		return
	}

	for rows.Next() {
		// Create a slice of interface{}'s to represent each column,
		// and a second slice to contain pointers to each item in the columns slice.
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i, _ := range columns {
			columnPointers[i] = &columns[i]
		}
		// Scan the result into the column pointers...
		if err := rows.Scan(columnPointers...); err != nil {
			return nil, err
		}

		// Create our map, and retrieve the value for each column from the pointers slice,
		// storing it in the map with the name of the column as the key.
		m := []string{}
		for i, _ := range cols {
			val := columnPointers[i].(*interface{})
			m = append(m, convertString(*val))
		}

		// Outputs: map[columnName:value columnName2:value2 columnName3:value3 ...]
		results = append(results, m)
	}

	return results, nil
}
