package getaroom

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"roomres/hbemodels/models"
	roomresutils "roomres/utils"
	"strings"
	"time"
)

/*
func (m *GetaroomClient) Prebook(hotelSearchRequest *models.HotelSearchRequest, request *SearchRequest) bool {
	apiKey := m.Settings.ApiKey
	auth_token := m.Settings.SecretKey
	var roomReference RoomReference
	layout := "2006-01-02"
	check_in_date, _ := time.Parse(layout, hotelSearchRequest.CheckIn)
	check_out_date, _ := time.Parse(layout, hotelSearchRequest.CheckOut)
	formatted_checkin := check_in_date.Format("01/02/2006")
	formatted_checkout := check_out_date.Format("01/02/2006")
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})
	preBookingEndPoint := m.Settings.PropertyEndPoint
	type RoomReference struct {
		RoomId       string
		RatePlanCode string
	}
	hotelId := hotelSearchRequest.HotelIds[0]
	s := strings.Split(hotelId, "_")
	error := json.Unmarshal([]byte(hotelSearchRequest.SpecificRoomRefs[0]), &roomReference)
	fmt.Println("error", error)
	preBookingPath := preBookingEndPoint + "/" + s[1] + "/room_availability?" + request.Occupancy + "&" + "check_in=" + formatted_checkin + "&check_out=" + formatted_checkout + "&api_key=" + apiKey + "&auth_token=" + auth_token + "&room_id=" + roomReference.RoomId + "&rate_plan_code=" + roomReference.RatePlanCode + "&point_of_sale=web"

	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" Prebook - request", fmt.Sprintf("%s", preBookingPath))

	httpClient := roomresutils.NewIntegrationHttp(preBookingPath, m.CreateHttpSearchHeaders())
	httpResponse := httpClient.SendRequestWithCompression(
		&roomresutils.IntegrationHttpRequest{
			Method: "GET",
		})
	body := httpResponse.ResponseBody

	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" Prebook - response", fmt.Sprintf("%s", body))

	var availabilityResponse *AvailabilityResponse
	conv_error := xml.Unmarshal(body, &availabilityResponse)
	if conv_error != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+"  Prebook - request", conv_error.Error())
	}
	if availabilityResponse.Status.Success == nil {
		return false
	}
	return true
}
 */

func (m *GetaroomClient) PrebookAvailability(hotelSearchRequest *models.HotelSearchRequest, request *SearchRequest) *SearchResponse {
	apiKey := m.Settings.ApiKey
	auth_token := m.Settings.SecretKey
	var roomReference RoomReference
	layout := "2006-01-02"
	check_in_date, _ := time.Parse(layout, hotelSearchRequest.CheckIn)
	check_out_date, _ := time.Parse(layout, hotelSearchRequest.CheckOut)
	formatted_checkin := check_in_date.Format("01/02/2006")
	formatted_checkout := check_out_date.Format("01/02/2006")
	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})
	preBookingEndPoint := m.Settings.PropertyEndPoint
	type RoomReference struct {
		RoomId       string
		RatePlanCode string
	}
	hotelId := hotelSearchRequest.HotelIds[0]
	s := strings.Split(hotelId, "_")
	error := json.Unmarshal([]byte(hotelSearchRequest.SpecificRoomRefs[0]), &roomReference)
	fmt.Println("error", error)
	preBookingPath := preBookingEndPoint + "/" + s[1] + "/room_availability?" + request.Occupancy + "&" + "check_in=" + formatted_checkin + "&check_out=" + formatted_checkout + "&api_key=" + apiKey + "&auth_token=" + auth_token + "&room_id=" + roomReference.RoomId + "&rate_plan_code=" + roomReference.RatePlanCode + "&booking_currency=" + m.Settings.Currency + "&point_of_sale=web"

	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" Prebook - request", fmt.Sprintf("%s", preBookingPath))

	httpClient := roomresutils.NewIntegrationHttp(preBookingPath, m.CreateHttpSearchHeaders())
	httpResponse := httpClient.SendRequestWithCompression(
		&roomresutils.IntegrationHttpRequest{
			Method: "GET",
		})
	body := httpResponse.ResponseBody

	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+" Prebook - response", fmt.Sprintf("%s", body))

	var availabilityResponse *AvailabilityResponse
	conv_error := xml.Unmarshal(body, &availabilityResponse)
	if conv_error != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+"  Prebook - request", conv_error.Error())
	}

	hotels := []*Hotel{}
	propertyIds := []string{}
	for _, roomStay := range availabilityResponse.RoomStays {
		if !contains(propertyIds, roomStay.Room.PropertyId) {
			propertyIds = append(propertyIds, roomStay.Room.PropertyId)
		}
	}

	for _, propertyId := range propertyIds {
		roomStays := []*RoomStay{}
		for _, roomStay := range availabilityResponse.RoomStays {
			if roomStay.Room.PropertyId == propertyId {
				roomStays = append(roomStays, roomStay)
			}
		}
		hotel := &Hotel{
			RoomStays:  roomStays,
			PropertyId: propertyId,
		}
		hotels = append(hotels, hotel)
	}
	return &SearchResponse{
		Hotels: hotels,
	}
}
