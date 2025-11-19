package repository

import (
	"bytes"
	"database/sql"
	"roomres/utils"
	"strings"
	"time"
)

type ItineraryTemplate struct {
	Id int `gorm:"column:id" json:"id"`

	UserId    int `gorm:"column:user_id" json:"userId"`
	AgencyId  int `gorm:"column:agency_id" json:"agencyId"`
	ProfileId int `gorm:"column:profile_id" json:"profileId"`

	Name string `gorm:"column:name" json:"name"`
	Code string `gorm:"column:code" json:"code"`

	Status int `gorm:"column:status" json:"status"`

	DetailsJson string `gorm:"column:details" json:"-"`

	ItineraryDetails *ItineraryDetails `gorm:"-" json:"details"`

	Bookings           []*Booking         `gorm:"-" json:"-"`
	TransferBookings   []*TransferBooking `gorm:"-" json:"-"`
	AttractionBookings []*Booking         `gorm:"-" json:"-"`

	AllBookings []interface{} `gorm:"-" json:"allBookings,omitempty"`

	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`

	PaidAt utils.NullTime `gorm:"column:paid_at" json:"-"`
	HoldAt utils.NullTime `gorm:"column:hold_at" json:"-"`

	PayDeadline string `gorm:"-" json:"payDeadline"`

	FirstCheckIn utils.NullTime `gorm:"column:first_check_in" json:"first_check_in"`
	LastCheckIn  utils.NullTime `gorm:"column:last_check_in" json:"-"`

	CancellationDeadline utils.NullTime `gorm:"column:cancellation_deadline" json:"-"`

	AllowBookHold    bool   `gorm:"-" json:"allow_book_hold"`
	AllowDefer       bool   `gorm:"-" json:"allow_defer"`
	DeferPaymentDate string `gorm:"-" json:"defer_payment_date"`
	DeferDays        int    `gorm:"-" json:"defer_days"`

	NumHotels  int    `gorm:"column:num_hotels" json:"-"`
	HotelNames string `gorm:"column:hotel_names" json:"-"`

	FirstCheckInString string `gorm:"-" json:"firstCheckIn"`

	PaymentRef        string  `gorm:"column:payment_ref"`
	TotalChargeAmount float32 `gorm:"column:total_charge" json:"totalChargeAmount"`

	OriginalItineraryId sql.NullInt64 `gorm:"column:original_itinerary_id" json:"-"`

	PaymentMethods  []string `gorm:"-" json:"paymentMethods"`
	ProfileCurrency string   `gorm:"-" json:"profileCurrency"`

	LoyaltySpendInfo   *LoyaltySpendInfo   `gorm:"-" json:"loyaltySpendInfo"`
	LoyaltyEarningInfo *LoyaltyEarningInfo `gorm:"-" json:"loyaltyEarningInfo"`

	CloneWorkflowDetails sql.NullString `gorm:"column:clone_workflow_details"`
	CustomerDetails      sql.NullString `gorm:"column:customer_details"`

	TemplateAccessType   int            `gorm:"column:template_access_type"`
	TemplateAccessDetail sql.NullString `gorm:"column:template_access_details"`

	AgencyName    string `gorm:"column:agency_name"`
	AgentName     string `gorm:"column:agent_name"`
	Guid          string `gorm:"column:guid"`
	QuotaId       int    `gorm:"column:quota_id"`
	QuotaLogo     string `gorm:"column:quota_logo"`
	CustomerViews int    `gorm:"column:customer_views"`
	CustomerLikes int    `gorm:"column:customer_likes"`
}

type IBookingItineraryTemplateRepository interface {
	CheckTemplateName(templateName string, agencyId int) bool
	ListTemplates(agencyId int, itineraryCode string, templateAccessType int, userId int, agentsSeeAllBookings bool) []*ItineraryTemplate
	ListTemplatesDraft(agencyId int, itineraryCode string, userId int) []*ItineraryTemplate
}

type BookingItineraryTemplateRepository struct {
	BaseRepository
}

func NewBookingItineraryTemplateRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *BookingItineraryTemplateRepository {

	rep := &BookingItineraryTemplateRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *BookingItineraryTemplateRepository) CheckTemplateName(templateName string, agencyId int) bool {

	ormDb := m.GetConnection()

	var itinerary *Itinerary = &Itinerary{}

	notFound := ormDb.Where("code=? and agency_id=? and status=113", strings.ToUpper(templateName), agencyId).First(itinerary).RecordNotFound()

	if notFound {
		return true
	} else {
		return false
	}
}

func (m *BookingItineraryTemplateRepository) ListTemplates(agencyId int, itineraryCode string, templateAccessType int, userId int, agentsSeeAllBookings bool) []*ItineraryTemplate {

	ormDb := m.GetConnection()

	var itineraries []*ItineraryTemplate

	var query bytes.Buffer
	var args []interface{}

	query.WriteString(
		`select t1.*, t2.name as agency_name, concat(t3.firstname, ' ', t3.lastname) as agent_name, 
				t4.quota_guid as guid, t4.id as quota_id, t4.quota_details->>'AgencyLogo' as quota_logo, t4.customer_likes, t4.customer_views
		from itinerary t1 left outer join itinerary_quota t4 on t4.itinerary_id=t1.id and t4.agency_id=? and t4.is_default=true, 
			 agencies t2, users t3
		where t2.id = ?
		and   t1.user_id = t3.id
		and   t1.status=113`)
	args = append(args, agencyId)
	args = append(args, agencyId)

	if templateAccessType == 0 {
		query.WriteString(" and t1.template_access_type = 0")
	} else {
		query.WriteString(" and t1.template_access_type in (1,2,3)")
	}
	if templateAccessType == 0 && agencyId > 0 {
		query.WriteString(" and t1.agency_id = ? ")
		args = append(args, agencyId)

	}

	if !agentsSeeAllBookings {
		query.WriteString(" and t4.shared_user_id = ? ")
		args = append(args, userId)
	}

	itineraryCode = strings.Trim(itineraryCode, " ")
	if itineraryCode != "" {
		query.WriteString(` and (upper(t1.code) like ? 
		or ((select count(*) from json_array_elements(hotel_names)) > 0 
			and (select count(*) from json_array_elements(hotel_names) t1 where upper(t1.value::text) like ?) > 0))`)
		args = append(args, "%"+strings.ToUpper(itineraryCode)+"%")
		args = append(args, "%"+strings.ToUpper(itineraryCode)+"%")
	}
	query.WriteString(" order by t1.created_at desc")
	ormDb.Raw(query.String(), args...).Find(&itineraries)

	return itineraries
}

func (m *BookingItineraryTemplateRepository) ListTemplatesDraft(agencyId int, itineraryCode string, userId int) []*ItineraryTemplate {

	ormDb := m.GetConnection()

	var itineraries []*ItineraryTemplate

	var query bytes.Buffer
	var args []interface{}

	query.WriteString(
		`select t1.*, t2.name as agency_name, concat(t3.firstname, ' ', t3.lastname) as agent_name
		from itinerary t1, agencies t2, users t3
		where t1.agency_id = t2.id and t2.id = ?
		and   t1.user_id=?
		and   t1.user_id = t3.id
		and   t1.status=115`)
	args = append(args, agencyId)
	args = append(args, userId)

	itineraryCode = strings.Trim(itineraryCode, " ")
	if itineraryCode != "" {
		query.WriteString(` and (upper(t1.code) like ? 
		or ((select count(*) from json_array_elements(hotel_names)) > 0 
			and (select count(*) from json_array_elements(hotel_names) t1 where upper(t1.value::text) like ?) > 0))`)
		args = append(args, "%"+strings.ToUpper(itineraryCode)+"%")
		args = append(args, "%"+strings.ToUpper(itineraryCode)+"%")
	}
	query.WriteString(" order by t1.created_at desc")
	ormDb.Raw(query.String(), args...).Find(&itineraries)

	return itineraries
}
