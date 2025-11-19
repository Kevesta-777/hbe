package action

import (
	"fmt"
	"html"
	"roomres/action/deferred"
	utils2 "roomres/action/utils"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/model/strategy"
	"roomres/repository"
	"roomres/utils"
	"sync"
	"time"
)

func (m *HotelDetailAction) PrepareMainInventorySourceForBooking(request *model.HotelDetailRequest) *model.HotelDetailResponse {

	requestedAt := time.Now().UTC()

	var wg sync.WaitGroup
	var resp *model.HotelDetailResponse = nil
	var searchResponse *models.HotelSearchResponse = nil
	var hotelLoyaltyInfo *model.LoyaltyHotelInfo = nil
	var gstResponse *model.GstResponse = nil
	var paymentMethods []string = nil
	var BookingAmount float32 = 0

	requestWithSupplierId := &HotelDetailRequestWithSupplierId{
		Request: request,
	}

	hotelMappings := m.HotelMappingRepository.ListHotelMappingByProviderAndEanHotelId_EnabledOnly(
		utils2.GetProviderIdForMapping(request.ProviderId), request.HotelFilterId)

	if len(hotelMappings) == 0 {

		fmt.Printf("%s \n", " no mappings")
	} else {
		requestWithSupplierId.SupplierHotelId = hotelMappings[0].SupplierId
	}

	wg.Add(4)
	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("GetHotelDetail Recovered ", err)
			}
		}()

		resp = m.GetHotelDetailForBooking(request)
		wg.Done()
	}()
	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("SearchRequest Recovered ", err)
			}
		}()

		searchResponse = m.SearchRequest(requestWithSupplierId)
		wg.Done()
	}()
	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("ListPaymentMethodCodes Recovered ", err)
			}
		}()

		paymentMethods = m.PaymentAction.ListPaymentMethodCodes(m.Context.Agency.Id, m.Context.User.Id)
		wg.Done()
	}()
	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("GenerateGstMessageByProviderAndHotel Recovered ", err)
			}
		}()

		gstResponse = m.GstAction.GenerateGstMessageByProviderAndHotel(&model.GstRequest{
			HotelId:    request.HotelFilterId,
			ProviderId: request.ProviderId,
		})
		wg.Done()
	}()
	wg.Wait()
	earningContext := &model.EarningContext{
		ProfileId:          m.Context.Profile.Id,
		AffiliateProfileId: m.Context.Agency.AffiliateProfileId,
		AgencyId:           m.Context.Agency.Id,
		UserId:             m.Context.User.Id,
		LoyaltyTierLevel:   m.Context.User.LoyaltyTierLevelId,
		ProviderId:         request.ProviderId,
		Items:              []*model.EarningContextItem{},
		ContextDate:        utils.GetCurrentLocalCompanyTime(),
	}

	loyaltyScope := m.LoyaltyAction.GenerateScope(earningContext)

	if searchResponse != nil && len(searchResponse.Hotels) > 0 {
		hotel := searchResponse.Hotels[0]
		rooms := []*model.HotelRoom{}
		for _, roomType := range hotel.RoomTypes {
			room := m.MakeRoomInformation_BookingPage(len(request.RequestedRooms), request.GetLos(), roomType, request.ProviderId, request.StrategyGroupId, hotel, loyaltyScope)
			rooms = append(rooms, room)
			BookingAmount += room.Total
		}

		earningContext.Items = append(earningContext.Items, &model.EarningContextItem{
			HotelId:        request.HotelFilterId,
			ProviderId:     request.ProviderId,
			AutocompleteId: 0,
			BookingAmount:  BookingAmount / float32(len(rooms)),
			Tag:            "",
		})

		hotelLoyaltyInfo = m.LoyaltyAction.GetHotelLoyaltyInfo(&model.LoyaltyHotelRequest{
			Context: earningContext,
		})

		if hotelLoyaltyInfo != nil && hotelLoyaltyInfo.Items == nil {
			hotelLoyaltyInfo.Items = []*model.LoyaltyHotelInfoItem{}
		}

		resp.TripAdvisorRating = int(hotel.TripAdvisorRating)
		resp.TripAdvisorReviewCount = hotel.TripAdvisorReviewCount
		resp.TripAdvisorRatingUrl = utils.MakeUrlSecure(hotel.TripAdvisorRatingUrl)
		resp.AllPaxNamesRequired = hotel.AllPaxNamesRequired

		resp.Rooms = rooms

		isDeferred := m.Context.Agency.SettingsCheckDeferred()

		if len(rooms) > 0 {
			room := rooms[0]

			room.AllowDefer = isDeferred && deferred.AllowDeferString(room.DeferPaymentDate, m.Context.Agency.DeferDays)
			room.DeferPaymentDate = deferred.DeferPaymentDateString(room.DeferPaymentDate, m.Context.Agency.DeferDays)
			room.DeferDays = m.Context.Agency.DeferDays

			resp.NonRefundable = room.NonRefundable
			resp.Commission = room.Commission
			resp.CommissionMessage = room.CommissionMessage
		}

		if request.ProviderId == 1 || request.ProviderId == 5 || request.ProviderId == 18 || request.ProviderId == 19 || request.ProviderId == 23 {
			resp.HotelNotes = m.ItineraryAction.GenerateProviderNotes(hotel)
			if len(rooms) == 1 && request.RoomId != "" {
				resp.CancelPolicies = rooms[0].CancellationPolicy
			}
		} else {
			if len(rooms) == 1 && request.RoomId != "" {
				resp.CancelPolicies = rooms[0].CancellationPolicy
				resp.HotelNotes = html.UnescapeString(hotel.Notes)
			}
		}
	}

	for _, image := range resp.Images {

		if image.Default {
			resp.Images = []*model.HotelImage{image}
			break
		}
	}

	if len(resp.Images) > 1 {
		resp.Images = resp.Images[:1]
	}

	strategyGroup := m.StrategyAction.GetFirstStrategyParameterGroup(request.StrategyGroupIds, &strategy.StrategyGroupRequest{
		StrategyGroupId: 0, //request.StrategyGroupId,
		RequestDate:     time.Now(),
		AgencyId:        request.AgencyId,
		UserId:          request.UserId,
		StrategyTypeId:  repository.StrategyTypeId_HotelPage,
	})

	resp.Meta = &model.Meta{
		Provider: &model.Provider{
			Id:      request.ProviderId,
			Type:    request.Type,
			Package: request.ProviderId == 5 || request.ProviderId == 19,
		},
		ProfileCurrency: m.Context.Profile.CurrencyCode,
		// AgencyConfigType: m.Context.Agency.CurrencyCode,
		PaymentMethods:          paymentMethods,
		HotelLoyaltyInfo:        hotelLoyaltyInfo,
		GstInfo:                 gstResponse,
		StrategyGroupParameters: strategyGroup.GetParameters(),
	}

	m.Context.PriceLogTaskQueueManager.AddTaskItem(&utils.TaskItem{
		Payload: &model.PricelogPayload{
			ActionTypeId:  model.PricelogPayloadTypeId_BookingPage,
			ActionId:      request.ActionId,
			ProfileId:     m.Context.Profile.Id,
			RequestedAt:   requestedAt,
			RequestValue:  request,
			ResponseValue: resp,
		},
	})

	return resp
}
