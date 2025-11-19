package repository

import (
	"database/sql"
	"roomres/utils"
	"time"
)

type LoyaltyEarningStatus int

const (
	LoyaltyEarningStatusInactive LoyaltyEarningStatus = 0
	LoyaltyEarningStatusActive   LoyaltyEarningStatus = 1
	LoyaltyEarningStatusPending  LoyaltyEarningStatus = 2
)

const (
	LoyaltyEarningObjectTypeBooking    int = 1
	LoyaltyEarningObjectTypeBonus      int = 2
	LoyaltyEarningObjectTypeRelocation int = 3
)

type LoyaltyEarning struct {
	Id int `gorm:"primary_key;column:id"`

	AgencyId int `gorm:"column:agency_id"`
	UserId   int `gorm:"column:user_id"`

	Points float32 `gorm:"column:points"`

	Details string `gorm:"column:details"`

	//LoyaltyEarningDetails *LoyaltyEarningDetails `gorm:"-"`

	ObjectType int `gorm:"column:object_type"`
	ObjectId   int `gorm:"column:object_id"`

	SectionType int `gorm:"column:section_type"`

	Status LoyaltyEarningStatus `gorm:"column:status"`

	ExpireAt time.Time `gorm:"column:expire_at"`

	CreatedAt time.Time `gorm:"column:created_at"`

	UserGrantedById int `gorm:"column:user_granted_by_id"`

	EarningMessage sql.NullString `gorm:"column:earning_message"`
}

func (m *LoyaltyEarning) TableName() string {
	return "loyalty_earning"
}

type LoyaltyEarningForRead struct {
	Id int `gorm:"primary_key;column:id"`

	AgencyId int `gorm:"column:agency_id"`
	UserId   int `gorm:"column:user_id"`

	Points float32 `gorm:"column:points"`

	Details string `gorm:"column:details"`

	EarningMessage sql.NullString `gorm:"column:earning_message"`

	LoyaltyEarningDetails *LoyaltyEarningDetails `gorm:"-"`

	ObjectType int `gorm:"column:object_type"`
	ObjectId   int `gorm:"column:object_id"`

	SectionType int `gorm:"column:section_type"`

	Status LoyaltyEarningStatus `gorm:"column:status"`

	ExpireAt time.Time `gorm:"column:expire_at"`

	CreatedAt time.Time `gorm:"column:created_at"`

	UserGrantedById int `gorm:"column:user_granted_by_id"`

	FirstName string `gorm:"column:firstname"`

	LastName string `gorm:"column:lastname"`
}

func (m *LoyaltyEarningForRead) TableName() string {
	return "loyalty_earning"
}

type LoyaltyEarningWithBookingStatus struct {
	LoyaltyEarning

	BookingStatus sql.NullInt64 `gorm:"column:booking_status"`
}

type LoyaltyEarningBooking struct {
	LoyaltyEarning

	BookingTotal float32 `gorm:"column:total"`
	CustomerName string  `gorm:"column:customer_name"`
	HotelName    string  `gorm:"column:hotel_name"`

	PaidAt        utils.NullTime `gorm:"column:paid_at"`
	CheckIn       utils.NullTime `gorm:"column:check_in"`
	CheckOut      utils.NullTime `gorm:"column:check_out"`
	ProductTypeId sql.NullInt64  `gorm:"column:product_type_id"`
	BookingStatus int            `gorm:"column:status"`
}

type LoyaltyHeldBooking struct {
	LoyaltyEarning

	BookingTotal float32 `gorm:"column:total"`
	CustomerName string  `gorm:"column:customer_name"`
	HotelName    string  `gorm:"column:hotel_name"`

	UserSaleTierId int            `gorm:"column:user_sale_tier_id"`
	HoldAt         utils.NullTime `gorm:"column:hold_at"`
	CheckIn        utils.NullTime `gorm:"column:check_in"`
	CheckOut       utils.NullTime `gorm:"column:check_out"`
	ProductTypeId  sql.NullInt64  `gorm:"column:product_type_id"`
}

type LoyaltyEarningDetails struct {
	EarningConditions    *EarningCondition    `json:"earningCondition"`
	ExpirationConditions *ExpirationCondition `json:"expirationCondition"`
}

type ExpirationCondition struct {
	TermsAndConditionId int `json:"termsAndConditionId"`

	ExpiredAt time.Time `json:"expiredAt"`

	Rules []*ExpirationRule `json:"rules"`
}

type EarningCondition struct {
	TermsAndConditionId int `json:"termsAndConditionId"`

	EarnedAt time.Time `json:"earnedAt"`

	Rules []*EarningRule `json:"rules"`
}

type EarningRule struct {
}

type ExpirationRule struct {
}

type TermsAndCondition struct {
	Id int `gorm:"primary_key;column:id"`

	TypeEnum int `gorm:"column:type_enum"`

	ActiveFrom utils.NullTime `gorm:"column:from"`
	ActiveTo   utils.NullTime `gorm:"column:to"`
}

func (m *TermsAndCondition) TableName() string {
	return "terms_condition"
}

type ILoyaltyEarningRepository interface {
	ListByUserId(agencyId, userId int) []*LoyaltyEarning
	ListByUserIdAndBookingStatus(agencyId, userId int, statuses, bookingStatuses []int) []*LoyaltyEarning
	ListForUserInfo(agencyId, userId int, statuses, bookingStatuses []int) []*LoyaltyEarningWithBookingStatus
	Get(id int) *LoyaltyEarning
	Save(loyaltyEarning *LoyaltyEarning) *LoyaltyEarning
	GetByObjectId(objectType int, objectId, sectionId int) *LoyaltyEarning
	ListBookingEarnings(agencyId, userId int) []*LoyaltyEarningBooking
	ListHeldBookings(agencyId, userId int) []*LoyaltyHeldBooking

	ListForMarketingPoint(agencyId, userId, limit, offset int) ([]*LoyaltyEarningForRead, int, error)
	GetManualConfirmedBookingList() []*Booking
	AutoExtension() error
}

type LoyaltyEarningRepository struct {
	BaseRepository
}

func NewLoyaltyEarningRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *LoyaltyEarningRepository {

	rep := &LoyaltyEarningRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *LoyaltyEarningRepository) Encode(loyaltyEarning *LoyaltyEarning) *LoyaltyEarning {

	/*
		b, err := json.Marshal(loyaltyEarning.LoyaltyEarningDetails)
		if err != nil {
			log.Print(err)
		} else {
			loyaltyEarning.Details = string(b)
		}

	*/

	loyaltyEarning.Details = "{}"

	return loyaltyEarning
}

func (m *LoyaltyEarningRepository) Decode(loyaltyEarning *LoyaltyEarning) *LoyaltyEarning {

	/*
		err := json.Unmarshal([]byte(loyaltyEarning.Details), &loyaltyEarning.LoyaltyEarningDetails)
		if err != nil {

			log.Print(err)

		}

	*/

	return loyaltyEarning
}

func (m *LoyaltyEarningRepository) Get(id int) *LoyaltyEarning {

	ormDb := m.GetConnection()

	var loyaltyEarning LoyaltyEarning

	if ormDb.First(&loyaltyEarning, id).RecordNotFound() {
		return nil
	} else {
		m.Decode(&loyaltyEarning)
		return &loyaltyEarning
	}
}

func (m *LoyaltyEarningRepository) ListByUserId(agencyId, userId int) []*LoyaltyEarning {

	ormDb := m.GetConnection()

	var loyaltyEarnings []*LoyaltyEarning

	ormDb.Where(`agency_id = ? and user_id = ?`, agencyId, userId).Find(&loyaltyEarnings)

	for _, loyaltyEarning := range loyaltyEarnings {
		m.Decode(loyaltyEarning)
	}

	return loyaltyEarnings
}

func (m *LoyaltyEarningRepository) ListByUserIdAndBookingStatus(agencyId, userId int, statuses, bookingStatuses []int) []*LoyaltyEarning {

	ormDb := m.GetConnection()

	var loyaltyEarnings []*LoyaltyEarning

	ormDb.Raw(`
			select le.* 
			from loyalty_earning le
 				left outer join bookings b on le.object_id = b.id and le.object_type in (1,2,3)
			where le.agency_id = ? and le.user_id = ? and le.status in (?) and (b.id is null or (not b.id is null and b.status in (?))) 
    	`, agencyId, userId, statuses, bookingStatuses).Find(&loyaltyEarnings)

	for _, loyaltyEarning := range loyaltyEarnings {
		m.Decode(loyaltyEarning)
	}

	return loyaltyEarnings
}

func (m *LoyaltyEarningRepository) ListForUserInfo(agencyId, userId int, statuses, bookingStatuses []int) []*LoyaltyEarningWithBookingStatus {

	ormDb := m.GetConnection()

	var loyaltyEarnings []*LoyaltyEarningWithBookingStatus

	ormDb.Raw(`
			select le.*, b.status as booking_status
			from loyalty_earning le
 				left outer join bookings b on le.object_id = b.id and le.object_type in (1,2,3)
			where le.agency_id = ? and le.user_id = ? and le.status in (?) and (b.id is null or (not b.id is null and b.status in (?))) 
    	`, agencyId, userId, statuses, bookingStatuses).Find(&loyaltyEarnings)

	return loyaltyEarnings
}

func (m *LoyaltyEarningRepository) ListBookingEarnings(agencyId, userId int) []*LoyaltyEarningBooking {

	ormDb := m.GetConnection()

	var loyaltyEarningBookings []*LoyaltyEarningBooking

	ormDb.Raw(`
			select le.*, 
				cast(coalesce(b.total, 0.0) as numeric(9,4)) as total, 
				coalesce(b.customer_name, '') as customer_name, 
				coalesce(ap."Name", '') as hotel_name,
				b.paid_at,
				b.check_in,
				b.check_out,
				b.product_type_id,
				b.status
			from loyalty_earning le
 				left outer join bookings b on le.object_id = b.id and le.object_type in (1,2,3)
 				left outer join activepropertylist ap on b.hotel_id = ap."EANHotelID"
			where le.agency_id = ? and le.user_id = ? and le.status in (1, 2) and (b.id is null or (not b.id is null and b.status in (5, 109))) 
    	`, agencyId, userId).Find(&loyaltyEarningBookings)

	for _, loyaltyEarningBooking := range loyaltyEarningBookings {
		m.Decode(&loyaltyEarningBooking.LoyaltyEarning)
	}

	return loyaltyEarningBookings
}

func (m *LoyaltyEarningRepository) ListHeldBookings(agencyId, userId int) []*LoyaltyHeldBooking {

	ormDb := m.GetConnection()

	var loyaltyHeldBookings []*LoyaltyHeldBooking

	ormDb.Raw(`
			select le.*, 
				cast(coalesce(b.total, 0.0) as numeric(9,4)) as total, 
				coalesce(b.customer_name, '') as customer_name, 
				coalesce(ap."Name", '') as hotel_name,
				it.hold_at,
				b.check_in,
				b.check_out,
				b.product_type_id,
				u.user_sale_tier_id
			from loyalty_earning le
 				left outer join bookings b on le.object_id = b.id and le.object_type in (1,2,3)
 				left outer join activepropertylist ap on b.hotel_id = ap."EANHotelID"
				left join itinerary it on it.id = b.itinerary_id
				left join users u on u.id = le.user_id
			where le.agency_id = ? and le.user_id = ? and le.status in (1, 2) and (b.id is null or (not b.id is null and b.status = 5)) 
			order by it.hold_at asc
    	`, agencyId, userId).Find(&loyaltyHeldBookings)

	for _, loyaltyEarningBooking := range loyaltyHeldBookings {
		m.Decode(&loyaltyEarningBooking.LoyaltyEarning)
	}

	return loyaltyHeldBookings
}

func (m *LoyaltyEarningRepository) GetByObjectId(objectType int, objectId, sectionType int) *LoyaltyEarning {

	ormDb := m.GetConnection()

	var loyaltyEarning LoyaltyEarning

	if ormDb.Where(`object_type = ? and object_id = ? and section_type = ?`,
		objectType, objectId, sectionType).First(&loyaltyEarning).RecordNotFound() {

		return nil
	}

	m.Decode(&loyaltyEarning)
	return &loyaltyEarning
}

func (m *LoyaltyEarningRepository) Save(loyaltyEarning *LoyaltyEarning) *LoyaltyEarning {

	ormDb := m.GetConnection()

	m.Encode(loyaltyEarning)

	if loyaltyEarning.Id == 0 {

		ormDb.Create(loyaltyEarning)
	} else {

		ormDb.Save(loyaltyEarning)
	}

	return loyaltyEarning

}
