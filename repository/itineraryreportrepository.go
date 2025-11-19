package repository

import (
	"bytes"
	"fmt"
	"roomres/utils"
	"strings"
	"time"
)

type ItineraryReportSearch struct {
	QueryList *ItineraryReportRequest `json:"queryList"`
	Limit     int                     `json:"limit"`
	Offset    int                     `json:"offset"`
}

type ItineraryReportRequest struct {
	AgencyId   int       `json:"agencyId"`
	Status     int       `json:"status"`
	NameFilter string    `json:"nameFilter"`
	CodeFilter string    `json:"codeFilter"`
	DateFrom   time.Time `json:"dateFrom"`
	DateTo     time.Time `json:"dateTo"`
	CloneOnly  bool      `json:"cloneOnly"`
	ParentOnly bool      `json:"parentOnly"`
}

type ItineraryReport struct {
	Id                   int            `gorm:"column:id"`
	UserId               int            `gorm:"column:user_id"`
	UserName             string         `gorm:"column:user_name"`
	AgencyId             int            `gorm:"column:agency_id"`
	AgencyName           string         `gorm:"column:agency_name"`
	ProfileId            int            `gorm:"column:profile_id"`
	Name                 string         `gorm:"column:name"`
	Code                 string         `gorm:"column:code"`
	Status               int            `gorm:"column:status"`
	DetailsJson          string         `gorm:"column:details"`
	CreatedAt            time.Time      `gorm:"column:created_at"`
	UpdatedAt            time.Time      `gorm:"column:updated_at"`
	PaidAt               utils.NullTime `gorm:"column:paid_at"`
	HoldAt               utils.NullTime `gorm:"column:hold_at"`
	FirstCheckIn         utils.NullTime `gorm:"column:first_check_in"`
	LastCheckIn          utils.NullTime `gorm:"column:last_check_in"`
	CancellationDeadline utils.NullTime `gorm:"column:cancellation_deadline"`
	NumHotels            int            `gorm:"column:num_hotels"`
	HotelNames           string         `gorm:"column:hotel_names"`
	PaymentRef           string         `gorm:"column:payment_ref"`
	TotalChargeAmount    float32        `gorm:"column:total_charge"`
}

type ItineraryReportCount struct {
	Count int `gorm:"column:itinerary_count"`
}

type IItineraryReportRepository interface {
	GetPageList(searchRequest *ItineraryReportSearch) ([]*ItineraryReport, int)
	GetParentItineraryList(id int) []*ItineraryReport
	GetChildrenItineraryList(id int) []*ItineraryReport
}

type ItineraryReportRepository struct {
	BaseRepository
}

func NewItineraryReportRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ItineraryReportRepository {

	rep := &ItineraryReportRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ItineraryReportRepository) GetPageList(searchRequest *ItineraryReportSearch) ([]*ItineraryReport, int) {

	ormDb := m.GetConnection()

	var itineraries []*ItineraryReport
	var itineraryCount ItineraryReportCount

	var query bytes.Buffer
	var args []interface{}

	queryForList := `
    select itinerary.*, users.firstname, users.lastname, users.username as user_name, agencies.name as agency_name
    from   itinerary, users, agencies
	where  itinerary.user_id = users.id and itinerary.agency_id = agencies.id
		`
	queryForCount := `
    select count(*) as itinerary_count
	from   itinerary
	where  1 = 1
		`

	if searchRequest.QueryList.AgencyId > 0 {
		query.WriteString(" and itinerary.agency_id = ?")
		args = append(args, searchRequest.QueryList.AgencyId)
	}
	if searchRequest.QueryList.CodeFilter != "" {
		query.WriteString(" and upper(itinerary.code) like ?")
		args = append(args, "%"+strings.ToUpper(searchRequest.QueryList.CodeFilter)+"%")
	}
	if searchRequest.QueryList.NameFilter != "" {
		query.WriteString(" and upper(itinerary.name) like ?")
		args = append(args, "%"+strings.ToUpper(searchRequest.QueryList.NameFilter)+"%")
	}

	if searchRequest.QueryList.CloneOnly && !searchRequest.QueryList.ParentOnly {
		query.WriteString(" and itinerary.original_itinerary_id is not null")
	}

	if searchRequest.QueryList.ParentOnly && !searchRequest.QueryList.CloneOnly {
		query.WriteString(" and itinerary.id in (select original_itinerary_id from itinerary)")
	}

	if searchRequest.QueryList.ParentOnly && searchRequest.QueryList.CloneOnly {
		query.WriteString(" and (itinerary.original_itinerary_id is not null and itinerary.id in (select original_itinerary_id from itinerary))")
	}

	dateFrom := utils.ConvertLocalToUTC(profileIdForUTC, searchRequest.QueryList.DateFrom)
	dateTo := utils.ConvertLocalToUTC(profileIdForUTC, searchRequest.QueryList.DateTo)

	query.WriteString(" and (itinerary.created_at is not null and (itinerary.created_at < ? and itinerary.created_at >= ?))")
	args = append(args, dateTo)
	args = append(args, dateFrom)

	if searchRequest.QueryList.Status >= 0 {
		query.WriteString(" and itinerary.status = ?")
		args = append(args, searchRequest.QueryList.Status)
	}

	queryForListText := fmt.Sprintf("%s %s order by itinerary.created_at limit %d offset %d", queryForList, query.String(), searchRequest.Limit, searchRequest.Offset)
	queryForCountText := fmt.Sprintf("%s %s", queryForCount, query.String())

	fmt.Println("queryForListText", queryForListText)
	fmt.Println("queryForCountText", queryForCountText)
	ormDb.Raw(queryForListText, args...).Find(&itineraries)
	ormDb.Raw(queryForCountText, args...).First(&itineraryCount)

	return itineraries, itineraryCount.Count
}

func (m *ItineraryReportRepository) GetParentItineraryList(parentId int) []*ItineraryReport {

	ormDb := m.GetConnection()

	var itineraries []*ItineraryReport

	queryForList := `
    select itinerary.*, users.firstname, users.lastname, users.username as user_name, agencies.name as agency_name
    from   itinerary, users, agencies
	where  itinerary.user_id = users.id and itinerary.agency_id = agencies.id
	and    itinerary.id = ?
		`
	ormDb.Raw(queryForList, parentId).Find(&itineraries)

	return itineraries
}

func (m *ItineraryReportRepository) GetChildrenItineraryList(id int) []*ItineraryReport {

	ormDb := m.GetConnection()

	var itineraries []*ItineraryReport

	queryForList := `
    select itinerary.*, users.firstname, users.lastname, users.username as user_name, agencies.name as agency_name
    from   itinerary, users, agencies
	where  itinerary.user_id = users.id and itinerary.agency_id = agencies.id
	and    itinerary.original_itinerary_id = ?
		`
	ormDb.Raw(queryForList, id).Find(&itineraries)

	return itineraries
}
