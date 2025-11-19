package repository

import (
	"encoding/json"
	"roomres/constants"
	"time"
)

const (
	HotelType ProductType = iota + 1
	TransferType
	Attraction
	CarHire
	MultiTour
)

var productTypeMap = map[ProductType]string{
	HotelType:    "Hotel",
	TransferType: "Transfer",
	Attraction:   "Attraction",
	CarHire:      "CarHire",
	MultiTour:    "MultiTour",
}

type ProductType int
type SearchAPIBookingRequest struct {
	FromDate string
	ToDate   string
}

type BookingIdResponse struct {
	BookingId int `gorm:"column:id"`
}

type APIBookingDetails struct {
	CancelPolicies       string         `json:"cancelPolicies"`
	CancellationDeadline string         `json:"cancellationDeadline"`
	HotelName            string         `json:"hotelName"`
	HotelAddress         string         `json:"hotelAddress"`
	Rooms                []*BookingRoom `json:"rooms"`
	Firstname            string         `json:"firstname"`
	Lastname             string         `json:"lastname"`
	BookingEmail         string         `json:"bookingEmail"`
	RoomId               string         `json:"roomId"`
}
type SearchAPIBookingIdRequest struct {
	BookingId int `json:"id"`
}
type ProviderList struct {
	ProviderName string `gorm:"column:name"`
}
type ProviderTypeList struct {
	ProviderType string `gorm:"column:type"`
}
type ProviderIds struct {
	ProviderId string `gorm:"column:id"`
}
type HotelList struct {
	HotelName string ``
}
type APIBookingResponse struct {
	BookingId     int                `gorm:"primary_key;column:id"`
	HotelId       int                `gorm:"column:hotel_id"`
	RoomType      string             `gorm:"column:room_type"`
	CheckIn       time.Time          `gorm:"column:check_in"`
	CheckOut      time.Time          `gorm:"column:check_out"`
	Details       string             `gorm:"column:details"`
	Total         float32            `gorm:"column:total"`
	SupplierName  string             `gorm:"column:supplier_name"`
	CreatedAt     time.Time          `gorm:"column:created_at"`
	CancelledDate time.Time          `gorm:"column:cancelled_at"`
	ProductTypeId int                `gorm:"column:product_type_id"`
	DetailInfo    *APIBookingDetails `json:"detailInfo"`
	ProviderTotal float32            `gorm:"column:provider_total"`
	ProviderId    int                `gorm:"column:provider_id"`
	ProviderName  string             `gorm:"-"`
	ProfileId     int                `gorm:"column:profile_id"`
}

const (
	QUERY_GET_BOOKING_IDS_API_CONFIRMED = `
		select  b.id, b.agency_id 
		from 	bookings b
		where 	b.status in (5, 109)
		and 	b.check_in < ?
		and 	b.check_in >= ?
		and 	b.agency_id in (
				select 	ara.agency_id 
				from 	api_rule_agency ara
						join api_rule ar on ara.api_rule_id = ar.id
				where 	ar.api_agency_id = ? 
				and 	ar.api_user_id = ? 
				and 	ar.rule_type_id = ?
				)`
	QUERY_GET_BOOKING_IDS_API_MODIFIED = `
		select  b.id, b.agency_id 
		from 	bookings b
		where 	b.status in (5, 109)
		and 	b.updated_at < ?
		and 	b.updated_at >= ?
		and 	b.agency_id in (
				select 	ara.agency_id 
				from 	api_rule_agency ara
						join api_rule ar on ara.api_rule_id = ar.id
				where 	ar.api_agency_id = ? 
				and 	ar.api_user_id = ? 
				and 	ar.rule_type_id = ?
				)`
	QUERY_GET_BOOKING_DETAILS = `
		select 	* 
		from 	bookings b 
		where 	b.id = ?`
	QUERY_GET_PROVIDER_NAME = `
		select p.name from providers p where p.id = ?
	`
	QUERY_GET_PROVIDER_TYPE = `
	select p.type from providers p where p.id = ?
`
)

type IExternalAPIRepository interface {
	ListPermissions(agencyId, userId, actionId int) []*APIRulePermission
	ListAPIRule(agencyId, userId int) []*APIRule
	PullBookingsIdsByCheckIn(searchFilter *SearchAPIBookingRequest, agencyId, userId int) []*BookingIdResponse
	PullBookingsIdsByModified(searchFilter *SearchAPIBookingRequest, agencyId, userId int) []*BookingIdResponse
	PullBookingDetailsById(bookingId SearchAPIBookingIdRequest) *APIBookingResponse
	GetProductType(productTypeID int) string
}

type ExternalAPIRepository struct {
	BaseRepository
}

func NewExternalAPIRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ExternalAPIRepository {

	rep := &ExternalAPIRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ExternalAPIRepository) PullBookingsIdsByCheckIn(searchFilter *SearchAPIBookingRequest, agencyId, userId int) []*BookingIdResponse {

	ormDb := m.GetConnection()
	var searchResult []*BookingIdResponse
	ormDb.Raw(QUERY_GET_BOOKING_IDS_API_CONFIRMED, searchFilter.ToDate, searchFilter.FromDate, agencyId, userId, constants.ExternalApi_RuleType_IncludeAgencies).Find(&searchResult)
	return searchResult
}
func (m *ExternalAPIRepository) PullBookingsIdsByModified(searchFilter *SearchAPIBookingRequest, agencyId, userId int) []*BookingIdResponse {

	ormDb := m.GetConnection()
	var searchResult []*BookingIdResponse
	ormDb.Raw(QUERY_GET_BOOKING_IDS_API_MODIFIED, searchFilter.ToDate, searchFilter.FromDate, agencyId, userId, constants.ExternalApi_RuleType_IncludeAgencies).Find(&searchResult)
	return searchResult
}
func (m *ExternalAPIRepository) PullBookingDetailsById(bookingIdRequest SearchAPIBookingIdRequest) *APIBookingResponse {
	ormDb := m.GetConnection()
	//GetBooking from Id

	var resultbooking APIBookingResponse
	ormDb.Raw(QUERY_GET_BOOKING_DETAILS, bookingIdRequest.BookingId).Scan(&resultbooking)
	var bookingDetail APIBookingDetails
	_ = json.Unmarshal([]byte(resultbooking.Details), &bookingDetail)

	//Get ProviderName from Id
	var providerName ProviderList
	ormDb.Raw(QUERY_GET_PROVIDER_NAME, resultbooking.ProviderId).Find(&providerName)

	resultbooking.ProviderName = providerName.ProviderName
	resultbooking.DetailInfo = &bookingDetail

	return &resultbooking
}
func (m *ExternalAPIRepository) GetProductType(productTypeID int) string {
	pt := ProductType(productTypeID)
	if val, ok := productTypeMap[pt]; ok {
		return val
	}
	return ""
}
