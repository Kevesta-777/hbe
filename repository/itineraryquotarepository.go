package repository

import (
	"strings"
	"time"
)

type ItineraryQuota struct {
	Id               int         `gorm:"primary_key;column:id" json:"id"`
	ItineraryId      int         `gorm:"column:itinerary_id"`
	AgencyId         int         `gorm:"column:agency_id"`
	UserId           int         `gorm:"column:user_id"`
	QuotaDetailsJson string      `gorm:"column:quota_details"  json:"-"`
	QuotaDetails     interface{} `gorm:"-" json:"quotaDetails"`
	QuotaGuid        string      `gorm:"column:quota_guid"`
	CustomerViews    int         `gorm:"column:customer_views"`
	CustomerLikes    int         `gorm:"column:customer_likes"`
	IsDefault        bool        `gorm:"column:is_default"`
	SharedUserId     int         `gorm:"column:shared_user_id"`
	CustomizeStep    int         `gorm:"column:customize_step"`
	CreatedAt        time.Time   `gorm:"column:created_at"`
	UpdatedAt        time.Time   `gorm:"column:updated_at"`
}

type ItineraryQuotaSearch struct {
	Id               int         `gorm:"primary_key;column:id" json:"id"`
	Guid             string      `gorm:"column:quota_guid" json:"guid"`
	ItineraryId      int         `gorm:"column:itinerary_id"`
	AgencyId         int         `gorm:"column:agency_id"`
	UserId           int         `gorm:"column:user_id"`
	CustomerLikes    int         `gorm:"column:customer_likes"`
	CustomerViews    int         `gorm:"column:customer_views"`
	QuotaDetailsJson string      `gorm:"column:quota_details"  json:"-"`
	QuotaDetails     interface{} `gorm:"-" json:"quotaDetails"`
	Code             string      `gorm:"column:code"`
	ItineraryStatus  int         `gorm:"column:status"`
	ItineraryName    string      `gorm:"column:itinerary_name"`
	CustomerName     string      `gorm:"column:customer_name"`
	PackageName      string      `gorm:"column:package_name"`
	Total            float32     `gorm:"column:total_charge"`
	AgencyName       string      `gorm:"column:agency_name"`
}

type ItineraryQuotaCount struct {
	Count int `gorm:"column:quotes_count"`
}

func (m *ItineraryQuota) TableName() string {
	return "itinerary_quota"
}

type IItineraryQuotaRepository interface {
	Get(id int) *ItineraryQuota
	GetByGuid(guid string) *ItineraryQuota
	HasDefaultQuota(itineraryId int, agencyId int) bool
	UpdateDefaultQuota(quoteId, itineraryId, agencyId int) error
	UpdateDefaultQuotaByUser(quoteId, itineraryId, agencyId, userId int) error
	UpdateViewCount(id int, viewCount int)
	Like(guid string) bool
	Save(data *ItineraryQuota) *ItineraryQuota
	Search(query string, limit int, offset int, agencyId int, userId int, searchType int, agentsSeeAllBookings bool) ([]*ItineraryQuotaSearch, int)
	GetDefaultQuota(itineraryId int, agencyId int) *ItineraryQuota
}

type ItineraryQuotaRepository struct {
	BaseRepository
}

func NewItineraryQuotaRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ItineraryQuotaRepository {

	rep := &ItineraryQuotaRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ItineraryQuotaRepository) Save(data *ItineraryQuota) *ItineraryQuota {

	ormDb := m.GetConnection()

	if data.Id == 0 {

		ormDb.Create(data)
	} else {

		ormDb.Save(data)
	}

	return data
}

func (m *ItineraryQuotaRepository) UpdateViewCount(id int, viewCount int) {

	ormDb := m.GetConnection()

	ormDb.Exec(`update itinerary_quota set customer_views = ? where id=?`, viewCount, id)
}

func (m *ItineraryQuotaRepository) Like(guid string) bool {

	ormDb := m.GetConnection()

	err := ormDb.Exec(`update itinerary_quota set customer_likes = 1 where quota_guid=?`, guid).Error
	if err != nil {
		return false
	}

	return true
}

func (m *ItineraryQuotaRepository) Get(id int) *ItineraryQuota {

	ormDb := m.GetConnection()

	var ret *ItineraryQuota = &ItineraryQuota{}

	notFound := ormDb.Where(id).First(ret).RecordNotFound()

	if notFound {
		return nil
	} else {
		return ret
	}
}

func (m *ItineraryQuotaRepository) GetByGuid(guid string) *ItineraryQuota {

	ormDb := m.GetConnection()

	var ret *ItineraryQuota = &ItineraryQuota{}

	notFound := ormDb.Where("quota_guid=?", guid).First(ret).RecordNotFound()

	if notFound {
		return nil
	} else {
		return ret
	}
}

func (m *ItineraryQuotaRepository) Search(query string, limit int, offset int, agencyId int, userId int, searchType int, agentsSeeAllBookings bool) ([]*ItineraryQuotaSearch, int) {
	ormDb := m.GetConnection()

	var quotes []*ItineraryQuotaSearch
	var quotesCount ItineraryQuotaCount
	var args []interface{}

	queryForList := `
	select t2.*, t1.code, t1.name as itinerary_name, t1.status, t1.total_charge,
		   t3.name as agency_name, t4.firstname||' '||t4.lastname as customer_name
	from   itinerary t1, itinerary_quota t2, agencies t3, users t4,
			(select t1.code, max(t2.id) max_id
			from   itinerary t1, itinerary_quota t2
			where t1.id = t2.itinerary_id and t2.agency_id=?
			group by t1.code
			order by max_id desc) t5
	where t3.id=? and t2.agency_id = t3.id and t1.id = t2.itinerary_id and t2.user_id = t4.id and t5.code = t1.code  
	and (t1.code like ? or t1.name like ? or 'Q'||t2.id::varchar(255) like ? or upper(t1.name) like ?)
	`
	queryForCount := `
    select count(*) as quotes_count
	from   itinerary t1, itinerary_quota t2, agencies t3, users t4,
			(select t1.code, max(t2.id) max_id
			from   itinerary t1, itinerary_quota t2
			where t1.id = t2.itinerary_id and t2.agency_id=?
			group by t1.code
			order by max_id desc) t5
	where t3.id = ? and t2.agency_id = t3.id and t1.id = t2.itinerary_id and t2.user_id = t4.id and t5.code = t1.code 
	and (t1.code like ? or t1.name like ? or 'Q'||t2.id::varchar(255) like ? or upper(t1.name) like ?)
	`

	args = append(args, agencyId)
	args = append(args, agencyId)
	args = append(args, "%"+strings.ToUpper(query)+"%")
	args = append(args, "%"+strings.ToUpper(query)+"%")
	args = append(args, "%"+strings.ToUpper(query)+"%")
	args = append(args, "%"+strings.ToUpper(query)+"%")

	if searchType == 2 { //itinerary quota
		queryForList += " and t1.status in (0, 1, 2, 3, 4, 5, 6, 7) "
		queryForCount += " and t1.status in (0, 1, 2, 3, 4, 5, 6, 7) "
	} else if searchType == 3 { //template quota
		queryForList += " and t1.status in (113, 115, 116, 117) "
		queryForCount += " and t1.status in (113, 115, 116, 117) "
	}

	if agentsSeeAllBookings == false {
		queryForList += " and t2.user_id=? "
		queryForCount += " and t2.user_id=? "
		args = append(args, userId)
	}

	ormDb.Raw(queryForCount, args...).First(&quotesCount)

	queryForList = queryForList + ` order by t5.max_id desc, t2.id desc limit ? offset ?`
	args = append(args, limit)
	args = append(args, offset)

	// fmt.Println("queryForList", queryForList)

	ormDb.Raw(queryForList, args...).Find(&quotes)

	return quotes, quotesCount.Count
}

func (m *ItineraryQuotaRepository) HasDefaultQuota(itineraryId int, agencyId int) bool {

	ormDb := m.GetConnection()

	var ret *ItineraryQuota = &ItineraryQuota{}

	notFound := ormDb.Where("itinerary_id=? and agency_id=? and is_default", itineraryId, agencyId).First(ret).RecordNotFound()

	if notFound {
		return false
	} else {
		return true
	}
}

func (m *ItineraryQuotaRepository) GetDefaultQuota(itineraryId int, agencyId int) *ItineraryQuota {

	ormDb := m.GetConnection()

	var ret *ItineraryQuota = &ItineraryQuota{}

	notFound := ormDb.Where("itinerary_id=? and agency_id=? and is_default", itineraryId, agencyId).First(ret).RecordNotFound()

	if notFound {
		return nil
	} else {
		return ret
	}
}

func (m *ItineraryQuotaRepository) UpdateDefaultQuota(quoteId, itineraryId, agencyId int) error {

	ormDb := m.GetConnection()

	t := ormDb.Begin()

	err := t.Exec(
		`update itinerary_quota set is_default = false where itinerary_id = ? and agency_id = ?`,
		itineraryId, agencyId)

	if err.Error != nil {
		return err.Error
	}

	err = t.Exec(
		`update itinerary_quota set is_default = true where itinerary_id = ? and agency_id = ? and id = ?`,
		itineraryId, agencyId, quoteId)

	if err.Error == nil {
		t.Commit()
	}

	return err.Error
}

func (m *ItineraryQuotaRepository) UpdateDefaultQuotaByUser(quoteId, itineraryId, agencyId, userId int) error {

	ormDb := m.GetConnection()

	t := ormDb.Begin()

	err := t.Exec(
		`update itinerary_quota set is_default = false where itinerary_id = ? and agency_id = ? and shared_user_id = ?`,
		itineraryId, agencyId, userId)

	if err.Error != nil {
		return err.Error
	}

	err = t.Exec(
		`update itinerary_quota set is_default = true where id = ?`, quoteId)

	if err.Error == nil {
		t.Commit()
	}

	return err.Error
}
