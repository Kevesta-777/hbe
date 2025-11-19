package repository

import (
	"bytes"
	"fmt"
	"roomres/api/model"
	. "roomres/api/model"
	"strconv"
	"strings"
	"time"

	. "github.com/ahmetb/go-linq"

	"github.com/jinzhu/gorm"
)

const (
	USER_STATUS_PENDING     int = 0
	USER_STATUS_APPROVED    int = 1
	USER_STATUS_INVITED     int = 2
	USER_STATUS_DELETED     int = 5
	USER_STATUS_DEACTIVATED int = 10
)

type AgencyRepository struct {
	BaseRepository
}

func NewAgencyRepository(db *gorm.DB) *AgencyRepository {
	rep := &AgencyRepository{}
	rep.Db = db
	return rep
}

func (m *AgencyRepository) RegisterForPaymentReset(request *model.AgencyPaymentResetRequest) *model.AgencyPaymentReset {
	agencyPaymentReset := &model.AgencyPaymentReset{}
	db := m.GetConnection()

	resetDisabledAt := time.Now()
	if request.ResetFlag == true {
		db.Table("agency_payment_reset").Where(model.AgencyPaymentReset{AgencyId: request.AgencyId}).Assign(model.AgencyPaymentReset{ResetDisabledAt: resetDisabledAt}).FirstOrCreate(agencyPaymentReset)
	} else {
		db.Table("agency_payment_reset").Where("agency_id = ?", request.AgencyId).Update("reset_disabled_at", nil)
	}

	return agencyPaymentReset
}

func (m *AgencyRepository) FindAgencies(searchItem *AgencySearch) (agencies []*Agency, count int, err error) {
	db := m.GetConnection()

	query := &bytes.Buffer{}

	queryStr := searchItem.Query
	offset := searchItem.Offset
	limit := searchItem.Limit

	if limit == 100000 {
		limit = 100
	}

	profileId := searchItem.FilterList.ProfileId
	affiliateProfileId := searchItem.FilterList.AffiliateProfileId
	status := searchItem.FilterList.Status
	acquisitionSourceId := searchItem.FilterList.AcquisitionSourceId
	countryState := searchItem.FilterList.CountryState

	res := db.Model(&Agency{})

	res = res.Select(`agencies.*, ` +
		`(select users.username as lead_agent from users where users.agency_id = agencies.id and (users.role = 'admin' or users.role = 'agent-admin') limit 1), ` +
		`agency_payment_reset.agency_id as agency_id, agency_payment_reset.reset_disabled_at as reset_disabled_at, agency_type.agency_type as agencytype, ` +
		`(select count(*) agent_counts from users where users.agency_id = agencies.id), affiliate_profile.name as affilateprofile, agencies_stats.num_bookings_3months as num_bookings_3months`).
		Joins(`left join agency_payment_reset on agency_payment_reset.agency_id = agencies.id left join agency_type on agency_type.agency_type_id = agencies.agency_type_id ` +
			`left join affiliate_profile on affiliate_profile.id = agencies.affiliate_profile_id ` +
			`left outer join agencies_stats on agencies_stats.agency_id = agencies.id`)

	whereStr := ""
	var args []interface{}

	queryInt, err := strconv.ParseInt(queryStr, 10, 64)

	if err == nil {
		query.WriteString("agencies.id = ?")
		args = append(args, queryInt)
	} else {
		if queryStr != "" {
			queryTrimmed := strings.TrimSpace(queryStr)
			querySplit := strings.Fields(queryTrimmed)
			queryPercents := strings.Join(querySplit, "%")
			query.WriteString("agencies.name ilike ?")
			args = append(args, "%"+queryPercents+"%")
		} else {
			if profileId > 0 {
				query.WriteString("agencies.profile_id = ?")
				args = append(args, profileId)
			} else {
				query.WriteString("1=1")
			}
			if affiliateProfileId > 0 {
				query.WriteString(" and ")
				query.WriteString("agencies.affiliate_profile_id = ?")
				args = append(args, affiliateProfileId)
			}
			if status >= 0 {
				query.WriteString(" and ")
				query.WriteString("agencies.status = ?")
				args = append(args, status)
			}
			if acquisitionSourceId > 0 {
				query.WriteString(" and ")
				query.WriteString("agencies.acquisition_source_id = ?")
				args = append(args, acquisitionSourceId)
			}
			if countryState != "" {
				query.WriteString(" and ")
				query.WriteString("agencies.state = ?")
				args = append(args, countryState)
			}
		}
	}

	whereStr = fmt.Sprintf("%s", query.String())

	err = res.Where(whereStr, args...).Count(&count).Error

	if err == nil {
		if count > 0 {
			err = res.Order("agencies.id DESC").Limit(limit).Offset(offset).Where(whereStr, args...).Find(&agencies).Error
		} else {
			if queryStr != "" {
				query = &bytes.Buffer{}
				args = []interface{}{}
				query.WriteString("to_tsvector('english', agencies.id || ' ' ||  agencies.name) @@ to_tsquery('english', ?)")
				whereStr = fmt.Sprintf("%s", query.String())

				err = res.Where(whereStr, queryStr).Count(&count).Error
				if count > 0 && err == nil {
					err = res.Order("agencies.id DESC").Limit(limit).Offset(offset).Where(whereStr, queryStr).Find(&agencies).Error
				}
			} else {
				return nil, 0, nil
			}
		}
	}

	return
}

func (m *AgencyRepository) FindAllAgencies() (agencies []*Agency, count int, err error) {
	db := m.GetConnection()

	err = db.Model(&Agency{}).Count(&count).Error
	fmt.Printf("count=%d\n", count)
	if err == nil {
		err = db.Order("id").Find(&agencies).Error
	}
	return
}

func (m *AgencyRepository) FindAllAgenciesShort() (agencies []*AgencyShort, count int, err error) {
	db := m.GetConnection()

	err = db.Model(&AgencyShort{}).Count(&count).Error
	fmt.Printf("count=%d\n", count)
	if err == nil {
		err = db.Raw(`
		select id, status, profile_id, name from agencies order by id
		`).Find(&agencies).Error
	}
	return
}

func (m *AgencyRepository) FindAllAgencyType() (agencyTypes []*AgencyType, count int, err error) {
	db := m.GetConnection()

	err = db.Table("agency_type").Model(&AgencyType{}).Count(&count).Error
	fmt.Printf("count=%d\n", count)
	if err == nil {
		err = db.Table("agency_type").Order("sort_order").Find(&agencyTypes).Error
	}
	return
}

func (m *AgencyRepository) FindAllAgencyBuyingGroups() (agencyBuyingGroup []*AgencyBuyingGroup, err error) {
	db := m.GetConnection()
	if err == nil {
		err = db.Table("agency_buying_group").Order("id").Find(&agencyBuyingGroup).Error
	}
	return
}

func (m *AgencyRepository) FindAllMarketingChannels() (marketingChannel []*MarketingChannel, err error) {
	db := m.GetConnection()
	if err == nil {
		err = db.Table("marketing_channel").Order("id").Find(&marketingChannel).Error
	}
	return
}

func (m *AgencyRepository) GetTotalAgenciesCount(name string) (count int, err error) {
	db := m.GetConnection()
	err = db.Model(&Agency{}).Where(`name like ?`, "%"+name+"%").Count(&count).Error
	return
}
func (m *AgencyRepository) Find(id int) (agency *Agency, err error) {
	db := m.GetConnection()

	res := db.Model(&Agency{})

	res = res.Select(`agencies.*, (agencies.settings::json->>'logo')::json->>'url' as logo_url, 
		agency_payment_reset.agency_id as agency_id, array_to_json(array[agencies.settings::json->'referral'])->>0 as referral, 
		agency_payment_reset.reset_disabled_at as reset_disabled_at, affiliate_profile.name as affilateprofile`).
		Joins("left join agency_payment_reset on agency_payment_reset.agency_id = agencies.id left join affiliate_profile on affiliate_profile.id = agencies.affiliate_profile_id")

	u := &Agency{}
	err = res.First(u, id).Error
	return u, err
}

func (m *AgencyRepository) Create(agency *AgencyForWrite) (err error) {
	db := m.GetConnection()
	err = db.Table("agencies").Create(agency).Error
	return
}

func (m *AgencyRepository) Update(agency *AgencyForWrite) (err error) {
	db := m.GetConnection()
	err = db.Table("agencies").Save(agency).Error
	return
}

func (m *AgencyRepository) UpdatePoaData(agency *AgencyPoaData) (err error) {
	db := m.GetConnection()
	err = db.Table("agencies").Save(agency).Error
	return
}

func (m *AgencyRepository) UpdateAgencyOperationSetting(agency *AgencyForWrite) (err error) {
	db := m.GetConnection()
	err = db.Table("agencies").Where("id = ?", agency.Id).Update("agency_settings", agency.AgencySettings).Error
	return
}

func (m *AgencyRepository) GetCreditLimitReport(profileId string) []*CreditLimitReportRecordFromDB {

	db := m.GetConnection()
	var reports []*CreditLimitReportRecordFromDB
	db.Raw(creditlimitreport, profileId).Scan(&reports)
	return reports
}

func (m *AgencyRepository) UpdateAgencyPaymentDetail(agencyForWritePaymentDetail *AgencyForWritePaymentDetail) (err error) {
	db := m.GetConnection()
	err = db.Table("agencies").Save(agencyForWritePaymentDetail).Error
	return
}

func (m *AgencyRepository) Delete(id int) (err error) {
	db := m.GetConnection()
	u := &Agency{}
	err = db.First(u, id).Error
	err = db.Delete(u).Error
	return
}

func (m *AgencyRepository) EmailIsAvailable(agencyId int, emails []string) (statuses [][]string) {
	db := m.GetConnection()

	for i := range emails {

		emails[i] = strings.ToLower(emails[i])
	}

	var emailStatuses []*EmailStatus

	q := `
		select u.id, u.email, u.username, u.agency_id, u.status, a.name as agencyname from users u join agencies a on u.agency_id = a.id
			where lower(u.email) in (%s) 
			or lower(u.username) in (%s)
		`
	es := []string{}
	for _, email := range emails {
		es = append(es, `'`+email+`'`)
	}
	s := strings.Join(es, ",")
	q = fmt.Sprintf(q, s, s)

	db.Raw(q).Find(&emailStatuses)
	var status string
	newEmailStatuses := [][]string{}
	for _, email := range emails {
		if item := From(emailStatuses).Where(func(item interface{}) bool {
			return (item.(*EmailStatus).Email == email || item.(*EmailStatus).Username == email)
		}).First(); item != nil {
			if item.(*EmailStatus).AgencyId == agencyId {
				if item.(*EmailStatus).Status == USER_STATUS_DEACTIVATED {
					status = "DEACTIVATED"
				} else {
					status = "AVAILABLE"
				}
			} else {
				status = fmt.Sprintf("ANOTHER AGENCY : <%d> / <%s>", item.(*EmailStatus).AgencyId, item.(*EmailStatus).Agencyname)
			}
			st := []string{}
			st = append(st, strconv.Itoa(item.(*EmailStatus).UserId))
			st = append(st, email)
			st = append(st, status)
			newEmailStatuses = append(newEmailStatuses, st)
		} else {
			status = "NOT FOUND"
			st := []string{}
			st = append(st, "-1")
			st = append(st, email)
			st = append(st, status)
			newEmailStatuses = append(newEmailStatuses, st)
		}
	}

	return newEmailStatuses
}

func (m *AgencyRepository) DeactiveAvailableAgent(agencyId int, userIds []int) []*User {
	db := m.GetConnection()

	var users []*User

	q := `
		update users set status = 10 where id in (?) and agency_id = ? 
		`
	u := `
		select * from users where id in (?) and agency_id = ?
		`

	if err := db.Raw(q, userIds, agencyId).Scan(&users).Error; err != nil {
		return nil
	}

	db.Raw(u, userIds, agencyId).Find(&users)

	return users
}
