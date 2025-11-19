package getaroom

import (
	"crypto/tls"
	"encoding/xml"
	"fmt"
	"net/http"
	"roomres/hbemodels/models"
	roomresutils "roomres/utils"
	"strings"
	"time"
)

func (m *GetaroomClient) SendSingleHotelSearchRequest(hotelSearchRequest *models.HotelSearchRequest, request *SearchRequest) *SearchResponse {

	if m.Settings.IgnoreSSL {
		http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	hotelId := strings.Split(hotelSearchRequest.HotelIds[0], "_")[1]

	searchEndPoint := fmt.Sprintf("%s/%s/room_availability", m.Settings.PropertyEndPoint, hotelId)
	// preBookingEndPoint := m.Settings.PropertyEndPoint;
	apiKey := m.Settings.ApiKey
	auth_token := m.Settings.SecretKey
	layout := "2006-01-02"
	check_in_date, _ := time.Parse(layout, hotelSearchRequest.CheckIn)
	check_out_date, _ := time.Parse(layout, hotelSearchRequest.CheckOut)
	formatted_checkin := check_in_date.Format("01/02/2006")
	formatted_checkout := check_out_date.Format("01/02/2006")

	var path = searchEndPoint + "?check_in=" + formatted_checkin + "&check_out=" +
		formatted_checkout + "&api_key=" + apiKey + "&auth_token=" + auth_token + request.Occupancy +
		"&transaction_id=123456" + "&booking_currency=" + m.Settings.Currency + "&lowest_by_type=true"

	//path += "&lowest_by_type=true"

	// var roomReference RoomReference
	// if (hotelSearchRequest.Details && len(hotelSearchRequest.SpecificRoomRefs)>0) {
	// 	type RoomReference struct {
	// 		RoomId string
	// 		RatePlanCode string
	// 	}
	// 	hotelId:=hotelSearchRequest.HotelIds[0]
	// 	s := strings.Split(hotelId, "_")
	// 	error:= json.Unmarshal([]byte(hotelSearchRequest.SpecificRoomRefs[0]),&roomReference)
	// 	fmt.Println("error",error)
	// 	preBookingPath := preBookingEndPoint + "/" +  s[1] + "/room_availability?" + request.Occupancy + "&" +"check_in="+ formatted_checkin + "&check_out=" + formatted_checkout + "&api_key="+ apiKey +"&auth_token="+ auth_token + "&room_id=" + roomReference.RoomId + "&rate_plan_code=" + roomReference.RatePlanCode + "&point_of_sale=web"
	// 	httpClient := roomresutils.NewIntegrationHttp(preBookingPath, m.CreateHttpSearchHeaders())
	// 	httpResponse := httpClient.SendRequestWithCompression(
	// 		&roomresutils.IntegrationHttpRequest{
	// 			Method:        "GET",
	// 		})
	// 	body := httpResponse.ResponseBody
	// 	var availabilityResponse *AvailabilityResponse
	// 	conv_error := xml.Unmarshal(body, &availabilityResponse)
	// 	if conv_error != nil {
	// 		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+"  Prebook - request", conv_error.Error())
	// 	}
	// 	if availabilityResponse.Status.Success == nil{
	// 		hotels := []*Hotel{}
	// 		return &SearchResponse{
	// 			Hotels: hotels,
	// 		}
	// 	}
	// }

	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+"  SendSingleHotelSearchRequest - request ", path)

	httpClient := roomresutils.NewIntegrationHttp(path, m.CreateHttpSearchHeaders())
	httpResponse := httpClient.SendRequestWithCompression(
		&roomresutils.IntegrationHttpRequest{
			Method: "GET",
		})
	body := httpResponse.ResponseBody

	logScope.LogEvent(roomresutils.EventTypeInfo3, m.GetProviderName()+"  SendSingleHotelSearchRequest - response ", string(body))

	if httpResponse.Err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+"  SendSingleHotelSearchRequest - request", httpResponse.Err.Error())
	}

	var availabilityResponse *AvailabilityResponse
	conv_error := xml.Unmarshal(body, &availabilityResponse)
	if conv_error != nil {
		logScope.LogEvent(roomresutils.EventTypeError, m.GetProviderName()+" SendSingleHotelSearchRequest Parsing- error", conv_error.Error())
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
