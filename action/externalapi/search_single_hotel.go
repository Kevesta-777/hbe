package action

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"roomres/constants"
	"roomres/hbemodels/models"
	rrmodel "roomres/model"
	model "roomres/model/externalapi"
	"roomres/utils"
	"time"
)

type HotelDetailRequestWithSupplierId struct {
	Request         *rrmodel.HotelDetailRequest
	SupplierHotelId string
}

func (m *ExternalAPIAction) PullSearchForAvailabilityHotel(request *model.SearchSingleHotelRequest) model.SearchSingleHotelResponse {

	//request.CheckIn = AdjustDateToYMD(request.CheckIn)
	//request.CheckOut = AdjustDateToYMD(request.CheckOut)
	var searchResponse model.SearchSingleHotelResponse
	if !m.CheckPermission(m.Context.User.AgencyId, m.Context.User.Id, constants.ExternalApi_PullSearchAvailabilityHotel) {
		searchResponse.Success = false
		searchResponse.ErrorMessage = "Access Denied"
		return searchResponse
	}
	var requestedRoomInfos []*models.RoomRequest

	for _, roomItem := range request.Rooms {
		var childAges []*models.ChildAge
		for _, childItem := range roomItem.ChildAges {
			childAges = append(childAges, &models.ChildAge{Age: childItem.Age})
		}
		roomInfo := models.RoomRequest{
			Adults:    roomItem.Adults,
			Children:  roomItem.Children,
			Cots:      roomItem.Cots,
			ChildAges: childAges,
		}
		requestedRoomInfos = append(requestedRoomInfos, &roomInfo)
	}

	searchRequest := rrmodel.HotelDetailRequest{
		HotelFilterId:  utils.ConvertStringToInt(request.HotelId),
		AgencyId:       m.Context.User.AgencyId,
		UserId:         m.Context.User.Id,
		RequestedRooms: requestedRoomInfos,
		CheckIn:        request.CheckIn,
		CheckOut:       request.CheckOut,
		ProviderId:     19,
	}
	resp, _ := m.HotelDetailAction.GetRooms(&searchRequest)

	searchResponse.RoomPacks = []*model.RoomPack{}
	searchResponse.Hotel = &model.Hotel{
		Id:   request.HotelId,
		Type: "HOTEL",
	}
	referenceNo := 1
	providerLists := m.ProviderRepository.Map()
	for _, resItem := range resp {

		if resItem != nil && resItem.Hotels != nil {
			for _, respItem := range resItem.Hotels {
				var roomInfos []*model.PackRooms
				var cancellationPolicyItems []*model.ExternalApiCancellationPolicyItem
				var netPrice model.NetPrice
				var tokenObj model.Token
				supplierName := providerLists[respItem.ProviderId]
				for _, roomItem := range respItem.RoomTypes {
					roomRateCode := roomItem.Ref
					if roomItem.DetailedCancellationPolicy == nil {
						cancellationPolicyItems = nil
					} else {
						for _, policyItem := range roomItem.DetailedCancellationPolicy.Items {

							cancellationItem := model.ExternalApiCancellationPolicyItem{
								PenaltyValue: policyItem.PenaltyValue,
								FromDate:     policyItem.FromDate,
							}
							cancellationPolicyItems = append(cancellationPolicyItems, &cancellationItem)
						}
					}
					roomInfo := model.PackRooms{
						Reference: referenceNo,
						Name:      roomItem.Description,
						BoardType: roomItem.BoardTypeText,
					}
					roomInfos = append(roomInfos, &roomInfo)
					netPrice = model.NetPrice{
						Price:    roomItem.Rate.Total,
						Currency: utils.GetCurrencyFromProfile(m.Context.User.Id),
					}
					tokenObj = model.Token{
						HotelId:        request.HotelId,
						RoomId:         roomItem.OriginalRoomCode,
						RoomRateCode:   roomRateCode,
						ProviderId:     respItem.ProviderId,
						CheckIn:        request.CheckIn,
						CheckOut:       request.CheckOut,
						RequestedRooms: requestedRoomInfos,
						Prebook:        true,
					}
					referenceNo += 1
				}

				singleRoomPack := model.RoomPack{
					Token:                             ConvertDataToToken(tokenObj),
					TokenObj:                          &tokenObj,
					NetPrice:                          netPrice,
					Supplier:                          supplierName.Name,
					RoomPackRooms:                     roomInfos,
					ExternalApiCancellationPolicyItem: cancellationPolicyItems,
				}
				searchResponse.RoomPacks = append(searchResponse.RoomPacks, &singleRoomPack)
			}
		}
	}
	searchResponse.GenericResponse.Success = true
	return searchResponse
}
func AdjustDateToYMD(date string) string {

	_, err := time.Parse(utils.LayoutYYYYMMDD, date)

	if err != nil {

		const (
			layoutFrom string = "02-Jan-2006"
		)

		d, err := time.Parse(layoutFrom, date)

		if err != nil {
			return date
		}

		return d.Format(utils.LayoutYYYYMMDD)
	}

	return date
}
func (m *ExternalAPIAction) PreBooking(request *model.PrebookRequest) model.PrebookResponse {

	var searchResponse model.PrebookResponse
	if !m.CheckPermission(m.Context.User.AgencyId, m.Context.User.Id, constants.ExternalApi_PreeBook) {
		searchResponse.Success = false
		searchResponse.ErrorMessage = "Access Denied"
		return searchResponse
	}
	searchRequest, err := ConvertTokenToData(request.Roompack.Token)
	searchRequest.CheckIn, searchRequest.CheckInTime = utils.AdjustDateToYMD(searchRequest.CheckIn)
	searchRequest.CheckOut, searchRequest.CheckOutTime = utils.AdjustDateToYMD(searchRequest.CheckOut)
	if err != nil {
		return searchResponse
	}

	var requestedRoomInfos []*models.RoomRequest

	for _, roomItem := range searchRequest.RequestedRooms {
		var childAges []*models.ChildAge
		for _, childItem := range roomItem.ChildAges {
			childAges = append(childAges, &models.ChildAge{Age: childItem.Age})
		}
		roomInfo := models.RoomRequest{
			Adults:    roomItem.Adults,
			Children:  roomItem.Children,
			Cots:      roomItem.Cots,
			ChildAges: childAges,
		}
		requestedRoomInfos = append(requestedRoomInfos, &roomInfo)
	}

	preRequest := &rrmodel.HotelDetailRequest{
		HotelFilterId:  utils.ConvertStringToInt(searchRequest.HotelId),
		AgencyId:       m.Context.User.AgencyId,
		UserId:         m.Context.User.Id,
		RequestedRooms: requestedRoomInfos,
		RoomRateCode:   searchRequest.RoomRateCode,
		CheckIn:        searchRequest.CheckIn,
		CheckOut:       searchRequest.CheckOut,
		ProviderId:     searchRequest.ProviderId,
		Type:           "net",
		RoomId:         searchRequest.RoomId,
	}
	searchResponse.PrebookTokenObj = request.Roompack.TokenObj
	searchResponse.PrebookToken = ConvertDataToToken(searchRequest)

	preBookingResponse := m.HotelDetailAction.PrepareMainInventorySourceForBooking(preRequest)

	cancellationPolicy := []*model.ExternalApiCancellationPolicyItem{}
	var providerTotal float32
	for _, item := range preBookingResponse.Rooms {
		policy := model.ExternalApiCancellationPolicyItem{
			PenaltyValue:    item.Total,
			PenaltyCurrency: utils.GetCurrencyFromProfile(m.Context.Agency.ProfileId),
			FromDate:        item.CancellationDeadline,
		}
		providerTotal = item.Total
		cancellationPolicy = append(cancellationPolicy, &policy)
	}

	netPrice := model.PreBookingNetPrice{
		Price:               providerTotal,
		Currency:            utils.GetCurrencyFromProfile(m.Context.Agency.ProfileId),
		CancellationPoilicy: cancellationPolicy,
	}
	searchResponse.GenericResponse.Success = true
	searchResponse.NetPrice = netPrice

	return searchResponse
}
func ConvertDataToToken(tokenObj model.Token) string {

	jsonBytes, err := json.Marshal(tokenObj)
	if err != nil {
		log.Fatal(err)
	}

	tokenString := base64.StdEncoding.EncodeToString(jsonBytes)

	return tokenString
}
func ConvertTokenToData(tokenString string) (model.Token, error) {

	jsonBytes, err := base64.StdEncoding.DecodeString(tokenString)
	if err != nil {
		return model.Token{}, err
	}

	var tokenObj model.Token
	err = json.Unmarshal(jsonBytes, &tokenObj)
	if err != nil {
		return model.Token{}, err
	}

	return tokenObj, nil
}
func (m *ExternalAPIAction) ConvertProviderNameToId(providerName string) int {
	providerLists := m.ProviderRepository.Map()
	for _, provider := range providerLists {
		if provider.Name == providerName {
			return provider.Id
		}
	}
	return 26
}
