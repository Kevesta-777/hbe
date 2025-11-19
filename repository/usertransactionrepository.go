package repository

import (
	"encoding/json"
	"log"
	"roomres/utils"
	"time"
)

type UserTransactionType int

const (
	UserTransactionTypePayment        UserTransactionType = 1
	UserTransactionTypeLoyaltyPayment UserTransactionType = 3
)

type UserTransactionObjectType int

const (
	UserTransactionObjectTypeBooking   UserTransactionObjectType = 1
	UserTransactionObjectTypeItinerary UserTransactionObjectType = 2
)

type UserTransactionStatus int

const (
	UserTransactionStatusInactive UserTransactionStatus = 0
	UserTransactionStatusActive   UserTransactionStatus = 1
)

type UserTransaction struct {
	Id int `gorm:"primary_key;column:id"`

	AgencyId int `gorm:"column:agency_id"`
	UserId   int `gorm:"column:user_id"`

	ObjectType int `gorm:"column:object_type"`
	ObjectId   int `gorm:"column:object_id"`

	Amount float32 `gorm:"column:amount"`

	TransationType UserTransactionType   `gorm:"column:transaction_type"`
	Status         UserTransactionStatus `gorm:"column:status"`

	Details                string                  `gorm:"column:details"`
	UserTransactionDetails *UserTransactionDetails `gorm:"-"`

	CreatedAt time.Time `gorm:"column:created_at"`
}

func (m *UserTransaction) TableName() string {
	return "user_transaction"
}

type UserTransactionBooking struct {
	UserTransaction

	BookingTotal float32 `gorm:"column:total"`
	CustomerName string  `gorm:"column:customer_name"`
	HotelName    string  `gorm:"column:hotel_name"`
	Address1     string  `gorm:"column:address1"`
	Address2     string  `gorm:"column:address2"`
	City         string  `gorm:"column:city"`
	RoomType     string  `gorm:"column:room_type"`

	PaidAt  utils.NullTime `gorm:"column:paid_at"`
	CheckIn utils.NullTime `gorm:"column:check_in"`
	CheckOut utils.NullTime `gorm:"column:check_out"`

	BookingDetailsJson string          `gorm:"column:booking_details"`
	BookingDetails     *BookingDetails `gorm:"-"`
}

type UserTransactionDetails struct {
	LoyaltyTransactionDetails *LoyaltyTransactionDetails `json:"lTD"`
}

type LoyaltyTransactionDetails struct {
	PointsToAmountRatio float32           `json:"pTAR"`
	PointsUsed          float32           `json:"pU"`
	LoyaltyPayments     []*LoyaltyPayment `json:"lPs"`
}

type LoyaltyPayment struct {
	LoyaltyEarningId int     `json:"lEID"`
	Points           float32 `json:"p"`
}

type IUserTransactionRepository interface {
	ListByUserAndTransactionType(agencyId, userId int, transactionTypes []int, statuses []int) []*UserTransaction
	ListByUserAndTransactionTypeAndBookingStatus(agencyId, userId int, transactionTypes []int, statuses []int, bookingStatuses []int) []*UserTransaction
	Get(id int) *UserTransaction
	Save(userTransaction *UserTransaction) *UserTransaction
	UpdateTransactionStatus(agencyId, userId int, transactionId []int, status int) []*UserTransaction
	ListByObject(agencyId, objectType, objectId int, statuses []int) []*UserTransaction
	ListBookingTransactions(agencyId, userId int, transaction_types []UserTransactionType) []*UserTransactionBooking
}

type UserTransactionRepository struct {
	BaseRepository
}

func NewUserTransactionRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *UserTransactionRepository {

	rep := &UserTransactionRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *UserTransactionRepository) Encode(userTransaction *UserTransaction) *UserTransaction {

	b, err := json.Marshal(userTransaction.UserTransactionDetails)
	if err != nil {
		log.Print(err)
	} else {
		userTransaction.Details = string(b)
	}

	return userTransaction
}

func (m *UserTransactionRepository) Decode(userTransaction *UserTransaction) *UserTransaction {

	err := json.Unmarshal([]byte(userTransaction.Details), &userTransaction.UserTransactionDetails)
	if err != nil {
		log.Print(err)
	}

	return userTransaction
}

func (m *UserTransactionRepository) DecodeBooking(userTransactionBooking *UserTransactionBooking) *UserTransactionBooking {

	m.Decode(&userTransactionBooking.UserTransaction)

	if userTransactionBooking.BookingDetailsJson != "" {

		err := json.Unmarshal([]byte(userTransactionBooking.BookingDetailsJson), &userTransactionBooking.BookingDetails)
		if err != nil {
			log.Print(err)
		}
	}

	return userTransactionBooking
}

func (m *UserTransactionRepository) Get(id int) *UserTransaction {

	ormDb := m.GetConnection()

	var userTransaction UserTransaction

	if ormDb.First(&userTransaction, id).RecordNotFound() {
		return nil
	} else {
		m.Decode(&userTransaction)
		return &userTransaction
	}
}

func (m *UserTransactionRepository) Save(userTransaction *UserTransaction) *UserTransaction {

	ormDb := m.GetConnection()

	m.Encode(userTransaction)

	if userTransaction.Id == 0 {

		ormDb.Create(userTransaction)
	} else {

		ormDb.Save(userTransaction)
	}

	return userTransaction

}

func (m *UserTransactionRepository) ListByUserAndTransactionType(agencyId, userId int, transactionTypes []int, statuses []int) []*UserTransaction {

	ormDb := m.GetConnection()

	var userTransactions []*UserTransaction

	ormDb.Where(`agency_id = ? and user_id = ? and transaction_type in (?) and status in (?)`,
		agencyId, userId, transactionTypes, statuses).Find(&userTransactions)

	for _, userTransaction := range userTransactions {
		m.Decode(userTransaction)
	}

	return userTransactions
}

func (m *UserTransactionRepository) ListByUserAndTransactionTypeAndBookingStatus(agencyId, userId int, transactionTypes []int, statuses []int, bookingStatuses []int) []*UserTransaction {

	ormDb := m.GetConnection()

	var userTransactions []*UserTransaction

	ormDb.Raw(`
			select ut.*
			from user_transaction ut
 				left outer join bookings b on ut.object_id = b.id and ut.object_type = 1
			where transaction_type in (?) and ut.agency_id = ? and ut.user_id = ? and ut.status in (?) and (b.id is null or (not b.id is null and b.status in (?)))
    	`, transactionTypes, agencyId, userId, statuses, bookingStatuses).Find(&userTransactions)

	for _, userTransaction := range userTransactions {
		m.Decode(userTransaction)
	}

	return userTransactions
}



func (m *UserTransactionRepository) ListBookingTransactions(agencyId, userId int, transactionTypes []UserTransactionType) []*UserTransactionBooking {

	ormDb := m.GetConnection()

	var userTransactionBookings []*UserTransactionBooking

	ormDb.Raw(`
			select ut.*,
				cast(coalesce(b.total, 0.0) as numeric(9,4)) as total,
				coalesce(b.customer_name, '') as customer_name,
				coalesce(ap."Name", '') as hotel_name,
				coalesce(ap."Address1", '') as address1,
				coalesce(ap."Address2", '') as address2,
				coalesce(ap."City", '') as city,
				b.paid_at,
				b.check_in,
				b.check_out,
				b.details as booking_details,
				coalesce(b.room_type, '') as room_type 
			from user_transaction ut
 				left outer join bookings b on ut.object_id = b.id and ut.object_type = 1
 				left outer join activepropertylist ap on b.hotel_id = ap."EANHotelID"
			where transaction_type in (?) and ut.agency_id = ? and ut.user_id = ? and ut.status = 1 and (b.id is null or (not b.id is null and b.status = 5))
    	`, transactionTypes, agencyId, userId).Find(&userTransactionBookings)

	for _, userTransactionBooking := range userTransactionBookings {
		m.DecodeBooking(userTransactionBooking)
	}

	return userTransactionBookings
}

func (m *UserTransactionRepository) UpdateTransactionStatus(agencyId, userId int, transactionIds []int, status int) []*UserTransaction {

	ormDb := m.GetConnection()

	var userTransactions []*UserTransaction

	err := ormDb.Exec(`update user_transaction set status = ? where agency_id = ? and user_id = ? and id in (?)`,
		status, agencyId, userId, transactionIds)

	if err != nil {
		log.Printf("%s \n", err)
		return userTransactions
	}

	ormDb.Where(`agency_id = ? and user_id = ? and id in (?)`, agencyId, userId, transactionIds).Find(&userTransactions)

	for _, userTransaction := range userTransactions {
		m.Decode(userTransaction)
	}

	return userTransactions
}

func (m *UserTransactionRepository) ListByObject(agencyId, objectType, objectId int, statuses []int) []*UserTransaction {

	ormDb := m.GetConnection()

	var userTransactions []*UserTransaction

	ormDb.Where(`agency_id = ? and object_type = ? and object_id = ? and status in (?) `,
		agencyId, objectType, objectId, statuses).Find(&userTransactions)

	for _, userTransaction := range userTransactions {
		m.Decode(userTransaction)
	}

	return userTransactions
}
