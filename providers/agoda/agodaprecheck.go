package agoda

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	repository "roomres/repository"
	roomresutils "roomres/utils"
	"strconv"
	// . "github.com/ahmetb/go-linq"
)

func (m *AgodaClient) PreCheckRequestForBooking(bookingRequest *BookingRequest, bookingRef string) *PreCheckResponse {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	precheckRequest := &PreCheckRequest{
		PreCheckDetails: &PreCheckDetails{
			SearchId:         bookingRequest.BookingDetails.SearchId,
			Tag:              bookingRequest.BookingDetails.Tag,
			AllowDuplication: bookingRequest.BookingDetails.AllowDuplication,
			CheckIn:          bookingRequest.BookingDetails.CheckIn,
			CheckOut:         bookingRequest.BookingDetails.CheckOut,
			Hotel:            bookingRequest.BookingDetails.Hotel,
			Language:         bookingRequest.BookingDetails.Language,
			UserCountry:      bookingRequest.BookingDetails.UserCountry,
		},
	}

	httpClient := roomresutils.NewIntegrationHttp(m.PriceCheckEndPoint, m.CreateHttpHeaders())

	requestData, err := json.Marshal(precheckRequest)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - serialization", fmt.Sprintf("%v", precheckRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "PreCheckRequest - request data", fmt.Sprintf("%s", requestData))
	}

	m.ProviderlogRepository.CreateLogRecord(AgodaProviderId, repository.ProviderLogType_PriceCheckRequest, bookingRef, string(requestData))

	responseData, errResponse := httpClient.Send(requestData)

	m.ProviderlogRepository.CreateLogRecord(AgodaProviderId, repository.ProviderLogType_PriceCheckResponse, bookingRef, string(responseData))

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, "PreCheckRequest - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - request", fmt.Sprintf("%v", precheckRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - request", errResponse.Error())
	}

	var preCheckResponse *PreCheckResponse

	errResponse = json.Unmarshal(responseData, &preCheckResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - deserialization", fmt.Sprintf("%v", precheckRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - deserialization", errResponse.Error())
	}

	return preCheckResponse
}

func (m *AgodaClient) PreCheckRequest(hotelSearchRequest *models.HotelSearchRequest) *PreCheckResponse {
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	roomRef := &RoomRef{}
	DecodeRoomTypeRefObject(hotelSearchRequest.SpecificRoomRefs[0], roomRef)

	hotelId, _ := strconv.Atoi(ExtractAgodaHotelId(hotelSearchRequest.HotelIds[0]))

	bookingHotel := &BookingHotel{
		Id:    hotelId,
		Rooms: []*BookingRoom{},
	}

	maxCapacityRoom := models.FindMaxCapacityRoomRequest(hotelSearchRequest.RequestedRooms)

	var rooms, adults, children int = 0, 0, 0
	childrenAges := []int{}

	for _, room := range hotelSearchRequest.RequestedRooms {
		rooms += 1
		adults += maxCapacityRoom.Adults
		children += maxCapacityRoom.Children

		if room.ChildAges != nil && maxCapacityRoom.Children > 0 {
			for _, childAge := range room.ChildAges {
				childrenAges = append(childrenAges, childAge.Age)
			}
		}
	}

	if len(childrenAges) < children {
		for i := 0; i < children-len(childrenAges); i++ {
			childrenAges = append(childrenAges, childrenAges[0])
		}
	}

	bookingHotel.Rooms = append(bookingHotel.Rooms, &BookingRoom{
		BlockId:      roomRef.BlockId,
		Currency:     roomRef.Currency,
		Model:        roomRef.Model,
		Count:        rooms,
		Adults:       adults,
		Children:     children,
		ChildrenAges: childrenAges,
		Rate:         roomRef.Rate,
		Surcharges:   roomRef.Surcharges,
	})

	precheckRequest := &PreCheckRequest{
		PreCheckDetails: &PreCheckDetails{
			SearchId:         roomRef.SearchId,
			AllowDuplication: false,
			CheckIn:          hotelSearchRequest.CheckIn,
			CheckOut:         hotelSearchRequest.CheckOut,
			Hotel:            bookingHotel,
			Language:         m.ProfileLanguage,
			UserCountry:      m.ProfileUserCountry,
		},
	}

	httpClient := roomresutils.NewIntegrationHttp(m.PriceCheckEndPoint, m.CreateHttpHeaders())

	requestData, err := json.Marshal(precheckRequest)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - serialization", fmt.Sprintf("%v", precheckRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {

		logScope.LogEvent(roomresutils.EventTypeInfo1, "PreCheckRequest - request data", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(roomresutils.EventTypeInfo1) {
		logScope.LogEvent(roomresutils.EventTypeInfo1, "PreCheckRequest - response data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - request", fmt.Sprintf("%v", precheckRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - request", errResponse.Error())
	}

	var preCheckResponse *PreCheckResponse

	errResponse = json.Unmarshal(responseData, &preCheckResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - deserialization", fmt.Sprintf("%v", precheckRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "PreCheckRequest - deserialization", errResponse.Error())
	}

	return preCheckResponse
}
