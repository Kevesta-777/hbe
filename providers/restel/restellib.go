package restel

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"roomres/hbemodels/models"
	"roomres/repository"
	"strings"
	"time"

	"roomres/utils"

	"golang.org/x/net/html/charset"
	//. "github.com/ahmetb/go-linq"
)

type RestelClient struct {
	Settings *RestelSettings

	/*
		HotelsPerBatch  int
		NumberOfThreads int
		SmartTimeout    int

		ProfileCurrency string //TODO:remove?
	*/

	SearchEndPoint                          string
	PreBookEndPoint                         string
	BookEndPoint                            string
	BookingCancellationEndPoint             string
	BookingCancellationConfirmationEndPoint string
	BookingInfoEndpoint                     string
	CxlFeeDetailEndpoint                    string
	CxlFeeInfomationEndpoint                string
	RemarksEndpoint                         string

	CommissionProvider models.ICommissionProvider
	//CreditCardInfo     *hbecommon.CreditCardInfo

	//RepositoryFactory  *repository.RepositoryFactory

	ProviderlogRepository repository.IProviderlogRepository

	Log utils.ILog
}

func NewHotelBookingProvider(hotelProviderSettings *models.HotelProviderSettings, log utils.ILog) *RestelClient {

	restelClient := &RestelClient{

		Log:                                     log,
		SearchEndPoint:                          "110",
		PreBookEndPoint:                         "202",
		BookEndPoint:                            "3",
		BookingCancellationEndPoint:             "3",
		BookingCancellationConfirmationEndPoint: "401",
		BookingInfoEndpoint:                     "15",
		CxlFeeDetailEndpoint:                    "144",
		CxlFeeInfomationEndpoint:                "142",
		RemarksEndpoint:                         "24",

		CommissionProvider: hotelProviderSettings.CommissionProvider,

		ProviderlogRepository: hotelProviderSettings.RepositoryFactory.CreateProviderlogRepository(),
	}

	var restelClientSettings RestelSettings
	err := json.Unmarshal([]byte(hotelProviderSettings.Metadata), &restelClientSettings)
	if err != nil {
		fmt.Printf("Error : Restel settings : %s", hotelProviderSettings.Metadata)
	}
	restelClient.Settings = &restelClientSettings

	if strings.ToUpper(hotelProviderSettings.ProfileCurrency) == "AUD" {
		restelClient.Settings.ProfileCurrency = "5"
	} else if strings.ToUpper(hotelProviderSettings.ProfileCurrency) == "USD" {
		restelClient.Settings.ProfileCurrency = "2"
	} else if strings.ToUpper(hotelProviderSettings.ProfileCurrency) == "NZD" {
		restelClient.Settings.ProfileCurrency = "2" //MARKET SPECIFIC LOGIC
	} else if strings.ToUpper(hotelProviderSettings.ProfileCurrency) == "INR" {
		restelClient.Settings.ProfileCurrency = "2" //MARKET SPECIFIC LOGIC
	}

	return restelClient
}

func (m *RestelClient) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
}

func (m *RestelClient) CreateHttpBodyParameters() map[string]string {
	return map[string]string{
		"clausu":    m.Settings.UserPassword,
		"codigousu": m.Settings.UserCode,
		"afiliacio": m.Settings.Client,
		"secacc":    m.Settings.AccessCode,
	}
}

func (m *RestelClient) CreateHttpSearchHeaders() map[string]string {
	return map[string]string{
		"Content-Type":    "application/x-www-form-urlencoded",
		"Accept":          "*/*",
		"Accept-Encoding": "gzip, deflate",
	}
}

// Plugin APIs
func (m *RestelClient) SearchRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {
	//fmt.Printf("search request data = %+v\n", hotelSearchRequest)
	hotelSearchResponse := &models.HotelSearchResponse{}
	// if len(hotelSearchRequest.RequestedRooms) > 1 {
	// 	return hotelSearchResponse
	// }

	if CheckMaxNumberOfRooms(hotelSearchRequest) && CheckMaxNumberOfPax(hotelSearchRequest) && hotelSearchRequest.CheckTreshold(12) {
		if hotelSearchRequest.RequestedRooms[0].Children > 0 {
			return hotelSearchResponse
		}
		requests := mapping_hbe_to_searchrequest(hotelSearchRequest)
		for _, req := range requests {
			req.ServiceNumber = m.SearchEndPoint
			req.RestelSearchParam.Affiliation = m.Settings.AgencyAffiliation
			req.RestelSearchParam.UserCode = m.Settings.AgencyUserCode
			req.RestelSearchParam.GuestNationality = m.Settings.GuestNationality
		}
		requests = GroupSearchRequestsByCity(requests)
		requests = SplitBatchSearchRequests(requests, m.Settings.HotelsPerBatch)
		//fmt.Printf("multiple search requests count : %d\n", len(requests))

		response := m.SendSearchRequests(requests)

		//fmt.Printf("Result hotel counts = %d\n", len(response.ParamResult.HotelResults.Hotels))
		roomCxlResponses := []*CancelFeeDetailResponse{}

		if hotelSearchRequest.Details && len(hotelSearchRequest.SpecificRoomRefs) > 0 {
			var searchRoomRefs []*ShortRoomRef

			for _, roomRefStr := range hotelSearchRequest.SpecificRoomRefs {
				var shortRoomRef ShortRoomRef
				err := json.Unmarshal([]byte(roomRefStr), &shortRoomRef)
				if err != nil {
					fmt.Printf("Cannot parse specialRoomRef = %s\n", roomRefStr)
				} else {
					searchRoomRefs = append(searchRoomRefs, &shortRoomRef)
				}
			}

			if response.ParamResult.HotelResults != nil && len(response.ParamResult.HotelResults.Hotels) > 0 {
				//call room cxl policy request only when case 3
				hotel := response.ParamResult.HotelResults.Hotels[0]

				if len(searchRoomRefs) > 0 {
					for _, roomPlan := range hotel.HotelRestrict.RoomPlans {
						var roomLines []*RoomLine
						for _, roomLine := range roomPlan.RoomLine {

							//should check specifiedRoomRefs
							isMatch := false
							for _, searchRoomRef := range searchRoomRefs {
								if searchRoomRef.AdultChildren != "" && hotel.HotelRestrict.AdultChldren != searchRoomRef.AdultChildren {
									continue
								}
								if searchRoomRef.RoomType != "" && roomPlan.RoomType != searchRoomRef.RoomType {
									continue
								}
								if searchRoomRef.MealPlanType != "" && roomLine.MealPlanType != searchRoomRef.MealPlanType {
									continue
								}
								if searchRoomRef.RefundableType != "" && roomLine.FeeRate != searchRoomRef.RefundableType {
									continue
								}

								/*if searchRoomRef.MinPrice != "" && ConvertStringToFloat32(roomLine.PlanPrice) < ConvertStringToFloat32(searchRoomRef.MinPrice) {
									continue
								}

								if searchRoomRef.MaxPrice != "" && ConvertStringToFloat32(roomLine.PlanPrice) > ConvertStringToFloat32(searchRoomRef.MaxPrice) {
									continue
								}*/
								isMatch = true
								break
							}

							if !isMatch {
								continue
							}

							roomLines = append(roomLines, roomLine)
						}
						roomPlan.RoomLine = roomLines
					}
				}

				var cancelFeeRequests []*CancelFeeDetailRequest
				for _, roomPlan := range hotel.HotelRestrict.RoomPlans {
					for _, roomLine := range roomPlan.RoomLine {
						fmt.Printf("Hotel=%s, plan=%s\n", hotel.HotelCode, roomLine.CompressedAvailability)
						cancelFeeDetailRequest := &CancelFeeDetailRequest{
							CancelFeeDetailRequestParam: &CancelFeeDetailRequestParam{
								Hotel:       hotel.HotelCode,
								BookingLine: roomLine.CompressedAvailability,
								Lang:        2,
							},
						}
						cancelFeeDetailRequest.ServiceNumber = m.CxlFeeDetailEndpoint
						cancelFeeRequests = append(cancelFeeRequests, cancelFeeDetailRequest)
					}
				}
				roomCxlResponses = m.SendCancelFeeDetailRequests(cancelFeeRequests)
			}
		}

		m.mapping_searchresponse_to_hbe(
			response,
			hotelSearchRequest,
			hotelSearchResponse,
			roomCxlResponses,
			//m.Log.StartLogScope(utils.LogScopeRef{}),
		)
	}

	return hotelSearchResponse
}

func (m *RestelClient) MakeBooking(hbeBookingRequest *models.BookingRequest) *models.BookingResponse {

	//set credit card information from restel client information
	//hbeBookingRequest.CreditCardInfo = m.Settings.CreditCardInfo

	preBookRequests := mapping_hbe_bookingrequest_to_prebookrequest(hbeBookingRequest)
	fmt.Printf("Request counts = %d\n", len(preBookRequests))

	preBookRequests = []*PreBookRequest{preBookRequests[0]}

	for _, req := range preBookRequests {
		req.ServiceNumber = m.PreBookEndPoint
	}

	preBookResponses := m.SendPreBookRequests(preBookRequests)

	fmt.Printf("pre booking responses : %d\n", len(preBookResponses))
	preBookResponse := preBookResponses[0]
	fmt.Printf("pre booking response : %+v\n", preBookResponse)
	if preBookResponse != nil && preBookResponse.ParamPreBookResult.ReservationStatus == "00" {
		//Success Booking reservation
		if (preBookResponse.ParamPreBookResult.TotalReservationAmount-hbeBookingRequest.Total)/hbeBookingRequest.Total > 0.05 {
			return &models.BookingResponse{
				BookingStatus: models.BookingStatusFailedRestartEnum,
				ErrorMessages: []*models.ErrorMessage{
					&models.ErrorMessage{
						Message: "The hotel room rate has changed since your selection. Please confirm that you are willing to accept the new rate and re-submit the booking.",
					},
				},
			}
		}

		bookRequest := &ConfirmBookRequest{
			RestelConfirmBookingParam: &RestelConfirmBookingParam{},
		}
		bookRequest.ServiceNumber = m.BookEndPoint
		makeBookingConfirmRequest(hbeBookingRequest, preBookResponse, bookRequest)

		bookResponse := m.SendBookRequest(bookRequest, hbeBookingRequest)

		hbeBookingResponse := &models.BookingResponse{}

		cancelFeeInformationRequest := &CancelFeeInformationRequest{
			CancelFeeInformationRequestParam: &CancelFeeInformationRequestParam{
				UserCode:      m.Settings.AccessCode,
				BookingNumber: ConvertStringToInt(bookResponse.ConfirmBookResponseParam.BookingNumber),
				Lang:          2,
			},
		}
		roomCxlResponses := m.SendCancelFeeInformationRequest(cancelFeeInformationRequest)

		lin := preBookRequests[0].RestelBookingParam.SimpleLines.CompressedAvailability[0]
		checkInStr := strings.Split(lin, "#")[7]
		checkInDate, _ := time.Parse("20060102", checkInStr)
		hbeBookingRequest.CheckIn = checkInDate.Format("2006-01-02")

		m.mapping_bookresponse_to_hbe(bookResponse, preBookResponse, hbeBookingResponse, roomCxlResponses, hbeBookingRequest)
		hbeBookingResponse.BookingLog = utils.GenerateProviderBookingGenericJsonFromObject(bookResponse)

		return hbeBookingResponse
	} else {
		//Faile to booking reservation
		return &models.BookingResponse{
			BookingStatus: models.BookingStatusFailedEnum,
			ErrorMessages: []*models.ErrorMessage{
				&models.ErrorMessage{Message: preBookResponse.ParamPreBookResult.Reservado2}},
			BookingLog: utils.GenerateProviderBookingGenericJsonFromObject(preBookResponse),
		}
	}
}

func (m *RestelClient) CancelBooking(hbeBookingCancelRequest *models.BookingCancelRequest) *models.BookingCancelResponse {

	bookingIds := strings.Split(hbeBookingCancelRequest.Ref, "|")

	if len(bookingIds) != 2 {

		hbeBookingCancelResponse := &models.BookingCancelResponse{}
		hbeBookingCancelResponse.Status = "Failed"
		hbeBookingCancelResponse.ErrorMessages = []*models.ErrorMessage{
			&models.ErrorMessage{Message: "Incorrect Restel Booking Reference"}}

		return hbeBookingCancelResponse
	}

	bookCancelRequest := &CancelConfirmedBookRequest{}
	bookCancelRequest.ServiceNumber = m.BookingCancellationConfirmationEndPoint
	bookCancelRequest.CancelConfirmedBookRequestParam = &CancelConfirmedBookRequestParam{
		BookingNumber:      bookingIds[0],
		ShortBookingNumber: bookingIds[1],
	}

	bookCancelResponse := m.SendCancelBookingConfirmRequest(bookCancelRequest, hbeBookingCancelRequest)

	hbeBookingCancelResponse := &models.BookingCancelResponse{}

	mapping_cancelresponse_to_hbe(bookCancelResponse, hbeBookingCancelResponse)

	return hbeBookingCancelResponse
}

/*
func (m *RestelClient) CancelBooking(hbeBookingCancelRequest *hbecommon.BookingCancelRequest) *hbecommon.BookingCancelResponse {

	bookCancelRequest := &ConfirmBookRequest{}
	bookCancelRequest.ServiceNumber = m.BookingCancellationConfirmationEndPoint
	bookCancelRequest.RestelConfirmBookingParam = &RestelConfirmBookingParam{
		BookingNumber: hbeBookingCancelRequest.Ref,
		Action:        "AI",
	}

	bookCancelResponse := m.SendBookRequest(bookCancelRequest)

	hbeBookingCancelResponse := &hbecommon.BookingCancelResponse{}

	mapping_precancelresponse_to_hbe(bookCancelResponse, hbeBookingCancelResponse)

	return hbeBookingCancelResponse
}
*/

func (m *RestelClient) CancelBookingConfirm(hbeBookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest) *models.BookingCancelConfirmationResponse {

	hbeBookingCancelConfirmationResponse := &models.BookingCancelConfirmationResponse{}
	/*
		bookCancelRequest := &CancelConfirmedBookRequest{}
		bookCancelRequest.ServiceNumber = m.BookingCancellationConfirmationEndPoint
		bookCancelRequest.CancelConfirmedBookRequestParam = &CancelConfirmedBookRequestParam{
			BookingNumber:      hbeBookingCancelConfirmationRequest.Ref,
			ShortBookingNumber: hbeBookingCancelConfirmationRequest.InternalRef,
		}

		bookCancelResponse := m.SendCancelBookingConfirmRequest(bookCancelRequest)


		mapping_cancelresponse_to_hbe(bookCancelResponse, hbeBookingCancelConfirmationResponse)
	*/
	return hbeBookingCancelConfirmationResponse
}

func (m *RestelClient) GetBookingInfo(request *models.BookingInfoRequest) *models.BookingInfoResponse {

	bookingInfoRequest := &ReservationDetailRequest{}
	bookingInfoRequest.ServiceNumber = "11"
	bookingInfoRequest.ReservationDetailRequestParam = &ReservationDetailRequestParam{
		BookingNumber:    strings.Split(request.BookingId, "|")[0], //TODO:hard code temporary
		HotelAffiliation: m.Settings.AgencyAffiliation,             //english
	}

	bookInfoResponse := m.SendBookingDetailRequest(bookingInfoRequest)

	hbeBookingInfoResponse := &models.BookingInfoResponse{}

	if bookInfoResponse.ReservationDetail != nil {
		detail, _ := json.Marshal(bookInfoResponse.ReservationDetail)
		reservationLine := bookInfoResponse.ReservationDetail.ReservationLine
		Country := "-"
		City := "-"
		Hotel := "-"
		HotelId := "-"
		RoomType := "-"
		Currency := "-"
		RoomsNo := 0

		if reservationLine != nil {
			Country = bookInfoResponse.ReservationDetail.ReservationLine.Country
			City = bookInfoResponse.ReservationDetail.ReservationLine.Province
			Hotel = bookInfoResponse.ReservationDetail.ReservationLine.HotelName
			HotelId = bookInfoResponse.ReservationDetail.ReservationLine.HotelCode
			RoomType = bookInfoResponse.ReservationDetail.ReservationLine.ReservationLineDetail.RoomType
			Currency = bookInfoResponse.ReservationDetail.ReservationLine.ReservationLineDetail.CurrencyCode
			RoomsNo = ConvertStringToInt(bookInfoResponse.ReservationDetail.ReservationLine.ReservationLineDetail.NumberOfRooms)
		}

		hbeBookingInfoResponse = &models.BookingInfoResponse{
			HotelSupplierId: bookInfoResponse.ReservationDetail.InternalRef,
			BookingId:       bookInfoResponse.ReservationDetail.BookingNumber,
			Status:          bookInfoResponse.ReservationDetail.BookingStatus,
			Country:         Country,
			City:            City,
			Hotel:           Hotel,
			HotelId:         HotelId,
			CheckIn:         ConvertToDate2(bookInfoResponse.ReservationDetail.ArrivalDate).Format(IsoLayout),
			CheckOut:        ConvertToDate2(bookInfoResponse.ReservationDetail.DepartureDate).Format(IsoLayout),
			RoomsNo:         RoomsNo,
			RoomType:        RoomType,
			NetAmount:       ConvertStringToFloat32(bookInfoResponse.ReservationDetail.SalePriceWithoutCommission),
			Fee:             ConvertStringToFloat32(bookInfoResponse.ReservationDetail.AgencyCommission),
			TotalAmount:     ConvertStringToFloat32(bookInfoResponse.ReservationDetail.SalePrice),
			Currency:        Currency,
			Detail:          string(detail),
		}
	}

	return hbeBookingInfoResponse
}

func (m *RestelClient) SendSpecialRequest(bookingSpecialRequestRequest *models.BookingSpecialRequestRequest) *models.BookingSpecialRequestResponse {
	return nil
}

func (m *RestelClient) GetRoomCxl(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlResponse {
	request := &CancelFeeDetailRequest{}
	request.ServiceNumber = m.CxlFeeDetailEndpoint

	//roomCxlRequest to request
	var ref RoomLine
	json.Unmarshal([]byte(roomCxlRequest.RoomRef), &ref)

	//fmt.Printf("BookingLines = %s\n", ref.RoomLine.CompressedAvailability)
	hotelIdIndexes := strings.Split(GetRawHotelId(roomCxlRequest.HotelId), "|")
	request.CancelFeeDetailRequestParam = &CancelFeeDetailRequestParam{
		Hotel:       hotelIdIndexes[0],
		BookingLine: ref.CompressedAvailability,
		Lang:        2,
	}

	response := m.SendCancelFeeDetailRequest(request)

	hbeResponse := &models.RoomCxlResponse{}

	compressData := ref.CompressedAvailability[0]
	params := strings.Split(compressData, "#")

	checkInDate, _ := time.Parse("20060102", params[7])

	mapping_cancelfeedetail_to_hbe(response, hbeResponse, checkInDate.Format("2006-01-02"))

	return hbeResponse
}

func (m *RestelClient) GetRemarkDetail(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlResponse {
	request := &HotelRemarkRequest{}
	request.ServiceNumber = m.RemarksEndpoint

	//roomCxlRequest to request
	var ref RoomLine
	json.Unmarshal([]byte(roomCxlRequest.RoomRef), &ref)

	//fmt.Printf("BookingLines = %s\n", ref.RoomLine.CompressedAvailability)
	hotelIdIndexes := strings.Split(GetRawHotelId(roomCxlRequest.HotelId), "|")
	request.HomeRemarkRequestParam = &HomeRemarkRequestParam{
		Hotel:       hotelIdIndexes[0],
		BookingLine: ref.CompressedAvailability,
		Lang:        2,
	}

	response := m.SendHotelRemarkRequest(request)

	hbeResponse := &models.RoomCxlResponse{}

	if response.HomeRemarkResponseParam.HotelRemark != nil {
		observations := response.HomeRemarkResponseParam.HotelRemark.Observaciones
		description := ""
		for _, item := range observations {
			fromDate, _ := time.Parse("20060102", item.FromDate)
			toDate, _ := time.Parse("20060102", item.ToDate)
			description += "From " + fromDate.Format("02/01/2006") + " to " + toDate.Format("02/01/2006") + ", " + item.Remark + "<br />"
		}
		hbeResponse.Description = description
	}

	return hbeResponse
}

func (m *RestelClient) GetBookingCxl(bookingCxlRequest *models.BookingCancelRequest) *models.RoomCxlResponse {
	request := &CancelFeeInformationRequest{}

	//fmt.Printf("BookingLines = %s\n", ref.RoomLine.CompressedAvailability)
	request.CancelFeeInformationRequestParam = &CancelFeeInformationRequestParam{
		UserCode:      m.Settings.AccessCode,
		BookingNumber: ConvertStringToInt(bookingCxlRequest.Ref),
		Lang:          2,
	}

	response := m.SendCancelFeeInformationRequest(request)

	hbeResponse := &models.RoomCxlResponse{}

	var descriptions = []string{}

	for _, item := range response.CancelFeeDetailResponseParam.CancelPolicies {
		descriptions = append(descriptions, item.Description)
	}

	hbeResponse.Description = strings.Join(descriptions, "\n")

	return hbeResponse
}

func (m *RestelClient) ListBookingReport(request *models.BookingReportRequest) *models.BookingReportResponse {
	//fmt.Printf("search request data = %+v\n", hotelSearchRequest)

	reportRequest := mapping_hbe_to_bookinglistrequest(request)

	response := m.SendLastReservationRequest(reportRequest)

	bookingDetailRequests := []*ReservationDetailRequest{}
	for _, book := range response.BookingReservationParams {
		bookingDetailRequest := &ReservationDetailRequest{
			ReservationDetailRequestParam: &ReservationDetailRequestParam{
				BookingNumber:    book.BookingNumber,
				HotelAffiliation: book.Affiliation,
			},
		}
		bookingDetailRequest.ServiceNumber = "11"
		bookingDetailRequests = append(bookingDetailRequests, bookingDetailRequest)
	}

	bookingDetailResponses := m.SendBookingDetailRequests(bookingDetailRequests)
	bookingReportResponse := &models.BookingReportResponse{}

	mapping_bookingreport_to_hbe(
		bookingDetailResponses,
		request,
		bookingReportResponse,
		response.BookingReservationParams,
	)

	return bookingReportResponse
}

func (m *RestelClient) Init() {

}

func (m *RestelClient) SendPreBookRequest(preBookRequest *PreBookRequest, allowLogging bool) *PreBookResponse {
	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	serializer := NewSerializer(true)
	httpClient := NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders())

	requestData, _ := serializer.Serialize(preBookRequest)

	if logScope.AllowLogging(utils.EventTypeInfo1) {
		logScope.LogEvent(utils.EventTypeInfo1, m.GetProviderName()+" SendPreBookRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
	}

	bodyParameters := m.CreateHttpBodyParameters()
	bodyParameters["xml"] = string(requestData)

	m.ProviderlogRepository.CreateLogRecord(
		RestelProviderId, repository.ProviderLogType_PriceCheckRequest, preBookRequest.RestelBookingParam.InternalUse, string(requestData))

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			//RequestBody:          requestData,
			BodyParameters: bodyParameters,
		})

	requestData = nil

	m.ProviderlogRepository.CreateLogRecord(
		RestelProviderId, repository.ProviderLogType_PriceCheckResponse, preBookRequest.RestelBookingParam.InternalUse, string(httpResponse.ResponseBody))

	if httpResponse.Err != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendPreBookRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendPreBookRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendPreBookRequest - error", httpResponse.Err.Error())
		return nil
	}

	if logScope.AllowLogging(utils.EventTypeInfo1) {
		logScope.LogEvent(utils.EventTypeInfo1, m.GetProviderName()+" SendPreBookRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	var preBookResponse *PreBookResponse

	responseData := ReplaceSpecialCharacters(string(httpResponse.ResponseBody))

	decoder := xml.NewDecoder(strings.NewReader(responseData))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&preBookResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendPreBookRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendPreBookRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendPreBookRequest - unmarshal error", errResponse.Error())
		return nil
	}

	preBookResponse.RequestString = string(requestData)
	preBookResponse.ResponseString = responseData

	return preBookResponse
}

func (m *RestelClient) SendBookRequest(bookRequest *ConfirmBookRequest, hbeBookingRequest *models.BookingRequest) *ConfirmBookResponse {
	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	serializer := NewSerializer(true)
	httpClient := NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders())

	requestData, _ := serializer.Serialize(bookRequest)
	if logScope.AllowLogging(utils.EventTypeInfo1) {
		logScope.LogEvent(utils.EventTypeInfo1, m.GetProviderName()+" SendBookRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
	}

	bodyParameters := m.CreateHttpBodyParameters()
	bodyParameters["xml"] = string(requestData)

	m.ProviderlogRepository.CreateLogRecord(RestelProviderId, repository.ProviderLogType_BookingMakeRequest, hbeBookingRequest.InternalRef, string(requestData))

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			//RequestBody:          requestData,
			BodyParameters: bodyParameters,
		})

	m.ProviderlogRepository.CreateLogRecord(RestelProviderId, repository.ProviderLogType_BookingMakeResponse, hbeBookingRequest.InternalRef, string(httpResponse.ResponseBody))

	requestData = nil

	if httpResponse.Err != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookRequest - error", httpResponse.Err.Error())
		return nil
	}

	if logScope.AllowLogging(utils.EventTypeInfo1) {
		logScope.LogEvent(utils.EventTypeInfo1, m.GetProviderName()+" SendBookRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	var bookResponse *ConfirmBookResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&bookResponse)

	bookResponse.RequestString = string(requestData)
	bookResponse.ResponseString = string(httpResponse.ResponseBody)
	//errResponse := xml.Unmarshal(httpResponse.ResponseBody, &searchResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookRequest - unmarshal error", errResponse.Error())
		return nil
	}

	return bookResponse
}

func (m *RestelClient) SendCancelBookingConfirmRequest(bookCancelRequest *CancelConfirmedBookRequest, hbeBookingCancelRequest *models.BookingCancelRequest) *CancelConfirmedBookResponse {
	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	serializer := NewSerializer(true)
	httpClient := NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders())

	requestData, _ := serializer.Serialize(bookCancelRequest)
	if logScope.AllowLogging(utils.EventTypeInfo1) {
		logScope.LogEvent(utils.EventTypeInfo1, m.GetProviderName()+" SendCancelBookingConfirmRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
	}

	bodyParameters := m.CreateHttpBodyParameters()
	bodyParameters["xml"] = string(requestData)

	m.ProviderlogRepository.CreateLogRecord(RestelProviderId, repository.ProviderLogType_BookingCancelRequest, hbeBookingCancelRequest.InternalRef, string(requestData))

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "POST",
			UrlParameters:        "",
			RequestBodySpecified: true,
			//RequestBody:          requestData,
			BodyParameters: bodyParameters,
		})

	m.ProviderlogRepository.CreateLogRecord(RestelProviderId, repository.ProviderLogType_BookingCancelResponse, hbeBookingCancelRequest.InternalRef, string(httpResponse.ResponseBody))

	requestData = nil

	if httpResponse.Err != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendCancelBookingConfirmRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendCancelBookingConfirmRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendCancelBookingConfirmRequest - error", httpResponse.Err.Error())
		return nil
	}

	if logScope.AllowLogging(utils.EventTypeInfo1) {
		logScope.LogEvent(utils.EventTypeInfo1, m.GetProviderName()+" SendCancelBookingConfirmRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	var bookResponse *CancelConfirmedBookResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&bookResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendCancelBookingConfirmRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendCancelBookingConfirmRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendCancelBookingConfirmRequest - unmarshal error", errResponse.Error())
		return nil
	}

	return bookResponse
}

func (m *RestelClient) SendBookingInfoRequest(bookInfoRequest *BookingInfoRequest) *BookingInfoResponse {
	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	serializer := NewSerializer(true)
	httpClient := NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders())

	requestData, _ := serializer.Serialize(bookInfoRequest)
	if logScope.AllowLogging(utils.EventTypeInfo1) {
		logScope.LogEvent(utils.EventTypeInfo1, m.GetProviderName()+" SendBookingInfoRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
	}

	bodyParameters := m.CreateHttpBodyParameters()
	bodyParameters["xml"] = string(requestData)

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
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookingInfoRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookingInfoRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookingInfoRequest - error", httpResponse.Err.Error())
		return nil
	}

	if logScope.AllowLogging(utils.EventTypeInfo1) {
		logScope.LogEvent(utils.EventTypeInfo1, m.GetProviderName()+" SendBookingInfoRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	var bookResponse *BookingInfoResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&bookResponse)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookingInfoRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookingInfoRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendBookingInfoRequest - unmarshal error", errResponse.Error())
		return nil
	}

	return bookResponse
}

func (m *RestelClient) SendPreBookRequests(preBookRequests []*PreBookRequest) []*PreBookResponse {

	//fmt.Printf("SendSearchRequests - Start %d\n", len(searchRequests))
	//var requestChannel chan *SearchResponse = make(chan *SearchResponse)
	closableChannel := NewClosableChannel()

	var responses []*PreBookResponse

	var i int = 0
	var maxBatches int = m.Settings.NumberOfThreads

	if len(preBookRequests) < maxBatches {
		maxBatches = len(preBookRequests)
	}

	for i < maxBatches {
		go m.SendPreBookRequestChannel(closableChannel, preBookRequests[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = m.Settings.SmartTimeout

	if len(preBookRequests) > 0 {
		smartTimeout = 30
	}

	for len(responses) < len(preBookRequests) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			responses = append(responses, response.(*PreBookResponse))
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

		if i < len(preBookRequests) {
			go m.SendPreBookRequestChannel(closableChannel, preBookRequests[i])
			i++
		}
	}

	return responses
}

func (m *RestelClient) SendPreBookRequestChannel(closableChannel *ClosableChannel, preBookRequest *PreBookRequest) {

	//("SendSearchRequestChannel : %+v, %+v\n", closableChannel, searchRequest)

	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	preBookResponse := m.SendPreBookRequest(preBookRequest, true)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- preBookResponse
	})
}

func (m *RestelClient) SendHotelRemarkRequest(request *HotelRemarkRequest) *HotelRemarkResponse {
	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	serializer := NewSerializer(true)
	httpClient := NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders())

	requestData, _ := serializer.Serialize(request)

	if logScope.AllowLogging(utils.EventTypeInfo1) {
		logScope.LogEvent(utils.EventTypeInfo1, m.GetProviderName()+" SendHotelRemarkRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
	}

	bodyParameters := m.CreateHttpBodyParameters()
	bodyParameters["xml"] = string(requestData)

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
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendHotelRemarkRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendHotelRemarkRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendHotelRemarkRequest - error", httpResponse.Err.Error())
		return nil
	}

	if logScope.AllowLogging(utils.EventTypeInfo1) {
		logScope.LogEvent(utils.EventTypeInfo1, m.GetProviderName()+" SendHotelRemarkRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	var response *HotelRemarkResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&response)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendHotelRemarkRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendHotelRemarkRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendHotelRemarkRequest - unmarshal error", errResponse.Error())
		return nil
	}

	return response
}

func (m *RestelClient) SendRemarksRequest(request *RemarksRequest) *RemarksResponse {
	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	serializer := NewSerializer(true)
	httpClient := NewIntegrationHttp(m.Settings.BaseEndPoint, m.CreateHttpHeaders())

	requestData, _ := serializer.Serialize(request)

	if logScope.AllowLogging(utils.EventTypeInfo1) {
		logScope.LogEvent(utils.EventTypeInfo1, m.GetProviderName()+" SendRemarksRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
	}

	bodyParameters := m.CreateHttpBodyParameters()
	bodyParameters["xml"] = string(requestData)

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
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendRemarksRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendRemarksRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendRemarksRequest - error", httpResponse.Err.Error())
		return nil
	}

	if logScope.AllowLogging(utils.EventTypeInfo1) {
		logScope.LogEvent(utils.EventTypeInfo1, m.GetProviderName()+" SendRemarksRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
	}

	var response *RemarksResponse

	decoder := xml.NewDecoder(strings.NewReader(string(httpResponse.ResponseBody)))
	decoder.CharsetReader = charset.NewReaderLabel
	errResponse := decoder.Decode(&response)

	if errResponse != nil {
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendRemarksRequest - request", fmt.Sprintf("%s %s", m.Settings.BaseEndPoint, requestData))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendRemarksRequest - response", fmt.Sprintf("%s", string(httpResponse.ResponseBody)))
		logScope.LogEvent(utils.EventTypeError, m.GetProviderName()+" SendRemarksRequest - unmarshal error", errResponse.Error())
		return nil
	}

	return response
}
func (m *RestelClient) FindBookingInfo(request *models.FindBookingInfoRequest) *models.BookingInfoResponse {
	return &models.BookingInfoResponse{HotelPhoneNumber: ""}
}
