package directsupplier

import (
	"bytes"
	"encoding/json"
	"fmt"
	dsaction "roomres/action/directsupplier"
	"roomres/hbemodels/models"
	"roomres/model/directsupplier"
	"roomres/repository"
	"roomres/utils"
	roomresutils "roomres/utils"
	"strconv"
	"time"
)

type DirectSupplierSettings struct {
	PartnerId int `json:"PartnerId"`
}

type DirectSupplierClient struct {
	HotelsPerBatch  int
	NumberOfThreads int
	SmartTimeout    int

	Settings *DirectSupplierSettings

	ProviderId int

	CommissionProvider    models.ICommissionProvider
	RepositoryFactory     *repository.RepositoryFactory
	ProviderlogRepository repository.IProviderlogRepository
	DirectSupplierAction  *dsaction.DirectSupplierAction
	Log                   roomresutils.ILog
}

func NewHotelBookingProvider(hotelProviderSettings *models.HotelProviderSettings, logging roomresutils.ILog) *DirectSupplierClient {

	directSupplierClient := &DirectSupplierClient{

		Log: logging,

		SmartTimeout:          hotelProviderSettings.SmartTimeout,
		HotelsPerBatch:        hotelProviderSettings.HotelsPerBatch,
		NumberOfThreads:       hotelProviderSettings.NumberOfThreads,
		CommissionProvider:    hotelProviderSettings.CommissionProvider,
		RepositoryFactory:     hotelProviderSettings.RepositoryFactory,
		DirectSupplierAction:  dsaction.NewDirectSupplierActionFromProvider(hotelProviderSettings.RepositoryFactory),
		ProviderlogRepository: hotelProviderSettings.RepositoryFactory.CreateProviderlogRepository(),
		ProviderId:            hotelProviderSettings.ProviderId,
	}

	var directSupplierSettings *DirectSupplierSettings

	err := json.Unmarshal([]byte(hotelProviderSettings.Metadata), &directSupplierSettings)

	if err != nil {
		logging.LogEvent(roomresutils.EventTypeError, "DirectSupplier settings", fmt.Sprintf("%s", hotelProviderSettings.Metadata))
	}

	directSupplierClient.Settings = directSupplierSettings

	return directSupplierClient
}

func (m *DirectSupplierClient) SearchRequest(hbeHotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {
	if !hbeHotelSearchRequest.Details {
		hotelIds := []int{}
		for _, hotelId := range hbeHotelSearchRequest.HotelIds {
			/*intVar, _ := strconv.Atoi(hotelId)
			hotelIds = append(hotelIds, intVar)*/

			hotelIds = append(hotelIds, dsaction.HbeHotelRefToDSHotelId(hotelId))
		}

		rooms := hbeHotelSearchRequest.RequestedRooms

		maxCapacityRoom := models.FindMaxCapacityRoomRequest(rooms)

		capacity := &directsupplier.RoomCapacity{
			Adults:       maxCapacityRoom.Adults,
			Children:     maxCapacityRoom.Children,
			ChildrenAges: []int{},
		}

		for _, guest := range maxCapacityRoom.ChildAges {
			capacity.ChildrenAges = append(capacity.ChildrenAges, guest.Age)
		}

		request := &directsupplier.SearchRequest{
			PartnerId:  m.Settings.PartnerId,
			HotelIds:   hotelIds,
			CheckIn:    hbeHotelSearchRequest.CheckInTime(),
			Los:        hbeHotelSearchRequest.GetLos(),
			NumOfRooms: len(hbeHotelSearchRequest.RequestedRooms),
			Capacity:   capacity,
		}

		// requests := SplitBatchSearchRequests(request, m.HotelsPerBatch)

		// res := m.SendSearchRequests(requests)

		res := m.DirectSupplierAction.Search(request)

		return m.MappingDirectSupplierSearchResponseToHbeResposse(res, hbeHotelSearchRequest.GetLos(), hbeHotelSearchRequest.CheckInTime())
	} else {
		hotelIds := []int{}
		for _, hotelId := range hbeHotelSearchRequest.HotelIds {
			/*intVar, _ := strconv.Atoi(hotelId)
			hotelIds = append(hotelIds, intVar)*/
			hotelIds = append(hotelIds, dsaction.HbeHotelRefToDSHotelId(hotelId))
		}

		rooms := hbeHotelSearchRequest.RequestedRooms

		maxCapacityRoom := models.FindMaxCapacityRoomRequest(rooms)
		capacity := &directsupplier.RoomCapacity{
			Adults:       maxCapacityRoom.Adults,
			Children:     maxCapacityRoom.Children,
			ChildrenAges: []int{},
		}

		for _, guest := range maxCapacityRoom.ChildAges {
			capacity.ChildrenAges = append(capacity.ChildrenAges, guest.Age)
		}

		if hbeHotelSearchRequest.SpecificRoomRefs != nil && len(hbeHotelSearchRequest.SpecificRoomRefs) > 0 {
			request := &directsupplier.RoomRequest{
				PartnerId:  m.Settings.PartnerId,
				HotelId:    hotelIds[0],
				RoomRef:    hbeHotelSearchRequest.SpecificRoomRefs[0],
				CheckIn:    hbeHotelSearchRequest.CheckInTime(),
				Los:        hbeHotelSearchRequest.GetLos(),
				NumOfRooms: len(hbeHotelSearchRequest.RequestedRooms),
				Capacity:   capacity,
			}

			res := m.DirectSupplierAction.Room(request)
			return m.MappingDirectSupplierRoomResponseToHbeResposse(res, hbeHotelSearchRequest.GetLos(), hbeHotelSearchRequest.CheckInTime())
		} else {
			request := &directsupplier.HotelRequest{
				PartnerId:  m.Settings.PartnerId,
				HotelId:    hotelIds[0],
				CheckIn:    hbeHotelSearchRequest.CheckInTime(),
				Los:        hbeHotelSearchRequest.GetLos(),
				NumOfRooms: len(hbeHotelSearchRequest.RequestedRooms),
				Capacity:   capacity,
			}

			res := m.DirectSupplierAction.Hotel(request)
			return m.MappingDirectSupplierHotelResponseToHbeResposse(res, hbeHotelSearchRequest.GetLos(), hbeHotelSearchRequest.CheckInTime())
		}
	}
}

func (m *DirectSupplierClient) CheckRateMismatch(hbeBookingRequest *models.BookingRequest, roomResponse *directsupplier.RoomResponse) bool {

	if roomResponse == nil || len(roomResponse.Rooms) == 0 {
		return false
	}

	var buf bytes.Buffer

	requestedRate := hbeBookingRequest.Total
	returnedRate := float32(roomResponse.Rooms[0].TotalRate) / 100.00

	passRatesCheck := requestedRate >= returnedRate ||
		(requestedRate < returnedRate &&
			((returnedRate-requestedRate)/requestedRate) <= 0.05)

	if passRatesCheck {
		buf.WriteString("Rates Check Passed | ")
	} else {
		buf.WriteString("Rates Check Failed | ")
	}

	buf.WriteString(fmt.Sprintf("Total Rate Requested %.2f  | ", requestedRate))
	buf.WriteString(fmt.Sprintf("Total Rate Returned %.2f  | ", returnedRate))

	requestedCancellationDeadline := hbeBookingRequest.CancellationDeadline
	_, _, returnedCancellationDeadline :=
		GenerateCancellationPolicyShort(
			m.CommissionProvider,
			roomResponse.Rooms[0].CancellationPolicy,
			len(hbeBookingRequest.Hotel.Rooms),
			utils.ConvertISOStringToDateYYYMMDD(hbeBookingRequest.CheckIn))

	passCancellationDeadlineCheck := requestedCancellationDeadline == returnedCancellationDeadline || requestedCancellationDeadline == ""

	var printCancellationDeadlines = func() {
		buf.WriteString(fmt.Sprintf("Cancellation Deadline Requested %s  | ", requestedCancellationDeadline))
		buf.WriteString(fmt.Sprintf("Cancellation Deadline Returned %s  | ", returnedCancellationDeadline))
	}

	if passCancellationDeadlineCheck {

		if requestedCancellationDeadline != "" {

			if returnedCancellationDeadline == "" {
				passCancellationDeadlineCheck = false
			} else {

				requestedCancellationDeadlineTime, _ := time.Parse(roomresutils.LayoutYYYYMMDD, requestedCancellationDeadline)
				returnedCancellationDeadlineTime, _ := time.Parse(roomresutils.LayoutYYYYMMDD, returnedCancellationDeadline)

				if returnedCancellationDeadlineTime.Before(requestedCancellationDeadlineTime) {

					if returnedCancellationDeadlineTime.Before(time.Now().AddDate(0, 0, 9)) {

						passCancellationDeadlineCheck = false
					} else {

						if requestedCancellationDeadlineTime.Sub(returnedCancellationDeadlineTime).Hours()/24.0 > 3 {
							passCancellationDeadlineCheck = false
						}
					}
				}
			}
		}

		if passCancellationDeadlineCheck {
			buf.WriteString("Cancellation Deadline Check Passed  | ")
		} else {
			buf.WriteString("Cancellation Deadline Check Failed  | ")
		}

		printCancellationDeadlines()
	} else {
		buf.WriteString("Cancellation Deadline Check Failed  | ")

		printCancellationDeadlines()
	}

	m.ProviderlogRepository.CreateLogRecord(
		/*DirectSupplierProviderId*/ m.ProviderId, repository.ProviderLogType_PriceCheckResponse, hbeBookingRequest.InternalRef, buf.String())

	return true
}

func (m *DirectSupplierClient) MakeBooking(hbeBookingRequest *models.BookingRequest) *models.BookingResponse {
	data, _ := json.Marshal(hbeBookingRequest)
	fmt.Println("MakeBooking", string(data))

	rooms := hbeBookingRequest.Hotel.Rooms

	capacity := &directsupplier.RoomCapacity{
		Adults:       rooms[0].Adults,
		Children:     rooms[0].Children,
		ChildrenAges: []int{},
	}

	for _, guest := range rooms[0].Guests {
		if !guest.IsAdult {
			capacity.ChildrenAges = append(capacity.ChildrenAges, guest.Age)
		}
	}

	//hotelId, _ := strconv.Atoi(hbeBookingRequest.Hotel.HotelId)
	hotelId := dsaction.HbeHotelRefToDSHotelId(hbeBookingRequest.Hotel.HotelId)
	bookingId, _ := strconv.Atoi(hbeBookingRequest.InternalRef)

	dbBookingRequest := &directsupplier.BookingRequest{
		PartnerId:  m.Settings.PartnerId,
		HotelId:    hotelId,
		RoomRef:    rooms[0].Ref,
		CheckIn:    utils.ConvertISOStringToDateYYYMMDD(hbeBookingRequest.CheckIn),
		Los:        hbeBookingRequest.GetLos(),
		NumOfRooms: len(rooms),
		Capacity:   capacity,
		BookingId:  bookingId,
	}

	var dsRoomResponse = m.DirectSupplierAction.CheckBookRoom(dbBookingRequest)
	m.CheckRateMismatch(hbeBookingRequest, dsRoomResponse)

	dsBookingResponse := m.DirectSupplierAction.Book(dbBookingRequest)

	hbeBookingResponse := m.MappingDirectSupplierBookingResponseToHbeResposse(dsBookingResponse)

	return hbeBookingResponse
}

func (m *DirectSupplierClient) CancelBooking(bookingCancelRequest *models.BookingCancelRequest) *models.BookingCancelResponse {
	cancelResponse := m.DirectSupplierAction.Cancel(&directsupplier.BookingCancelRequest{
		PartnerId:                 m.Settings.PartnerId,
		BookingConfirmationNumber: bookingCancelRequest.InternalRef,
	})

	bookCancelResponse := &models.BookingCancelResponse{}

	if cancelResponse.BookingStatus == directsupplier.BookingCancelStatusSuccess {
		bookCancelResponse.Status = "200"
		bookCancelResponse.CancelRef = cancelResponse.BookingCancellationNumber
	} else {
		bookCancelResponse.Status = "Failed"
	}

	bookCancelResponse.InternalRef = bookingCancelRequest.Ref
	bookCancelResponse.Ref = bookingCancelRequest.Ref
	return bookCancelResponse
}

func (m *DirectSupplierClient) CancelBookingConfirm(bookingCancelRequest *models.BookingCancelConfirmationRequest) *models.BookingCancelConfirmationResponse {
	return nil
}

func (m *DirectSupplierClient) SendSpecialRequest(specialRequestRequest *models.BookingSpecialRequestRequest) *models.BookingSpecialRequestResponse {
	return nil
}

func (m *DirectSupplierClient) GetRoomCxl(roomCxlRequest *models.RoomCxlRequest) *models.RoomCxlResponse {
	return nil
}

func (m *DirectSupplierClient) GetBookingInfo(request *models.BookingInfoRequest) *models.BookingInfoResponse {
	return nil
}

func (m *DirectSupplierClient) ListBookingReport(request *models.BookingReportRequest) *models.BookingReportResponse {
	return nil
}

func (m *DirectSupplierClient) FindBookingInfo(request *models.FindBookingInfoRequest) *models.BookingInfoResponse {
	return &models.BookingInfoResponse{HotelPhoneNumber: ""}
}

func (m *DirectSupplierClient) Init() {

}

func SplitBatchSearchRequests(searchRequest *directsupplier.SearchRequest, maxBatchSize int) []*directsupplier.SearchRequest {

	batches := []*directsupplier.SearchRequest{}

	batches = append(batches, SplitBatchSearchRequest(searchRequest, maxBatchSize)...)

	return batches
}

func SplitBatchSearchRequest(searchRequest *directsupplier.SearchRequest, maxBatchSize int) []*directsupplier.SearchRequest {

	batches := []*directsupplier.SearchRequest{}

	var counter int = 0
	for counter < len(searchRequest.HotelIds) {

		batch := searchRequest.Clone()

		var batchSize int = maxBatchSize
		if counter+batchSize > len(searchRequest.HotelIds) {

			batchSize = len(searchRequest.HotelIds) - counter
		}

		batch.HotelIds = searchRequest.HotelIds[counter : counter+batchSize]

		batches = append(batches, batch)

		counter += batchSize
	}

	return batches
}
