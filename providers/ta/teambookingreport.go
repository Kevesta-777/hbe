package ta

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"roomres/hbemodels/models"
	"strings"
	"time"

	"golang.org/x/net/html/charset"
)

func mapping_hbe_to_bookinglistrequest(request *models.BookingReportRequest) *TeamAmericaBookingReportRequest {
	return &TeamAmericaBookingReportRequest{
		FromDate: request.BookingDateFrom.Format("2006-01-02"),
		ToDate:   request.BookingDateTo.Format("2006-01-02"),
	}
}

func mapping_bookingreport_to_hbe(
	responses []*TeamAmericaRetrieveReservationResponse,
	request *models.BookingReportRequest,
	bookingReportResponse *models.BookingReportResponse,
) {
	bookings := []*models.BookingReport{}
	for _, responseData := range responses {
		if responseData.ReservationInformation == nil {
			continue
		}
		booking := responseData.ReservationInformation

		status := models.BookingReportStatusConfirmed
		if booking.ReservationStatus == "OK" {
			status = models.BookingReportStatusConfirmed
		} else {
			status = models.BookingReportStatusNotConfirmed
		}
		detail, _ := json.Marshal(booking)
		checkIn := ConvertToDate2(booking.BookItems[0].ItemDate)
		checkOut := checkIn.AddDate(0, 0, ConvertStringToInt(booking.BookItems[0].NumberOfNights))

		freeCancellationPolicy := GetFreeCancelDate(
			booking.BookItems[0].ItemCancellationPenalties,
			booking.BookItems[0].ItemDate)

		bookings = append(bookings, &models.BookingReport{
			Ref:              booking.ReservationNumber,
			InternalRef:      booking.BookingAgentReferenceNumber,
			CheckIn:          checkIn,
			CheckOut:         checkOut,
			BookingDate:      ConvertToDate2(booking.DateBooked),
			HotelSupplierRef: "",
			HotelName:        "",
			CityName:         booking.BookingAgentInfo.City,
			StatusRaw:        booking.ReservationStatus,
			Status:           status,
			NoRooms:          0,
			Total:            booking.TotalResNetPrice,
			Detail:           string(detail),
			FreeCancellation: freeCancellationPolicy,
		})
	}

	bookingReportResponse.Bookings = bookings
	//bookingReportResponse.MoreBookings = len(bookingReportResponse.Bookings) > 0
}

func (m *TeamAmericaClient) SendBookingReportRequest(request *TeamAmericaBookingReportRequest) *TeamAmericaBookingReportResponse {

	httpClient := NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders())

	request.UserName = m.Settings.UserName
	request.Password = m.Settings.Password

	fullRequestData := TeamAmericaRequest{
		SoapBody: &SoapBody{
			BodyData: request,
		},
		SoapEnv:    "http://schemas.xmlsoap.org/soap/envelope/",
		Xsd:        "http://www.wso2.org/php/xsd",
		SoapHeader: &SoapHeader{},
	}

	xmlStr, _ := xml.Marshal(fullRequestData)

	fmt.Printf("Request Data = %s\n", xmlStr)

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil
	}

	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	var fullResponse *BookingReportResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&fullResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v, %s\n", errResponse, errResponse)
		return nil
	}

	response := fullResponse.SoapBody
	fmt.Printf("response = %+v\n", *response.BookingReportInfo)
	return response
}

//local functions
func (m *TeamAmericaClient) SendBookingDetailRequests(requests []*TeamAmericaRetrieveReservationRequest) []*TeamAmericaRetrieveReservationResponse {
	closableChannel := NewClosableChannel()

	var responses []*TeamAmericaRetrieveReservationResponse

	var i int = 0
	var maxBatches int = m.NumberOfThreads

	if len(requests) < maxBatches {
		maxBatches = len(requests)
	}

	for i < maxBatches {
		go m.SendBookingDetailRequestChannel(closableChannel, requests[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = m.SmartTimeout

	for len(responses) < len(requests) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			if response == nil {
				responses = append(responses, nil)
			} else {
				responses = append(responses, response.(*TeamAmericaRetrieveReservationResponse))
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

func (m *TeamAmericaClient) SendBookingDetailRequestChannel(closableChannel *ClosableChannel, request *TeamAmericaRetrieveReservationRequest) {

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

func (m *TeamAmericaClient) SendBookingDetailRequest(request *TeamAmericaRetrieveReservationRequest) *TeamAmericaRetrieveReservationResponse {

	httpClient := NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders())

	request.UserName = m.Settings.UserName
	request.Password = m.Settings.Password

	fullRequestData := TeamAmericaRequest{
		SoapBody: &SoapBody{
			BodyData: request,
		},
		SoapEnv:    "http://schemas.xmlsoap.org/soap/envelope/",
		Xsd:        "http://www.wso2.org/php/xsd",
		SoapHeader: &SoapHeader{},
	}

	xmlStr, _ := xml.Marshal(fullRequestData)

	fmt.Printf("Request Data = %s\n", xmlStr)

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			RequestBody:          []byte(xmlStr),
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error:%+v\n", httpResponse.Err)
		return nil
	}

	fmt.Printf("Response = %s\n", httpResponse.ResponseBody)
	var fullResponse *RetrieveReservationResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&fullResponse)

	if errResponse != nil {
		fmt.Printf("error = %+v, %s\n", errResponse, errResponse)
		return nil
	}

	response := fullResponse.SoapBody
	return response
}
