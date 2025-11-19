package repository

import (
	"bytes"
	"database/sql"
	"fmt"
	"roomres/utils"
	"sort"
	"strings"
	"time"
)

const (
	EnettCode      string = "enett"
	CreditCardCode string = "cc"
	PayOnAccount   string = "poa"
)

type ItineraryBookingRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	ItineraryId int `json:"itineraryId"`
	BookingId   int `json:"bookingId"`
}

type ItineraryVoucherRequest struct {
	ItineraryId int `json:"itineraryId"`
}

type ItineraryFilterRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	Status int `json:"status"`
}

type ItineraryFilterResponse struct {
	Itineraries []*Itinerary `json:"itineraries"`
}

type ItineraryRequest struct {
	AgencyId        int     `json:"agencyId"`
	UserId          int     `json:"userId"`
	AgentBookingFee float32 `json:"agentBookingFee"`
	ItineraryId     int     `json:"itineraryId"`

	PaymentMethodId int    `json:"ccId"`
	Token           string `json:"stripeToken"`
	PaymentIntentId string `json:"paymentIntentId"`

	PaymentType string `json:"paymentType"`
	AcceptEnett string `json:"acceptEnett"`

	Hold           bool `json:"hold"`
	CreateHold     bool `json:"-"`
	IsCustomerHold bool `json:"-"`

	PointsToUse float32 `json:"pointsToUse"`

	DepositRequired  bool `json:"depositRequired"`
	IsFullPayment    bool `json:"isFullPayment"` //only valid in deposit mode
	SecondaryPayment bool `json:"secondaryPayment"`

	DoNotChargeFirstNonRefundable bool `json:"doNotChargeFirstNonRefundable"`

	CCType     string `json:"ccType"`
	CCNumber   string `json:"ccNumber"`
	CCName     string `json:"ccName"`
	CCExpMonth string `json:"ccExpMonth"`
	CCExpYear  string `json:"ccExpYear"`
	Cvv        string `json:"cvv"`

	CheckUserExpectation             bool    `json:"-"`
	UserExpectedTotal                float32 `json:"-"`
	UserExpectedCancellationDeadline string  `json:"-"`
}

type ConfirmSingleBookingRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	ItineraryId int `json:"itineraryId"`
	BookingId   int `json:"bookingId"`
}

type BookingConfirmRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	ItineraryId int `json:"itineraryId"`
	BookingId   int `json:"bookingId"`
}

type NewPriceInfo struct {
	BookingId     int     `json:"bookingId"`
	ProductTypeId int     `json:"productTypeId"`
	BookingTotal  float32 `json:"bookingTotal"`
}

func (m *ItineraryRequest) AcceptedEnett() bool {
	return strings.ToLower(m.AcceptEnett) == "on"
}

func (m *ItineraryRequest) IsEnett() bool {
	return strings.ToLower(m.PaymentType) == EnettCode
}

func (m *ItineraryRequest) IsCC() bool {
	return strings.ToLower(m.PaymentType) == CreditCardCode
}

func (m *ItineraryRequest) IsPayOnAccount() bool {
	return strings.ToLower(m.PaymentType) == PayOnAccount
}

type ItineraryRefreshResponse struct {
	ItineraryId int `json:"itineraryId"`

	Bookings []*Booking `json:"bookings"`
}

type ItineraryCreationRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	ExpiredBookingId     int             `json:"expiredBookingId"`
	Itinerary            *Itinerary      `json:"itinerary"`
	BookingRequest       *BookingRequest `json:"bookingRequest"`
	UseTemplate          bool            `json:"useTemplate"`
	TopRoomCategoryIndex int             `json:"topRoomCategoryIndex"`

	ActionId         string `json:"actId"`
	StrategyGroupId  int    `json:"strategyGroupId"`
	StrategyGroupIds string `json:"strategyGroupIds"`
}

type BookingRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	HotelId    int     `json:"hotelId"`
	ProviderId int     `json:"provider"`
	Total      float32 `json:"total"`
	BookingId  int     `json:"bookingId"`

	CancellationDeadline string `json:"cancellationDeadline"`

	ItineraryId int `json:"itineraryId"`

	DateFrom string `json:"dateFrom"`
	DateTo   string `json:"dateTo"`

	RoomId       string `json:"roomId"`
	RoomRateCode string `json:"roomRateCode"`

	Accept    string `json:"accept"`
	AcceptPkg string `json:"accept_pkg"`

	CCId       int    `json:"ccId"`
	CCType     string `json:"ccType"`
	CCNumber   string `json:"ccNumber"`
	CCName     string `json:"ccName"`
	CCExpMonth string `json:"ccExpMonth"`
	CCExpYear  string `json:"ccExpYear"`
	Cvv        string `json:"cvv"`

	Rooms []*ItineraryRoom `json:"rooms"`

	SpecialRequest       string  `json:"specialRequest"`
	BookingGroupCode     string  `json:"bookingGroupCode"`
	HotelExternalCode    string  `json:"hotelExternalCode"`
	GuestTotalPrice      float32 `json:"guestTotalPrice"`
	UseTemplate          bool    `json:"useTemplate"`
	TopRoomCategoryIndex int     `json:"topRoomCategoryIndex"`

	ActionId         string `json:"actId"`
	StrategyGroupId  int    `json:"strategyGroupId"`
	StrategyGroupIds string `json:"strategyGroupIds"`

	CustomerPan string `json:"customerPan"`
}

type UpsellInfo struct {
	MerchPageId int `json:"merchPageId"`
}

const (
	ItineraryStatusCreated                   = 0
	ItineraryStatusConfirmed                 = 1
	ItineraryStatusNew                       = 2
	ItineraryStatusDeleted                   = 3
	ItineraryStatusExpired                   = 4
	ItineraryStatusHold                      = 5
	ItineraryStatusDeferred                  = 6
	ItineraryStatusNewDeferred               = 7
	ItineraryStatusCancelled                 = 10
	ItineraryStatusTemplate                  = 113
	ItineraryStatusTemplateDeleted           = 114
	ItineraryStatusTemplateDraft             = 115
	ItineraryStatusCustomerSelectedDates     = 116
	ItineraryStatusCustomerSubmitedSelection = 117
	ItineraryStatusDepositTaken              = 118
)

const (
	PaymentStatusUncaptured = 0
	PaymentStatusSuccessed  = 1
)

type IBookingSortValue interface {
	GetStartDate() time.Time
}

type IProductType interface {
	GetProductType() int
}

type Itinerary struct {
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
	CarRentalBookings  []*Booking         `gorm:"-" json:"-"`
	MultiTourBookings  []*Booking         `gorm:"-" json:"-"`

	AllBookings []interface{} `gorm:"-" json:"allBookings,omitempty"`

	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`

	PaidAt          utils.NullTime `gorm:"column:paid_at" json:"-"`
	SecondaryPaidAt utils.NullTime `gorm:"column:secondary_paid_at" json:"-"`
	HoldAt          utils.NullTime `gorm:"column:hold_at" json:"-"`
	IsCustomerHold  bool           `gorm:"column:is_customer_hold" json:"is_customer_hold"`

	PayDeadline string `gorm:"-" json:"payDeadline"`

	FirstCheckIn utils.NullTime `gorm:"column:first_check_in" json:"first_check_in"`
	LastCheckIn  utils.NullTime `gorm:"column:last_check_in" json:"-"`

	CancellationDeadline utils.NullTime `gorm:"column:cancellation_deadline" json:"-"`

	//Refundable bool `gorm:"-" json:"refundable"`
	AllowBookHold    bool   `gorm:"-" json:"allow_book_hold"`
	AllowDefer       bool   `gorm:"-" json:"allow_defer"`
	DeferPaymentDate string `gorm:"-" json:"defer_payment_date"`
	DeferDays        int    `gorm:"-" json:"defer_days"`

	NumHotels  int    `gorm:"column:num_hotels" json:"-"`
	HotelNames string `gorm:"column:hotel_names" json:"-"`

	FirstCheckInString string `gorm:"-" json:"firstCheckIn"`
	//LastCheckOut string `gorm:"-" json:"lastCheckOut"`

	//NumOfHotelsMsg string `gorm:"-" json:"numOfHotelsMsg"`

	//HotelNames string `gorm:"-" json:"hotelNames"`

	//Total float32 `gorm:"-" json:"total"`

	PaymentRef          string `gorm:"column:payment_ref"`
	SecondaryPaymentRef string `gorm:"column:secondary_payment_ref"`

	// PaymentStatus     int     `gorm:"column:payment_status"`
	TotalChargeAmount float32 `gorm:"column:total_charge" json:"totalChargeAmount"`

	OriginalItineraryId sql.NullInt64 `gorm:"column:original_itinerary_id" json:"-"`

	PaymentMethods     []string            `gorm:"-" json:"paymentMethods"`
	ProfileCurrency    string              `gorm:"-" json:"profileCurrency"`
	AgentBookingFee    float32             `gorm:"column:agent_booking_fee" json:"agentBookingFee"`
	LoyaltySpendInfo   *LoyaltySpendInfo   `gorm:"-" json:"loyaltySpendInfo"`
	LoyaltyEarningInfo *LoyaltyEarningInfo `gorm:"-" json:"loyaltyEarningInfo"`

	CloneWorkflowDetails sql.NullString `gorm:"column:clone_workflow_details"`
	CustomerDetails      sql.NullString `gorm:"column:customer_details"`

	TemplateAccessType   int            `gorm:"column:template_access_type"`
	TemplateAccessDetail sql.NullString `gorm:"column:template_access_details"`

	TemplatePricing interface{} `gorm:"-" json:"templatePricing"`

	ActionId         string `gorm:"column:action_id" json:"-"`
	StrategyGroupId  int    `gorm:"column:strategy_group_id" json:"-"`
	StrategyGroupIds string `gorm:"column:strategy_group_ids" json:"-"`

	DsNoPayment bool `gorm:"-" json:"dsNoPayment"`
	//PaymentDetails string `gorm:"column:payment_details" json:"-"`

	DepositTotal        float32 `gorm:"column:deposit_total" json:"depositTotal"`
	DepositRequired     bool    `gorm:"column:deposit_required" json:"depositRequired"`
	FullPaymentDeadline string  `gorm:"-" json:"fullPaymentDeadline"`

	UpsellInfo             *UpsellInfo    `gorm:"-" json:"upsellInfo"`
	EventSchedule          *EventSchedule `gorm:"-" json:"eventSchedule"`
	CreditLimit            *CreditLimit   `gorm:"-" json:"creditLimit"`
	PayByDate              utils.NullTime `gorm:"column:pay_by_date" json:"-"`
	PayByDateDisplay       string         `gorm:"-" json:"payByDateDisplay"`
	RequestedPaymentMethod string         `gorm:"column:requested_payment_method"`
	PayInDays              int            `gorm:"-" json:"payInDays"`
}

func (m *Itinerary) TableName() string {
	return "itinerary"
}

func (m *Itinerary) IsSingleHotelBooking() bool {
	return len(m.Bookings) == 1 &&
		len(m.TransferBookings) == 0 &&
		len(m.AttractionBookings) == 0 &&
		len(m.CarRentalBookings) == 0 &&
		len(m.MultiTourBookings) == 0
}

func (m *Itinerary) IsSingleNonRefundableHotelBooking() bool {
	return m.IsSingleHotelBooking() && m.Bookings[0].IsNonRefundable()
}

func (m *Itinerary) SortBookings() {

	allBookings := []interface{}{}

	for _, v := range m.Bookings {
		allBookings = append(allBookings, IBookingSortValue(v))
	}

	for _, v := range m.TransferBookings {
		allBookings = append(allBookings, IBookingSortValue(v))
	}

	for _, v := range m.AttractionBookings {
		allBookings = append(allBookings, IBookingSortValue(v))
	}

	for _, v := range m.CarRentalBookings {
		allBookings = append(allBookings, IBookingSortValue(v))
	}

	for _, v := range m.MultiTourBookings {
		allBookings = append(allBookings, IBookingSortValue(v))
	}

	m.AllBookings = SortAllBookings(allBookings)
}

func (m *Itinerary) IsTemplate() bool {
	return m.Status == ItineraryStatusTemplate
}

func (m *Itinerary) IsSharedTemplate(currentAgencyId int) bool {
	return m.IsTemplate() && m.AgencyId != currentAgencyId
}

type ItineraryBasic struct {
	Id int `gorm:"column:id" json:"id"`

	UserId    int `gorm:"column:user_id" json:"userId"`
	AgencyId  int `gorm:"column:agency_id" json:"agencyId"`
	ProfileId int `gorm:"column:profile_id" json:"profileId"`

	Name string `gorm:"column:name" json:"name"`
	Code string `gorm:"column:code" json:"code"`

	Status int `gorm:"column:status" json:"status"`
}

func (m *ItineraryBasic) TableName() string {
	return "itinerary"
}

func SortAllBookings(allBookings []interface{}) []interface{} {

	sort.Slice(allBookings, func(i, j int) bool {

		a := allBookings[i].(IBookingSortValue)
		b := allBookings[j].(IBookingSortValue)

		return a.GetStartDate().Before(b.GetStartDate())
	})

	return allBookings
}

type LoyaltyEarningInfo struct {
	EarnedPoints        float32 `gorm:"-" json:"earnedPoints"`
	PointsToAmountRatio float32 `gorm:"-" json:"pointsToAmountRatio"`
	PromotionId         int     `gorm:"-" json:"promotionId"`
	PromotionMessage    string  `gorm:"-" json:"promotionMessage"`
}

type LoyaltySpendInfo struct {
	AvailablePoints     float32 `gorm:"-" json:"availablePoints"`
	PointsToAmountRatio float32 `gorm:"-" json:"pointsToAmountRatio"`
}

type ItineraryDetails struct {
	Rooms []*ItineraryRoom `json:"rooms"`
}

type ItineraryRoom struct {
	Phone              string `json:"phone"`
	BedTypeId          string `json:"bedTypeId"`
	BedTypeDescription string `json:"bedTypeDescription"`
	SmokingPreference  string `json:"smokingPreference"`

	Guests []*ItineraryRoomGuest `json:"guests"`
}

type ItineraryRoomGuest struct {
	FirstName          string `json:"firstName"`
	LastName           string `json:"lastName"`
	ResidencyCountry   string `json:"country_residence_code"`
	NationalityCountry string `json:"country_nationality_code"`

	Type string `json:"type"`
	Age  int    `json:"age"`

	Title string `json:"title"`
}

func (m *ItineraryRoomGuest) FullName() string {

	return fmt.Sprintf("%s %s", m.FirstName, m.LastName)
}

type IBookingItineraryRepository interface {
	Get(id int) *Itinerary
	GetBasic(id int) *ItineraryBasic
	GetSecurity(id int) *ItinerarySecurity
	Save(itinerary *Itinerary) error
	ListByStatus(statues []int) []*Itinerary
	ListByStatusAndBookingStatus(itineraryStatuses []int, bookingStatuses []int) []*Itinerary
	ListByAgencyUserStatus(agencyId, userId int, statuses []int) []*Itinerary
	ListByItineraryCode(agencyId int, userId int, itineraryCode string, statues []int, itineraryType int) []*Itinerary
	ListByLeadCustomer(agencyId int, userId int, leadCustomer string, statues []int, itineraryType int) []*Itinerary
	CheckTemplateName(templateName string, agencyId int) bool
	ListTemplates(agencyId int, itineraryCode string, templateAccessType int) []*Itinerary
	UpdateStatus(itineraryId, status int) error
	ListItinerariesTemplates(agencyId int, itineraryCode string, userId int, agentsSeeAllBookings bool, searchType, offset, limit int) ([]*ItineraryTemplate, int)
	UpdateBookingStatusByItineraryId(itineraryId int, status int) error
	UpdatePaidTime(itineraryId int) error
	GetBnplItineraryList(currentDate string) []*Itinerary
	UpdateBnplBookingIsNotConfirmed(currentDate string, itineraryId int, BookingLists []*Booking) error
}

type BookingItineraryRepository struct {
	BaseRepository
}

func NewBookingItineraryRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *BookingItineraryRepository {

	rep := &BookingItineraryRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

/*

func (m *BookingItineraryRepository) Encode(itinerary *Itinerary) *Itinerary {

	b, err := json.Marshal(itinerary.Details)
	if err != nil {
		log.Print(err)
	} else {
		itinerary.DetailsJson = string(b)
	}

	return itinerary
}

func (m *BookingItineraryRepository) Decode(itinerary *Itinerary) *Itinerary {

	err := json.Unmarshal([]byte(itinerary.DetailsJson), &itinerary.Details)
	if err != nil {
		log.Print(err)
	}

	return itinerary
}*/

func (m *BookingItineraryRepository) Get(id int) *Itinerary {

	ormDb := m.GetConnection()

	var itinerary *Itinerary = &Itinerary{}

	notFound := ormDb.Where(id).First(itinerary).RecordNotFound()

	if notFound {
		return nil
	} else {
		return itinerary //m.Decode(itinerary)
	}
}

func (m *BookingItineraryRepository) GetBasic(id int) *ItineraryBasic {

	ormDb := m.GetConnection()

	var itineraryBasic = &ItineraryBasic{}

	notFound := ormDb.Where(id).First(itineraryBasic).RecordNotFound()

	if notFound {
		return nil
	} else {
		return itineraryBasic
	}
}

func (m *BookingItineraryRepository) Save(itinerary *Itinerary) error {

	ormDb := m.GetConnection()

	//m.Encode(itinerary)

	//fmt.Printf("details:  %s %v \n", itinerary.DetailsJson, itinerary.Details)

	var err error

	if itinerary.Id == 0 {

		err = ormDb.Create(itinerary).Error
	} else {

		err = ormDb.Save(itinerary).Error
	}

	return err
}

func (m *BookingItineraryRepository) ListByItineraryCode(agencyId int, userId int, itineraryCode string, statues []int, itineraryType int) []*Itinerary {

	ormDb := m.GetConnection()

	var itineraries []*Itinerary

	var query bytes.Buffer
	var args []interface{}

	query.WriteString("agency_id = ?")
	args = append(args, agencyId)

	itineraryCode = strings.Trim(itineraryCode, " ")
	if itineraryCode != "" {
		query.WriteString(" and ")
		query.WriteString("upper(code) = ?")
		args = append(args, itineraryCode)
	}

	if userId > 0 {
		if query.Len() > 0 {
			query.WriteString(" and ")
		}
		query.WriteString("user_id = ?")
		args = append(args, userId)
	}

	if query.Len() > 0 {
		query.WriteString(" and ")
	}
	query.WriteString("status in (?)")
	args = append(args, statues)

	if itineraryType == 5 { //ItineraryTypeEnumHeldByMeOnly
		query.WriteString(" and is_customer_hold = false ")
	} else if itineraryType == 6 {
		query.WriteString(" and is_customer_hold = true ")
	}

	fmt.Println("query", query.String())

	if query.Len() > 0 {
		ormDb.Limit(50).Where(query.String(), args...).Find(&itineraries)
	} else {
		ormDb.Limit(50).Find(&itineraries)
	}

	/*
		for _, itinerary := range itineraries {
			m.Decode(itinerary)
		}
	*/
	return itineraries
}

func (m *BookingItineraryRepository) ListByLeadCustomer(agencyId int, userId int, leadCustomer string, statues []int, itineraryType int) []*Itinerary {

	ormDb := m.GetConnection()

	var itineraries []*Itinerary

	var query bytes.Buffer
	var args []interface{}

	query.WriteString("agency_id = ?")
	args = append(args, agencyId)

	leadCustomer = strings.Trim(leadCustomer, " ")
	if leadCustomer != "" {
		query.WriteString(" and ")
		query.WriteString("upper(name) like ?")
		args = append(args, "%"+leadCustomer+"%")
	}

	if userId > 0 {
		if query.Len() > 0 {
			query.WriteString(" and ")
		}
		query.WriteString("user_id = ?")
		args = append(args, userId)
	}

	if query.Len() > 0 {
		query.WriteString(" and ")
	}
	query.WriteString("status in (?)")
	args = append(args, statues)

	if itineraryType == 5 { //ItineraryTypeEnumHeldByMeOnly
		query.WriteString(" and is_customer_hold = false ")
	} else if itineraryType == 6 {
		query.WriteString(" and is_customer_hold = true ")
	}

	if query.Len() > 0 {
		ormDb.Limit(50).Where(query.String(), args...).Find(&itineraries)
	} else {
		ormDb.Limit(50).Find(&itineraries)
	}

	/*
		for _, itinerary := range itineraries {
			m.Decode(itinerary)
		}
	*/
	return itineraries
}

func (m *BookingItineraryRepository) ListByAgencyUserStatus(agencyId, userId int, statuses []int) []*Itinerary {

	ormDb := m.GetConnection()

	var itineraries []*Itinerary

	var query bytes.Buffer
	var args []interface{}

	if agencyId > 0 {
		query.WriteString("agency_id = ?")
		args = append(args, agencyId)
	}

	if userId > 0 {
		if query.Len() > 0 {
			query.WriteString(" and ")
		}
		query.WriteString("user_id = ?")
		args = append(args, userId)
	}

	if len(statuses) > 0 {
		if query.Len() > 0 {
			query.WriteString(" and ")
		}
		query.WriteString("status in (?)")
		args = append(args, statuses)
	}

	if query.Len() > 0 {
		ormDb.Where(query.String(), args...).Find(&itineraries)
	} else {
		ormDb.Find(&itineraries)
	}

	/*
		for _, itinerary := range itineraries {
			m.Decode(itinerary)
		}
	*/
	return itineraries
}

func (m *BookingItineraryRepository) ListByStatus(statues []int) []*Itinerary {

	ormDb := m.GetConnection()

	var itineraries []*Itinerary

	ormDb.Where("status in (?)", statues).Find(&itineraries)

	return itineraries
}

func (m *BookingItineraryRepository) ListByStatusAndBookingStatus(itineraryStatuses []int, bookingStatuses []int) []*Itinerary {
	ormDb := m.GetConnection()

	var items []*Itinerary

	ormDb.Raw(
		`
			select i.*
			from itinerary i
				join
				(
					select distinct itinerary_id
					from bookings
					where status in (?)
				) b on i.id = b.itinerary_id
			where i.status in (?)
			`, bookingStatuses, itineraryStatuses).Find(&items)

	return items
}

func (m *BookingItineraryRepository) CheckTemplateName(templateName string, agencyId int) bool {

	ormDb := m.GetConnection()

	var itinerary *Itinerary = &Itinerary{}

	notFound := ormDb.Where("code=? and agency_id=? and status=113", strings.ToUpper(templateName), agencyId).First(itinerary).RecordNotFound()

	if notFound {
		return true
	} else {
		return false
	}
}

func (m *BookingItineraryRepository) ListTemplates(agencyId int, itineraryCode string, templateAccessType int) []*Itinerary {

	ormDb := m.GetConnection()

	var itineraries []*Itinerary

	var query bytes.Buffer
	var args []interface{}

	if templateAccessType == 0 {
		query.WriteString("status=113 and template_access_type = 0")
	} else {
		query.WriteString("status=113 and template_access_type in (1,2,3)")
	}

	if templateAccessType == 0 && agencyId > 0 {
		query.WriteString(" and agency_id = ?")
		args = append(args, agencyId)
	}

	itineraryCode = strings.Trim(itineraryCode, " ")
	if itineraryCode != "" {
		query.WriteString(" and ")
		query.WriteString("upper(code) like ?")
		args = append(args, "%"+strings.ToUpper(itineraryCode)+"%")
	}

	ormDb.Where(query.String(), args...).Find(&itineraries)

	return itineraries
}

func (m *BookingItineraryRepository) UpdateStatus(itineraryId, status int) error {
	ormDb := m.GetConnection()

	err := ormDb.Exec(`update itinerary set status = ? where id = ?`, status, itineraryId)

	if err.Error != nil {
		return err.Error
	}

	return nil
}

func (m *BookingItineraryRepository) ListItinerariesTemplates(agencyId int, itineraryCode string, userId int, agentsSeeAllBookings bool, searchType, offset, limit int) ([]*ItineraryTemplate, int) {

	ormDb := m.GetConnection()

	var itineraries []*ItineraryTemplate

	var query bytes.Buffer
	var queryForCount bytes.Buffer
	var args []interface{}

	query.WriteString(
		`select t1.*, t2.name as agency_name, concat(t3.firstname, ' ', t3.lastname) as agent_name, 
				t4.quota_guid as guid, t4.id as quota_id, t4.quota_details->>'AgencyLogo' as quota_logo, t4.customer_likes, t4.customer_views
		from itinerary t1 left outer join itinerary_quota t4 on t4.itinerary_id=t1.id and t4.agency_id=? and t4.is_default=true 
			 join agencies t2 on t1.agency_id = t2.id
			 join users t3 on t1.user_id = t3.id
		where t2.id = ? `)

	queryForCount.WriteString(
		`select count(*) as total_count
		from itinerary t1 left outer join itinerary_quota t4 on t4.itinerary_id=t1.id and t4.agency_id=? and t4.is_default=true 
             join agencies t2 on t1.agency_id = t2.id
			 join users t3 on t1.user_id = t3.id
		where t2.id = ? `)

	args = append(args, agencyId)
	args = append(args, agencyId)

	if !agentsSeeAllBookings {
		query.WriteString(" and t1.user_id = ? ")
		queryForCount.WriteString(" and t1.user_id = ? ")
		args = append(args, userId)
	}

	itineraryCode = strings.Trim(itineraryCode, " ")
	if itineraryCode != "" {
		query.WriteString(` and ((upper(t1.code) like ?)
		or (upper(t1.name) like ?)
		or (upper(t3.firstname) || ' ' || upper(t3.lastname) ILIKE ?)
		or ((select count(*) from json_array_elements(hotel_names)) > 0 
			and (select count(*) from json_array_elements(hotel_names) t1 where upper(t1.value::text) like ?) > 0))`)
		queryForCount.WriteString(` and ((upper(t1.code) like ?)
		or (upper(t1.name) like ?)
		or (upper(t3.firstname) || ' ' || upper(t3.lastname) ILIKE ?)
		or ((select count(*) from json_array_elements(hotel_names)) > 0 
			and (select count(*) from json_array_elements(hotel_names) t1 where upper(t1.value::text) like ?) > 0))`)
		args = append(args, "%"+strings.ToUpper(itineraryCode)+"%")
		args = append(args, "%"+strings.ToUpper(itineraryCode)+"%")
		args = append(args, "%"+strings.ToUpper(itineraryCode)+"%")
		args = append(args, "%"+strings.ToUpper(itineraryCode)+"%")
	}

	if searchType == 1 {
		query.WriteString(" and t1.status in (0, 113, 115, 117) ")
		queryForCount.WriteString(" and t1.status in (0, 113, 115, 117) ")
	} else if searchType == 2 {
		query.WriteString(" and t1.status in (0, 117) ")
		queryForCount.WriteString(" and t1.status in (0, 117) ")
	} else if searchType == 3 {
		query.WriteString(" and t1.status in (113, 115) ")
		queryForCount.WriteString(" and t1.status in (113, 115) ")
	}

	query.WriteString(" order by t1.created_at desc")

	type TotalCount struct {
		TotalCount int `gorm:"column:total_count"`
	}

	var totalCount TotalCount

	ormDb.Raw(queryForCount.String(), args...).First(&totalCount)
	ormDb.Raw(query.String(), args...).Offset(offset).Limit(limit).Find(&itineraries)

	return itineraries, totalCount.TotalCount
}

func (m *BookingItineraryRepository) UpdateBookingStatusByItineraryId(itineraryId int, status int) error {
	ormDb := m.GetConnection()

	err := ormDb.Exec(`update bookings set status = ? where itinerary_id = ?`, status, itineraryId)

	if err.Error != nil {
		return err.Error
	}

	err = ormDb.Exec(`update transfer_bookings set status = ? where itinerary_id = ?`, status, itineraryId)

	if err.Error != nil {
		return err.Error
	}

	return nil
}

func (m *BookingItineraryRepository) UpdatePaidTime(itineraryId int) error {
	ormDb := m.GetConnection()

	err := ormDb.Exec(`update bookings set paid_at = ? where itinerary_id = ?`, time.Now(), itineraryId)

	if err.Error != nil {
		return err.Error
	}

	err = ormDb.Exec(`update itinerary set status = ? where id = ?`, time.Now(), itineraryId)

	if err.Error != nil {
		return err.Error
	}

	return nil
}

/*
func (m *Itinerary) EncodePaymentDetails() {
	//encode
	//m.PaymentDetails = m.PaymentDetails
}

func (m *Itinerary) DecodePaymentDetails1() {
	//decode
	//m.PaymentDetails = m.PaymentDetails
}

*/
