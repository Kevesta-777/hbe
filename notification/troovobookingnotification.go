package notification

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"roomres/repository"
	"roomres/utils"
	"strconv"
	"strings"
	"time"
)

const (
	TroovoProviderId int = 1000
)

type TroovoSettings struct {
	AuthServiceEndpoint    string `json:"AuthServiceEndpoint"`
	BookingServiceEndpoint string `json:"BookingServiceEndpoint"`
	UserName               string `json:"UserName"`
	Password               string `json:"Password"`
}

type TroovoBookingNotificationSubscriber struct {
	Settings          *TroovoSettings
	Log               utils.ILog
	RepositoryFactory *repository.RepositoryFactory
}

type ApiBookingEvent struct {
	Bookings []*ApiBooking `json:"bookings"`
}

type ApiBooking struct {
	AgencyId          int         `json:"agency_id"`
	Reloc             string      `json:"reloc"`
	BookingId         string      `json:"booking_id"`
	BookingStatus     string      `json:"booking_status"`
	AgentName         string      `json:"agent_name"`
	SupplierBookingId string      `json:"supplier_booking_id"`
	HotelGdsCode      string      `json:"hotel_gds_code"`
	HotelName         string      `json:"hotel_name"`
	HotelAddress      string      `json:"hotel_address"`
	CityName          string      `json:"city_name"`
	CountryCode       string      `json:"country_code"`
	CheckIn           string      `json:"check_in"`
	Nights            int         `json:"nights"`
	NumberRooms       int         `json:"number_rooms"`
	RoomTypeName      string      `json:"room_type_name"`
	Guests            []*ApiGuest `json:"guests"`
	PricePaid         float32     `json:"price_paid"`
	GuestPricePaid    float32     `json:"guest_price_paid"`
	Breakfast         bool        `json:"breakfast"`

	CancellationPolicy string `json:"cancellation_policy"`
	HotelNotes         string `json:"hotel_notes"`
	BookingTimestamp   string `json:"booking_timestamp"`
}

type ApiGuest struct {
	Type      string `json:"type"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Age       int    `json:"age"`
}

func (m *ApiGuest) IsChild() bool {
	return strings.ToUpper(m.Type) == "CH"
}

func (m *ApiGuest) MarshalJSON() ([]byte, error) {

	if m.IsChild() {
		return json.Marshal(&struct {
			Type      string `json:"type"`
			FirstName string `json:"first_name"`
			LastName  string `json:"last_name"`
			Age       int    `json:"age"`
		}{
			Type:      m.Type,
			FirstName: m.FirstName,
			LastName:  m.LastName,
			Age:       m.Age,
		})
	} else {
		return json.Marshal(&struct {
			Type      string `json:"type"`
			FirstName string `json:"first_name"`
			LastName  string `json:"last_name"`
		}{
			Type:      m.Type,
			FirstName: m.FirstName,
			LastName:  m.LastName,
		})
	}

}

func GetBookingStatus(status int) string {

	if status == repository.BookingStatusConfirmed {
		return "CONFIRMED"
	} else if status == repository.BookingStatusCancelled {
		return "CANCELLED"
	} else {
		return "PENDING"
	}
}

func mapping_bookingcontainer_apibookingevent(bookingContainer *BookingContainer, apiBookingEvent *ApiBookingEvent) {

	apiBooking := &ApiBooking{}

	booking := bookingContainer.Booking

	apiBooking.AgencyId = booking.AgencyId
	apiBooking.BookingId = strconv.Itoa(booking.BookingId)
	apiBooking.BookingStatus = GetBookingStatus(booking.Status)
	apiBooking.AgentName = fmt.Sprintf("%s/%s", booking.User.FirstName, booking.User.LastName)
	apiBooking.SupplierBookingId = booking.ProviderBookingRef
	apiBooking.Reloc = booking.BookingGroupCode
	apiBooking.HotelGdsCode = booking.HotelExternalCode
	apiBooking.HotelName = booking.Hotel.Name //utils.SliceMaxLength(booking.Hotel.Name, 50)
	apiBooking.HotelAddress = fmt.Sprintf("%s, %s, %s, %s, %s, %s",
		booking.Hotel.Address2,
		booking.Hotel.Address1,
		booking.Hotel.City,
		booking.Hotel.State,
		booking.Hotel.Country,
		booking.Hotel.PostalCode) //utils.SliceMaxLength(fmt.Sprintf("%s, %s", booking.Hotel.Address1, booking.Hotel.Address2), 50)
	apiBooking.CityName = booking.Hotel.City
	apiBooking.CountryCode = booking.Hotel.Country
	apiBooking.CheckIn = booking.CheckIn.Format(utils.LayoutYYYYMMDD) + "T00:00:00Z"
	apiBooking.Nights = booking.GetLos()
	apiBooking.Breakfast = booking.BookingDetails.Breakfast
	apiBooking.RoomTypeName = booking.RoomType //utils.SliceMaxLength(booking.RoomType, 50)
	apiBooking.NumberRooms = len(booking.BookingDetails.Rooms)
	apiBooking.PricePaid = booking.Total
	apiBooking.GuestPricePaid = booking.GuestTotalPrice
	apiBooking.CancellationPolicy = booking.BookingDetails.CancelPolicies //utils.SliceMaxLength(booking.BookingDetails.CancelPolicies, 50)
	apiBooking.HotelNotes = booking.BookingDetails.HotelNotes             //utils.SliceMaxLength(booking.BookingDetails.HotelNotes, 50)
	apiBooking.BookingTimestamp = booking.CreatedAt.Format(time.RFC3339)

	apiBooking.Guests = []*ApiGuest{}

	for _, room := range booking.BookingDetails.Rooms {
		for _, guest := range room.Guests {
			apiGuest := &ApiGuest{}

			mapping_bookingroomguest_guest(guest, apiGuest)

			apiBooking.Guests = append(apiBooking.Guests, apiGuest)
		}
	}

	apiBookingEvent.Bookings = []*ApiBooking{apiBooking}
}

func mapping_bookingroomguest_guest(bookingRoomGuest *repository.BookingRoomGuest, guest *ApiGuest) {

	guest.Type = bookingRoomGuest.Type
	guest.FirstName = bookingRoomGuest.FirstName
	guest.LastName = bookingRoomGuest.LastName
	guest.Age = bookingRoomGuest.Age
}

func (m *TroovoBookingNotificationSubscriber) Broadcast(bookingContainer *BookingContainer) *NotificationStatus {

	bookingEventRequest := m.NewBookingEvent()

	mapping_bookingcontainer_apibookingevent(bookingContainer, bookingEventRequest)

	bookingEventResponse := m.SendBookingEvent(bookingEventRequest)

	if bookingEventResponse.IsSuccess() {
		return &NotificationStatus{Status: NotificationStatusSuccess}
	} else {
		return &NotificationStatus{Status: NotificationStatusFailure, Description: ""}
	}
}

func NewTroovoBookingNotificationSubscriberWithDefaults(
	repositoryFactory *repository.RepositoryFactory,
	logScope utils.ILog) *TroovoBookingNotificationSubscriber {

	var settings TroovoSettings

	err := json.Unmarshal([]byte(os.Getenv("TROOVO_SETTINGS")), &settings)

	if err != nil {
		log.Fatal(err)
	}

	return &TroovoBookingNotificationSubscriber{
		RepositoryFactory: repositoryFactory,
		Log:               logScope,
		Settings:          &settings,
	}
}

func (m *TroovoBookingNotificationSubscriber) GetPersistedSecurityToken() *repository.SecurityToken {

	securityTokenRepository := m.RepositoryFactory.CreateSecurityTokenRepository()

	securityToken := securityTokenRepository.GetByProviderId(TroovoProviderId)

	if securityToken == nil {

		securityToken = &repository.SecurityToken{ProviderId: TroovoProviderId, ExpiredAt: time.Date(1901, 1, 1, 0, 0, 0, 0, time.UTC)}
	}

	return securityToken
}

func (m *TroovoBookingNotificationSubscriber) PersistSecurityToken(securityToken *repository.SecurityToken) *repository.SecurityToken {

	securityTokenRepository := m.RepositoryFactory.CreateSecurityTokenRepository()

	return securityTokenRepository.Save(securityToken)
}

func (m *TroovoBookingNotificationSubscriber) CreateHttpHeaders(securityToken *repository.SecurityToken) map[string]string {
	return map[string]string{
		"Content-Type":  "application/json",
		"Authorization": fmt.Sprintf("Bearer %s", securityToken.AccessToken),
	}
}

type AuthResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

type BookingEventResponse struct {
	Success bool                 `json:"success"`
	Errors  []*BookingEventError `json:"errors"`
}

func (m *BookingEventResponse) IsSuccess() bool {
	return m.Success
}

type BookingEventError struct {
	Index     int    `json:"index"`
	AgencyId  string `json:"agency_id"`
	BookingId string `json:"booking_id"`
	Message   string `json:"message"`
}

func (m *TroovoBookingNotificationSubscriber) GetSecurityToken() *repository.SecurityToken {

	securityToken := m.GetPersistedSecurityToken()

	now := time.Now().UTC()

	if now.After(securityToken.ExpiredAt) {

		securityToken = m.GetNewSecurityToken()

		if securityToken != nil {
			securityToken = m.PersistSecurityToken(securityToken)
		}
	}

	return securityToken
}

func (m *TroovoBookingNotificationSubscriber) NewBookingEvent() *ApiBookingEvent {

	bookingEvent := &ApiBookingEvent{}

	return bookingEvent
}

func (m *TroovoBookingNotificationSubscriber) SendBookingEvent(bookingEvent *ApiBookingEvent) *BookingEventResponse {

	securityToken := m.GetSecurityToken()

	if securityToken == nil {
		return &BookingEventResponse{Success: false, Errors: []*BookingEventError{}}
	}

	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	httpClient := utils.NewIntegrationHttp(
		m.Settings.BookingServiceEndpoint,
		m.CreateHttpHeaders(securityToken),
	)

	requestBody, err := json.Marshal(bookingEvent)

	if err != nil {
		logScope.LogEvent(utils.EventTypeError, "Troovo BookingEvent - serialization", fmt.Sprintf("%v", m.CreateHttpHeaders(securityToken)))
		logScope.LogEvent(utils.EventTypeError, "Troovo BookingEvent - serialization", fmt.Sprintf("%v", bookingEvent))
	}

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          requestBody,
		})

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "Troovo BookingEvent - response data", fmt.Sprintf("%s", requestBody))
		logScope.LogEvent(utils.EventTypeInfo3, "Troovo BookingEvent - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {

		logScope.LogEvent(utils.EventTypeError, "Troovo BookingEvent - request", fmt.Sprintf("%s", requestBody))
		logScope.LogEvent(utils.EventTypeError, "Troovo BookingEvent - request", httpResponse.Err.Error())
	}

	var bookingEventResponse BookingEventResponse

	errResponse := json.NewDecoder(bytes.NewBuffer(httpResponse.ResponseBody)).Decode(&bookingEventResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "Troovo BookingEvent - deserialization", fmt.Sprintf("%s", requestBody))
		logScope.LogEvent(utils.EventTypeError, "Troovo BookingEvent - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(utils.EventTypeError, "Troovo BookingEvent - deserialization", fmt.Sprintf("%v", errResponse))

		return nil
	}

	return &bookingEventResponse
}

func (m *TroovoBookingNotificationSubscriber) GetNewSecurityToken() *repository.SecurityToken {

	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	httpClient := utils.NewIntegrationHttp(
		m.Settings.AuthServiceEndpoint,
		map[string]string{
			"Content-Type": "application/x-www-form-urlencoded",
		},
	)

	requestBodyParams := map[string]string{
		"grant_type": "password",
		"username":   m.Settings.UserName,
		"password":   m.Settings.Password,
	}

	httpResponse := httpClient.SendRequest(
		&utils.IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			BodyParameters:       requestBodyParams,
		})

	if logScope.AllowLogging(utils.EventTypeInfo3) {

		logScope.LogEvent(utils.EventTypeInfo3, "Troovo Auth - response data", fmt.Sprintf("%v", requestBodyParams))
		logScope.LogEvent(utils.EventTypeInfo3, "Troovo Auth - response data", fmt.Sprintf("%s", httpResponse.ResponseBody))
	}

	if httpResponse.Err != nil {

		logScope.LogEvent(utils.EventTypeError, "Troovo Auth - request", fmt.Sprintf("%v", requestBodyParams))
		logScope.LogEvent(utils.EventTypeError, "Troovo Auth - request", httpResponse.Err.Error())
	}

	var authResponse AuthResponse

	errResponse := json.NewDecoder(bytes.NewBuffer(httpResponse.ResponseBody)).Decode(&authResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, "Troovo Auth - deserialization", fmt.Sprintf("%v", requestBodyParams))
		logScope.LogEvent(utils.EventTypeError, "Troovo Auth - deserialization", fmt.Sprintf("%s", httpResponse.ResponseBody))
		logScope.LogEvent(utils.EventTypeError, "Troovo Auth - deserialization", fmt.Sprintf("%v", errResponse))

		return nil
	}

	var securityToken repository.SecurityToken

	mapping_authresponse_securitytoken(&authResponse, &securityToken)

	return &securityToken
}

func mapping_authresponse_securitytoken(authResponse *AuthResponse, securityToken *repository.SecurityToken) {

	now := time.Now().UTC()

	securityToken.ProviderId = TroovoProviderId
	securityToken.AccessToken = authResponse.AccessToken
	securityToken.RefreshToken = ""
	securityToken.ExpiredAt = now.Add(time.Duration(int64(time.Second) * int64(authResponse.ExpiresIn)))
}
