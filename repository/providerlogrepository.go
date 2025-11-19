package repository

import (
	"database/sql"
	"encoding/json"
	"strconv"
	"time"
)

const (
	ProviderLogType_PriceCheckRequest                 = 1
	ProviderLogType_PriceCheckResponse                = 2
	ProviderLogType_BookingMakeRequest                = 3
	ProviderLogType_BookingMakeResponse               = 4
	ProviderLogType_BookingCancelRequest              = 5
	ProviderLogType_BookingCancelResponse             = 6
	ProviderLogType_SpecialRequestRequest             = 7
	ProviderLogType_SpecialRequestResponse            = 8
	ProviderLogType_BookingCancelConfirmationRequest  = 9
	ProviderLogType_BookingCancelConfirmationResponse = 10
	ProviderLogType_PriceCheckFailedConfirmRequest    = 11
	ProviderLogType_PriceCheckFailedHoldRequest       = 12
	ProviderLogType_PriceCheckFailedDeferRequest      = 13
)

type Providerlog struct {
	Id            int64          `gorm:"primary_key;column:id"`
	ProviderId    int            `gorm:"column:provider_id"`
	RequestTypeId int            `gorm:"column:request_type_id"`
	ActionId      sql.NullString `gorm:"type:uuid,column:action_id"`
	BookingId     int            `gorm:"column:booking_id"`
	DetailsJson   string         `gorm:"column:request_details"`
	RequestedAt   time.Time      `gorm:"column:requested_at"`
	CreatedAt     time.Time      `gorm:"column:created_at"`

	//RequestDetails *RequestDetails `gorm:"-"`
}

/*
type RequestDetails struct {
	RequestBody interface{} `gorm:"column:request_body"`
}
*/

type RequestDetails struct {
	RequestBody string `json:"request_body"`
}

func (m *Providerlog) TableName() string {
	return "providerlog"
}

type IProviderlogRepository interface {
	FindProviderlogs(bookingId int) []*Providerlog
	Create(providerLog *Providerlog) *Providerlog
	CreateSimple(providerId, requestTypeId, bookingId int, logBody string, logDate time.Time) *Providerlog
	CreateLogRecord(providerId, requestTypeId int, bookingRef string, logBody string) *Providerlog
}

type ProviderlogRepository struct {
	BaseRepository
}

func NewProviderlogRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ProviderlogRepository {

	rep := &ProviderlogRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ProviderlogRepository) FindProviderlogs(bookingId int) []*Providerlog {

	ormDb := m.GetConnection()

	providerlogs := []*Providerlog{}
	err := ormDb.Order("id").Where("booking_id = ?", bookingId).Find(&providerlogs).Error
	if err != nil {
		return nil
	}
	return providerlogs
}

func (m *ProviderlogRepository) Create(providerLog *Providerlog) *Providerlog {

	ormDb := m.GetConnection()

	ormDb.Create(providerLog)

	return providerLog
}

func (m *ProviderlogRepository) CreateSimple(providerId, requestTypeId, bookingId int, logBody string, logDate time.Time) *Providerlog {

	body := &RequestDetails{RequestBody: logBody}

	bodyJson, _ := json.Marshal(body)

	providerLog := &Providerlog{
		ProviderId:    providerId,
		RequestTypeId: requestTypeId,
		BookingId:     bookingId,
		DetailsJson:   string(bodyJson),
		RequestedAt:   logDate,
		CreatedAt:     time.Now().UTC(),
	}

	providerLog = m.Create(providerLog)

	return providerLog
}

func (m *ProviderlogRepository) CreateLogRecord(providerId, requestTypeId int, bookingRef string, logBody string) *Providerlog {

	bookingId, _ := strconv.Atoi(bookingRef)

	return m.CreateSimple(providerId, requestTypeId, bookingId, logBody, time.Now().UTC())
}
