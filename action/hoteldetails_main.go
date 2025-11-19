package action

import (
	"fmt"
	"html"
	"roomres/action/margin"
	utils2 "roomres/action/utils"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/model/hotelprovidercontent"
	"roomres/repository"
	"roomres/utils"
	"strings"
	"sync"
	"time"
)

func (m *HotelDetailAction) MakeRoomInformation(numOfRooms, los int, roomType *models.RoomType, providerId int, providerRoom *hotelprovidercontent.Room, loyaltyScope *repository.LoyaltyScope) *model.HotelRoom {

	room := &model.HotelRoom{
		Provider:              providerId,
		Id:                    roomType.ShortRef,
		RateCode:              roomType.Ref,
		Description:           roomType.Description,
		IncludesBreakfast:     roomType.Breakfast,
		NonRefundable:         roomType.NonRefundable,
		AllowBookHold:         m.ItineraryAction.AllowBookHoldString(roomType.CancellationDeadline), //!roomType.NonRefundable,
		Promo:                 roomType.Promo,
		MaxOccupancy:          roomType.NormalBeddingOccupancy + roomType.ExtraBeddingOccupancy,
		MaxAdultWithChildren:  roomType.MaxAdultWithChildren,
		MaxAdult:              roomType.MaxAdult,
		MaxChildren:           roomType.MaxChildren,
		QuotedOccupancy:       roomType.NormalBeddingOccupancy,
		NumAvailable:          roomType.RemainingRooms,
		BoardType:             roomType.BoardTypeText,
		PricePerNight:         roomType.Rate.Total,
		PricePerNightAllRooms: roomType.Rate.PerNightBase * float32(numOfRooms),
		PricePerNightRate:     roomType.Rate.PerNight,
		PricePerNightBase:     roomType.Rate.PerNightBase,
		GrossProfitOnline:     roomType.Rate.GrossProfitOnline,
		SurchargeTotal:        utils.ConvertFloat32ToString(roomType.Rate.SurchargeTotal),
		Total:                 roomType.Rate.Total,
		CommissionableTotal:   roomType.Rate.NightlyRateTotal,
		Commission:            roomType.Rate.GrossProfitOnline,
		CommissionPerNight:    0,
		Nights:                roomType.Nights,
		CancellationPolicy:    roomType.CancellationPolicy,
		FreeCancellation:      roomType.FreeCancellationPolicy,
		DeferPaymentDate:      roomType.CancellationDeadline,
		CancellationDeadline:  roomType.CancellationDeadline,
		ProviderPayByDate:     roomType.ProviderPayByDate,
		RoomNotes:             html.UnescapeString(roomType.Notes),
		LoyaltyPoints:         utils.ConvertFloat32ToString(roomType.Rate.LoyaltyPoints),
		Surcharges:            []*model.Surcharge{},
		HotelFees:             []*model.Surcharge{},
		BedTypes:              roomType.BedTypes,
		RoomInfo:              roomType.RoomInfo,
		ProviderRoomInfo:      providerRoom,
		OriginalRoomCode:      roomType.OriginalRoomCode,
		// CommissionMessage:     m.LoyaltyAction.GenerateCommissionMessage(providerId, loyaltyScope.EarningRate, roomType.Rate.LoyaltyPoints, roomType.Rate.GrossProfitOnline),
	}

	if loyaltyScope != nil {
		room.CommissionMessage = m.LoyaltyAction.GenerateCommissionMessage(providerId, loyaltyScope.EarningRate, roomType.Rate.LoyaltyPoints, roomType.Rate.GrossProfitOnline)
	}

	if room.BedTypes == nil {
		room.BedTypes = []*models.BedType{}
	}

	if providerId == 1 || providerId == 5 {
		room.RateCode = strings.Split(roomType.Ref, "|")[1]
	}

	if providerId == 1 || providerId == 5 || providerId == 18 || providerId == 19 || providerId == 23 {
		hbeRoomType := roomType
		//netRate := hbeRoomType.Rate.Total + hbeRoomType.Rate.SurchargeTotal
		netRateOriginal := hbeRoomType.Rate.OriginalTotal + hbeRoomType.Rate.OriginalSurchargeTotal
		grossProfitOnline := hbeRoomType.Rate.GrossProfitOnline

		marginOutput := m.MarginAction.CalculateMargins(&margin.MarginInput{
			ProfileId:          m.Context.Profile.Id,
			ProviderId:         providerId,
			AffiliateProfileId: m.Context.Agency.AffiliateProfileId,
			AgencyId:           m.Context.Agency.Id,
			UserId:             m.Context.User.Id,
			ProviderCost:       netRateOriginal, //netRate,
			GrossProfitOnline:  grossProfitOnline,
		})

		// room.Total = marginOutput.SellRate
		room.Commission = marginOutput.CommissionPayout
		// room.CommissionPerNight = marginOutput.CommissionPayout

		room.Total = hbeRoomType.Rate.Total + hbeRoomType.Rate.SurchargeTotal
	} else {
		hbeRoomType := roomType
		netRate := hbeRoomType.Rate.OriginalTotal + hbeRoomType.Rate.OriginalSurchargeTotal
		grossProfitOnline := hbeRoomType.Rate.GrossProfitOnline
		marginOutput := m.MarginAction.CalculateMargins(&margin.MarginInput{
			ProfileId:          m.Context.Profile.Id,
			ProviderId:         providerId,
			AffiliateProfileId: m.Context.Agency.AffiliateProfileId,
			AgencyId:           m.Context.Agency.Id,
			UserId:             m.Context.User.Id,
			ProviderCost:       netRate,
			GrossProfitOnline:  grossProfitOnline,
		})
		room.Commission = marginOutput.CommissionPayout
		if roomType.Taxes != nil {
			for _, tax := range roomType.Taxes {
				description := "Tax Recovery Charges (already included in total)"
				if tax.Name != "" {
					description = tax.Name
				}
				room.Surcharges = append(room.Surcharges, &model.Surcharge{
					Type:        tax.Type,
					Amount:      tax.Amount,
					Description: description,
				})
			}
		}
	}

	return room
}

func (m *HotelDetailAction) MakeRoomInformation_BookingPage(numOfRooms, los int, roomType *models.RoomType, providerId int, strategyGroupId int, hotel *models.Hotel, loyaltyScope *repository.LoyaltyScope) *model.HotelRoom {

	room := &model.HotelRoom{
		Provider:              providerId,
		Id:                    roomType.ShortRef,
		RateCode:              roomType.Ref,
		Description:           roomType.Description,
		IncludesBreakfast:     roomType.Breakfast,
		NonRefundable:         roomType.NonRefundable,
		AllowBookHold:         m.ItineraryAction.AllowBookHoldString(roomType.CancellationDeadline), //!roomType.NonRefundable,
		Promo:                 roomType.Promo,
		MaxOccupancy:          roomType.NormalBeddingOccupancy + roomType.ExtraBeddingOccupancy,
		QuotedOccupancy:       roomType.NormalBeddingOccupancy,
		NumAvailable:          roomType.RemainingRooms,
		BoardType:             roomType.BoardTypeText,
		PricePerNight:         roomType.Rate.Total,
		PricePerNightAllRooms: roomType.Rate.PerNightBase * float32(numOfRooms),
		PricePerNightRate:     roomType.Rate.PerNight,
		BillableTotal:         roomType.Rate.BillableTotal,
		SurchargeTotal:        utils.ConvertFloat32ToString(roomType.Rate.SurchargeTotal),
		Total:                 roomType.Rate.Total,
		CommissionableTotal:   roomType.Rate.NightlyRateTotal,
		Commission:            roomType.Rate.GrossProfitOnline,
		CommissionPerNight:    0,
		Nights:                roomType.Nights,
		CancellationPolicy:    roomType.CancellationPolicy,
		FreeCancellation:      roomType.FreeCancellationPolicy,
		DeferPaymentDate:      roomType.CancellationDeadline,
		CancellationDeadline:  roomType.CancellationDeadline,
		ProviderPayByDate:     roomType.ProviderPayByDate,
		RoomNotes:             html.UnescapeString(roomType.Notes),
		LoyaltyPoints:         utils.ConvertFloat32ToString(roomType.Rate.LoyaltyPoints),
		Surcharges:            []*model.Surcharge{},
		HotelFees:             []*model.Surcharge{},
		BedTypes:              roomType.BedTypes,
	}

	if room.BedTypes == nil {
		room.BedTypes = []*models.BedType{}
	}

	if providerId == 1 || providerId == 5 {
		room.RateCode = strings.Split(roomType.Ref, "|")[1]
	}

	if providerId == 1 || providerId == 5 || providerId == 18 || providerId == 19 || providerId == 23 {
		hbeRoomType := roomType
		netRate := hbeRoomType.Rate.Total + hbeRoomType.Rate.SurchargeTotal
		netRateOriginal := hbeRoomType.Rate.OriginalTotal + hbeRoomType.Rate.OriginalSurchargeTotal
		grossProfitOnline := hbeRoomType.Rate.GrossProfitOnline

		marginOutput := m.MarginAction.CalculateMargins(&margin.MarginInput{
			ProfileId:          m.Context.Profile.Id,
			ProviderId:         providerId,
			AffiliateProfileId: m.Context.Agency.AffiliateProfileId,
			AgencyId:           m.Context.Agency.Id,
			UserId:             m.Context.User.Id,
			StrategyGroupId:    strategyGroupId,
			ProviderCost:       netRateOriginal, //netRate,
			GrossProfitOnline:  grossProfitOnline,
		})

		marginOutputNoSurcharge := m.MarginAction.CalculateMargins(&margin.MarginInput{
			ProfileId:          m.Context.Profile.Id,
			ProviderId:         providerId,
			AffiliateProfileId: m.Context.Agency.AffiliateProfileId,
			AgencyId:           m.Context.Agency.Id,
			UserId:             m.Context.User.Id,
			StrategyGroupId:    strategyGroupId,
			ProviderCost:       hbeRoomType.Rate.Total,
			GrossProfitOnline:  grossProfitOnline,
		})

		room.Total = netRate //marginOutput.SellRate
		room.Commission = marginOutput.CommissionPayout
		room.CommissionPerNight = marginOutput.CommissionPayout

		room.CommissionableTotal = marginOutputNoSurcharge.SellRate
		room.PricePerNightAllRooms = hbeRoomType.Rate.Total / float32(los) // room.CommissionableTotal / float32(los)

		for _, surcharge := range hbeRoomType.Surcharges {

			item := &model.Surcharge{
				Description: surcharge.Name,
				Type:        surcharge.Type,
				Amount:      surcharge.Amount,
			}

			room.HotelFees = append(room.HotelFees, item)
		}

		for _, tax := range hbeRoomType.Taxes {

			marginOutputSurcharge := m.MarginAction.CalculateMargins(&margin.MarginInput{
				ProfileId:          m.Context.Profile.Id,
				ProviderId:         providerId,
				AffiliateProfileId: m.Context.Agency.AffiliateProfileId,
				AgencyId:           m.Context.Agency.Id,
				UserId:             m.Context.User.Id,
				StrategyGroupId:    strategyGroupId,
				ProviderCost:       tax.Amount,
				GrossProfitOnline:  grossProfitOnline,
			})

			item := &model.Surcharge{
				Description: tax.Name,
				Type:        tax.Type,
				Amount:      marginOutputSurcharge.SellRate,
			}

			//bookingDetails.HotelFees = append(bookingDetails.HotelFees, item)
			room.Surcharges = append(room.Surcharges, item)
		}
	} else {
		hbeRoomType := roomType
		netRate := hbeRoomType.Rate.OriginalTotal + hbeRoomType.Rate.OriginalSurchargeTotal
		grossProfitOnline := hbeRoomType.Rate.GrossProfitOnline
		marginOutput := m.MarginAction.CalculateMargins(&margin.MarginInput{
			ProfileId:          m.Context.Profile.Id,
			ProviderId:         providerId,
			AffiliateProfileId: m.Context.Agency.AffiliateProfileId,
			AgencyId:           m.Context.Agency.Id,
			UserId:             m.Context.User.Id,
			StrategyGroupId:    strategyGroupId,
			ProviderCost:       netRate,
			GrossProfitOnline:  grossProfitOnline,
		})
		room.Commission = marginOutput.CommissionPayout
		if roomType.Taxes != nil {
			for _, tax := range roomType.Taxes {
				description := "Tax Recovery Charges (already included in total)"
				if tax.Name != "" {
					description = tax.Name
				}
				room.Surcharges = append(room.Surcharges, &model.Surcharge{
					Type:        tax.Type,
					Amount:      tax.Amount,
					Description: description,
				})
			}
		}

		if roomType.Surcharges != nil {
			for _, surcharge := range roomType.Surcharges {

				item := &model.Surcharge{
					Description: surcharge.Name,
					Type:        surcharge.Type,
					Amount:      surcharge.Amount,
				}

				room.HotelFees = append(room.HotelFees, item)
			}
		}
	}

	if providerId == 23 {
		room.BillableCurrency = hotel.BillableCurrency

		/*if len(roomType.DepositPolicies) > 0 {
			room.DepositPolicies = []*model.DepositPolicy{}
			for _, option := range roomType.DepositPolicies {
				room.DepositPolicies = append(room.DepositPolicies, &model.DepositPolicy{
					Amount: utils.ConvertFloat32ToString_2points(option.Amount),
					Due:    option.Due,
				})
			}
		}*/

		room.BillablePayAtProperty = room.BillableTotal

		room.BillablePriceMessage = utils.BillablePriceMessage(
			repository.GetProfileCurrencyCode(m.Context.Profile.Id), room.BillableCurrency)

		if len(roomType.DepositPolicies) > 0 {
			room.BillableDueNow = roomType.DepositPolicies[0].Amount
			room.BillablePayAtProperty -= room.BillableDueNow
		}

		if len(hotel.PaymentOptions) > 0 {
			room.PaymentOptions = []*model.CardOption{}
			for _, option := range hotel.PaymentOptions {
				room.PaymentOptions = append(room.PaymentOptions, &model.CardOption{
					Name:              option.Name,
					CardType:          option.CardType,
					ProcessingCountry: option.ProcessingCountry,
				})
			}
		}
	}
	if loyaltyScope != nil {
		room.CommissionMessage = m.LoyaltyAction.GenerateCommissionMessageForBooking(providerId, loyaltyScope.EarningRate, roomType.Rate.LoyaltyPoints, room.Commission)
	}
	return room
}

func (m *HotelDetailAction) PrepareMainInventorySource(request *model.HotelDetailRequest) *model.HotelDetailResponse {

	requestedAt := time.Now().UTC()

	var wg sync.WaitGroup
	var resp *model.HotelDetailResponse = nil
	var searchResponse *models.HotelSearchResponse = nil
	var hotelLoyaltyInfo *model.LoyaltyHotelInfo = nil
	var gstResponse *model.GstResponse = nil
	var hotelProviderRooms *hotelprovidercontent.Rooms = nil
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
		fmt.Println("hotelMappings[0].SupplierId", hotelMappings[0].SupplierId)
		requestWithSupplierId.SupplierHotelId = hotelMappings[0].SupplierId
	}

	wg.Add(5)

	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("GetHotelDetail Recovered ", err)
			}
		}()

		resp = m.GetHotelDetail(request.HotelFilterId)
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
	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("HotelProviderContentAction.GetRooms Recovered ", err)
			}
		}()

		hotelProviderRooms = m.HotelProviderContentAction.GetRooms(
			request.ProviderId,
			requestWithSupplierId.SupplierHotelId,
		)

		if hotelProviderRooms != nil && hotelProviderRooms.Rooms != nil {
			fmt.Println("hotelProviderRooms", len(hotelProviderRooms.Rooms))
		}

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
	}

	loyaltyScope := m.LoyaltyAction.GenerateScope(earningContext)
	if searchResponse != nil && len(searchResponse.Hotels) > 0 {
		hotel := searchResponse.Hotels[0]
		rooms := []*model.HotelRoom{}
		for _, roomType := range hotel.RoomTypes {
			//providerRoom := &hotelprovidercontent.Room{}

			var providerRoom *hotelprovidercontent.Room

			if hotelProviderRooms != nil && hotelProviderRooms.Rooms != nil {

				for _, room := range hotelProviderRooms.Rooms {

					if room.Code == roomType.OriginalRoomCode {
						providerRoom = room
						break
					}
				}
			}
			room := m.MakeRoomInformation(len(request.RequestedRooms), request.GetLos(), roomType, request.ProviderId, providerRoom, loyaltyScope)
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

		/*
			-- no loyalty is required here
			hotelLoyaltyInfo = m.LoyaltyAction.GetHotelLoyaltyInfo(&model.LoyaltyHotelRequest{
				Context: earningContext,
			})

			if hotelLoyaltyInfo != nil && hotelLoyaltyInfo.Items == nil {
				hotelLoyaltyInfo.Items = []*model.LoyaltyHotelInfoItem{}
			}
		*/

		resp.TripAdvisorRating = int(hotel.TripAdvisorRating)
		resp.TripAdvisorReviewCount = hotel.TripAdvisorReviewCount
		resp.TripAdvisorRatingUrl = utils.MakeUrlSecure(hotel.TripAdvisorRatingUrl)
		resp.AllPaxNamesRequired = hotel.AllPaxNamesRequired

		resp.Rooms = rooms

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

	//recommeded rooms
	resp.RecommendedRooms = m.MakeRecommendedRooms(resp.Rooms)

	resp.Meta = &model.Meta{
		Provider: &model.Provider{
			Id:      request.ProviderId,
			Type:    request.Type,
			Package: request.ProviderId == 5 || request.ProviderId == 19,
		},
		ProfileCurrency: m.Context.Profile.CurrencyCode,
		// AgencyConfigType: m.Context.Agency.CurrencyCode,
		PaymentMethods:   paymentMethods,
		HotelLoyaltyInfo: hotelLoyaltyInfo,
		GstInfo:          gstResponse,
	}

	m.Context.PriceLogTaskQueueManager.AddTaskItem(&utils.TaskItem{
		Payload: &model.PricelogPayload{
			ActionTypeId:  model.PricelogPayloadTypeId_HotelMain,
			ActionId:      request.ActionId,
			ProfileId:     m.Context.Profile.Id,
			RequestedAt:   requestedAt,
			RequestValue:  request,
			ResponseValue: resp,
		},
	})

	return resp
}
