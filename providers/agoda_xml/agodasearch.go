package agoda_xml

import (
	"encoding/xml"
	"fmt"
	"roomres/hbemodels/models"
	"roomres/repository"
	roomresutils "roomres/utils"
	"strconv"
	"time"

	. "github.com/ahmetb/go-linq"
	"github.com/go-errors/errors"
)

func (m *AgodaClient) SearchRequest(hotelSearchRequest *models.HotelSearchRequest) *models.HotelSearchResponse {

	availabilityRequest := m.NewAvailabilityRequest()

	mapping_hbe_to_searchrequest(hotelSearchRequest, availabilityRequest)

	response := m.AvailabilityRequest(availabilityRequest)

	ProcessAvailabilityResponse(response)

	hotelSearchResponse := &models.HotelSearchResponse{}

	mapping_searchresponse_to_hbe(m.CommissionProvider, response, hotelSearchRequest, availabilityRequest, hotelSearchResponse)

	return hotelSearchResponse
}

func (m *AgodaClient) AvailabilityRequestBatch(availabilityRequest *AvailabilityRequest) *AvailabilityResponse {

	logScope := m.Log.StartLogScope(roomresutils.LogScopeRef{})

	serializer := roomresutils.NewSerializer(true)
	httpClient := roomresutils.NewIntegrationHttp(m.SearchEndPoint, m.CreateHttpHeaders())

	availabilityRequest.IdsElement = roomresutils.SerializeArrayInt(availabilityRequest.Ids)

	requestData, err := serializer.Serialize(availabilityRequest)

	if err != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "AvailabilityRequestBatch - serialization", fmt.Sprintf("%v", availabilityRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "AvailabilityRequestBatch - serialization", err.Error())
	}

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "AvailabilityRequestBatch - request data", fmt.Sprintf("%s", requestData))
	}

	responseData, errResponse := httpClient.Send(requestData)

	if logScope.AllowLogging(roomresutils.EventTypeInfo3) {

		logScope.LogEvent(roomresutils.EventTypeInfo3, "AvailabilityRequestBatch - request data", fmt.Sprintf("%s", responseData))
	}

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "AvailabilityRequestBatch - request", fmt.Sprintf("%v", availabilityRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "AvailabilityRequestBatch - request", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "AvailabilityRequestBatch - request", errResponse.Error())
	}

	var avaibilityResponse *AvailabilityResponse

	errResponse = xml.Unmarshal(responseData, &avaibilityResponse)

	if errResponse != nil {
		logScope.LogEvent(roomresutils.EventTypeError, "AvailabilityRequestBatch - deserialization", fmt.Sprintf("%v", availabilityRequest))
		logScope.LogEvent(roomresutils.EventTypeError, "AvailabilityRequestBatch - deserialization", fmt.Sprintf("%s", requestData))
		logScope.LogEvent(roomresutils.EventTypeError, "AvailabilityRequestBatch - deserialization", fmt.Sprintf("%s", responseData))
		logScope.LogEvent(roomresutils.EventTypeError, "AvailabilityRequestBatch - deserialization", errResponse.Error())
	}

	return avaibilityResponse
}

func (m *AgodaClient) AvailabilityRequestBatchChannel(closableChannel *roomresutils.ClosableChannel, availabilityRequest *AvailabilityRequest) {

	defer func() {
		if err := recover(); err != nil {

			m.Log.LogEvent(roomresutils.EventTypeError, "AvailabilityRequestBatchChannel", fmt.Sprintf("%v", err))

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	searchResponse := m.AvailabilityRequestBatch(availabilityRequest)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- searchResponse
	})
}

func (m *AgodaClient) SplitAvailabilityRequest(availabilityRequest *AvailabilityRequest) []*AvailabilityRequest {

	batches := []*AvailabilityRequest{}

	var counter int = 0
	for counter < len(availabilityRequest.Ids) {

		var batch *AvailabilityRequest

		roomresutils.Clone(availabilityRequest, &batch)

		var batchSize int = m.HotelsPerBatch
		if counter+m.HotelsPerBatch > len(availabilityRequest.Ids) {

			batchSize = len(availabilityRequest.Ids) - counter
		}

		batch.Ids = availabilityRequest.Ids[counter : counter+batchSize]

		batches = append(batches, batch)

		counter += batchSize
	}

	return batches
}

func (m *AgodaClient) RetreiveHotelContentItems(hotelIds []int) []*repository.ProviderHotelContent {

	var hotelTextIds []string

	From(hotelIds).Select(func(item interface{}) interface{} { return strconv.Itoa(item.(int)) }).ToSlice(&hotelTextIds)

	hotelContentRepository := m.RepositoryFactory.CreateProviderHotelContentRepository()

	hotelContentItems := hotelContentRepository.GetHotelContentByProviderLanguageHotels(AgodaProviderId, AgodaStandardLanguage, hotelTextIds)

	return hotelContentItems
}

func (m *AgodaClient) MapHotelContentItemsToAvailabilityResponse(
	hotelContentItems []*repository.ProviderHotelContent,
	availabilityResponse *AvailabilityResponse,
) {

	for _, responseHotel := range availabilityResponse.Hotels {

		contentItem := From(hotelContentItems).FirstWith(func(item interface{}) bool {
			return item.(*repository.ProviderHotelContent).ProviderHotelId == strconv.Itoa(responseHotel.Id)
		})

		if hotelContentItem, ok := contentItem.(*repository.ProviderHotelContent); ok {

			responseHotel.HotelContent = hotelContentItem.HotelContentObject

			for _, responseRoomType := range responseHotel.RoomTypes {

				contentRoomType := From(hotelContentItem.HotelRoomTypesObject).FirstWith(func(item interface{}) bool {
					return item.(*repository.HotelRoomType).RoomTypeId == responseRoomType.Id
				})

				if hotelContentRoomType, ok1 := contentRoomType.(*repository.HotelRoomType); ok1 {
					responseRoomType.RoomTypeContent = hotelContentRoomType
				}
			}
		}
	}
}

func (m *AgodaClient) AvailabilityRequest(availabilityRequest *AvailabilityRequest) (combinedResponse *AvailabilityResponse) {

	defer func() {
		if err := recover(); err != nil {

			m.Log.LogEvent(roomresutils.EventTypeError,
				"AGODA AvailabilityRequest ",
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			return
		}
	}()

	combinedResponse = &AvailabilityResponse{Hotels: []*Hotel{}}

	batches := m.SplitAvailabilityRequest(availabilityRequest)

	//var requestChannel chan *AvailabilityResponse = make(chan *AvailabilityResponse)
	closableChannel := roomresutils.NewClosableChannel()

	for _, batch := range batches {
		go m.AvailabilityRequestBatchChannel(closableChannel, batch)
	}

	// initialize Commission Provider
	m.CommissionProvider.CalculateSellRate(0)
	////////////////////////////////

	var hotelContentItems []*repository.ProviderHotelContent

	if availabilityRequest.Details {
		hotelContentItems = m.RetreiveHotelContentItems(availabilityRequest.Ids)
	}

	var batchResponses []*AvailabilityResponse = []*AvailabilityResponse{}

	for len(batchResponses) < len(batches) {

		exit := false

		select {
		case batchResponse := <-closableChannel.Channel:
			if batchResponse == nil {
				batchResponses = append(batchResponses, nil)
			} else {
				batchResponses = append(batchResponses, batchResponse.(*AvailabilityResponse))
			}
		case <-time.After(time.Second * 20):
			exit = true
			closableChannel.Close()
			break
		}

		if exit {
			break
		}
	}

	for _, batchResponse := range batchResponses {

		if batchResponse == nil {
			continue
		}

		if combinedResponse.SearchId == "" {
			combinedResponse.SearchId = batchResponse.SearchId
		}

		combinedResponse.Hotels = append(combinedResponse.Hotels, batchResponse.Hotels...)
	}

	if availabilityRequest.Details {
		m.MapHotelContentItemsToAvailabilityResponse(hotelContentItems, combinedResponse)
	}

	return
}
