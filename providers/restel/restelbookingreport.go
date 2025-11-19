package restel

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"roomres/hbemodels/models"
	"roomres/utils"
	"strings"
	"time"

	. "github.com/ahmetb/go-linq"
	"golang.org/x/net/html/charset"
)

func mapping_hbe_to_bookinglistrequest(request *models.BookingReportRequest) *LastReservationsRequest {
	FromYear := request.BookingDateFrom.Format("2006")
	FromMonth := request.BookingDateFrom.Format("01")
	FromDate := request.BookingDateFrom.Format("02")
	lastReservationsRequest := &LastReservationsRequest{
		LastReservationsRequestParam: &LastReservationsRequestParam{
			SearchMode: "4",
			FromDate:   FromDate,
			FromMonth:  FromMonth,
			FromYear:   FromYear,
		},
	}

	lastReservationsRequest.ServiceNumber = "8"
	return lastReservationsRequest
}

func (m *RestelClient) SendLastReservationRequest(request *LastReservationsRequest) *BookingReservationsResponse {

	serializer := NewSerializer(true)
	httpClient := NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders())

	requestData, _ := serializer.Serialize(request)

	bodyParameters := m.CreateHttpBodyParameters()
	bodyParameters["xml"] = string(requestData)
	fmt.Printf("SendLastReservationRequest, request data=%s\n", string(requestData))

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			//RequestBody:          requestData,
			BodyParameters: bodyParameters,
		})

	requestData = nil

	if httpResponse.Err != nil {
		fmt.Printf("Requst %s Error:%+v\n", requestData, httpResponse.Err)
		return nil
	}

	var response *BookingReservationsResponse
	fmt.Printf("SendLastReservationRequest, response=%s\n", string(httpResponse.ResponseBody))
	responseData := ReplaceSpecialCharacters(string(httpResponse.ResponseBody))

	decoder := xml.NewDecoder(strings.NewReader(responseData))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&response)

	if errResponse != nil {
		fmt.Printf("Requst %s error = %+v, %s\n", requestData, errResponse, errResponse)
		return nil
	}

	return response
}

//local functions
func (m *RestelClient) SendBookingDetailRequests(requests []*ReservationDetailRequest) []*ReservationDetailResponse {
	closableChannel := NewClosableChannel()

	var responses []*ReservationDetailResponse

	var i int = 0
	var maxBatches int = m.Settings.NumberOfThreads

	if len(requests) < maxBatches {
		maxBatches = len(requests)
	}

	for i < maxBatches {
		go m.SendBookingDetailRequestChannel(closableChannel, requests[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = m.Settings.SmartTimeout

	for len(responses) < len(requests) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			if response == nil {
				responses = append(responses, nil)
			} else {
				responses = append(responses, response.(*ReservationDetailResponse))
			}
		case <-time.After(time.Duration(float64(time.Second) * remaining)):
			break
		}
		time2 := time.Now()
		duration := time2.Sub(time1)

		totalTime = time.Duration(float64(time.Second) * (totalTime.Seconds() + duration.Seconds()))

		if totalTime.Seconds() >= float64(smartTimeout) {
			closableChannel.Close()
			break
		}

		if i < len(requests) {
			go m.SendBookingDetailRequestChannel(closableChannel, requests[i])
			i++
		}
	}

	return responses
}

func (m *RestelClient) SendBookingDetailRequestChannel(closableChannel *ClosableChannel, request *ReservationDetailRequest) {

	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	response := m.SendBookingDetailRequest(request)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- response
	})
}

func (m *RestelClient) SendBookingDetailRequest(request *ReservationDetailRequest) *ReservationDetailResponse {
	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	serializer := NewSerializer(true)
	httpClient := NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders())

	requestData, _ := serializer.Serialize(request)

	bodyParameters := m.CreateHttpBodyParameters()
	bodyParameters["xml"] = string(requestData)
	logScope.LogEvent(utils.EventTypeInfo3, m.GetProviderName()+" SendBookingDetailRequest - request data", fmt.Sprintf("%s", string(requestData)))

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			//RequestBody:          requestData,
			BodyParameters: bodyParameters,
		})

	requestData = nil

	if httpResponse.Err != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookingDetailRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookingDetailRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookingDetailRequest - error", httpResponse.Err.Error())
		return nil
	}

	if logScope.AllowLogging(utils.EventTypeInfo3) {
		logScope.LogEvent(utils.EventTypeInfo3, m.GetProviderName()+" SendBookingDetailRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	var response *ReservationDetailResponse

	responseData := ReplaceSpecialCharacters(string(httpResponse.ResponseBody))

	decoder := xml.NewDecoder(strings.NewReader(responseData))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&response)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookingDetailRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookingDetailRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookingDetailRequest - unmarshal error", errResponse.Error())
		return nil
	}

	return response
}

func mapping_bookingreport_to_hbe(
	responses []*ReservationDetailResponse,
	request *models.BookingReportRequest,
	bookingReportResponse *models.BookingReportResponse,
	bookingReservationParams []*BookingReservationParam,
) {
	bookings := []*models.BookingReport{}
	for _, responseData := range responses {
		if responseData.ReservationDetail == nil {
			continue
		}
		booking := responseData.ReservationDetail
		var reservations []*BookingReservationParam
		From(bookingReservationParams).Where(func(i interface{}) bool {

			return i.(*BookingReservationParam).BookingNumber == booking.BookingNumber

		}).ToSlice(&reservations)

		status := models.BookingReportStatusConfirmed
		if booking.BookingStatus == "C" || booking.BookingStatus == "F" {
			status = models.BookingReportStatusConfirmed
		} else {
			status = models.BookingReportStatusNotConfirmed
		}
		detail, _ := json.Marshal(booking)
		if booking.ReservationLine != nil {
			bookings = append(bookings, &models.BookingReport{
				Ref:              reservations[0].BookingNumber,
				InternalRef:      reservations[0].InternalBookingNumber,
				CheckIn:          ConvertToDate2(booking.ArrivalDate),
				CheckOut:         ConvertToDate2(booking.DepartureDate),
				BookingDate:      ConvertToDate2(booking.BookingDate),
				HotelSupplierRef: booking.ReservationLine.HotelCode,
				HotelName:        booking.ReservationLine.HotelName,
				CityName:         booking.ReservationLine.Province,
				StatusRaw:        booking.BookingStatus,
				Status:           status,
				NoRooms:          ConvertStringToInt(booking.ReservationLine.ReservationLineDetail.NumberOfRooms),
				Total:            ConvertStringToFloat32(booking.SalePrice),
				Currency:         reservations[0].CurrencyCode,
				Detail:           string(detail),
			})
		} else {
			bookings = append(bookings, &models.BookingReport{
				Ref:              reservations[0].BookingNumber,
				InternalRef:      reservations[0].InternalBookingNumber,
				CheckIn:          ConvertToDate2(booking.ArrivalDate),
				CheckOut:         ConvertToDate2(booking.DepartureDate),
				BookingDate:      ConvertToDate2(booking.BookingDate),
				HotelSupplierRef: reservations[0].HotelCode,
				HotelName:        reservations[0].HotelName,
				StatusRaw:        booking.BookingStatus,
				Status:           status,
				Total:            reservations[0].Price,
				Currency:         reservations[0].CurrencyCode,
				Detail:           string(detail),
			})
		}
	}

	bookingReportResponse.Bookings = bookings
	//bookingReportResponse.MoreBookings = len(bookingReportResponse.Bookings) > 0
}
