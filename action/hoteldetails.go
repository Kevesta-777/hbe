package action

import (
	"encoding/json"
	"fmt"
	"roomres/action/deferred"
	"roomres/action/gst"
	hotelprovidercontent2 "roomres/action/hotelprovidercontent"
	"roomres/action/loyalty"
	"roomres/action/margin"
	strategy2 "roomres/action/strategy"
	utils2 "roomres/action/utils"
	"roomres/hbemodels"
	"roomres/hbemodels/commissionprovider"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/model/hotelprovidercontent"
	"roomres/model/strategy"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strings"
	"sync"
	"time"
)

type HotelDetailAction struct {
	Context   *rrcontext.Context
	HbeClient *hbemodels.HbeClient

	MarginAction               *margin.MarginAction
	PaymentAction              *PaymentAction
	LoyaltyAction              *loyalty.LoyaltyAction
	GstAction                  *gst.GstAction
	ItineraryAction            *ItineraryAction
	ProviderInventoryAction    *ProviderInventoryAction
	HotelProviderContentAction *hotelprovidercontent2.HotelProviderContentAction
	StrategyAction             *strategy2.StrategyAction
	DeferRuleAction            *deferred.DeferRuleAction

	CountrySimpleRepository      repository.ICountrySimpleRepository
	UserRepository               repository.IUserRepository
	AgencyRepository             repository.IAgencyRepository
	HotelRepository              repository.IHotelRepository
	HotelMappingRepository       repository.IHotelMappingRepository
	HotelDescriptionRepository   repository.IHotelDescriptionRepository
	ProviderRepository           repository.IProviderRepository
	RapidHotelSpecificRepository repository.IRapidHotelSpecificRepository
	HotelStatRepository          repository.IHotelStatRepository
	AffiliateProfileRepository   repository.IAffiliateProfileRepository
}

func NewHotelDetailAction(context *rrcontext.Context) *HotelDetailAction {
	return &HotelDetailAction{
		Context:   context,
		HbeClient: hbemodels.NewHbeClientWithDefaults(context),

		MarginAction:               margin.NewMarginAction(context),
		PaymentAction:              NewPaymentAction(context),
		LoyaltyAction:              loyalty.NewLoyaltyAction(context),
		GstAction:                  gst.NewGstAction(context),
		ItineraryAction:            NewItineraryAction(context),
		ProviderInventoryAction:    NewProviderInventoryAction(context),
		HotelProviderContentAction: hotelprovidercontent2.NewHotelProviderContentAction(context),
		StrategyAction:             strategy2.NewStrategyAction(context),
		DeferRuleAction:            deferred.NewDeferRuleAction(context),

		CountrySimpleRepository:      context.RepositoryFactory.CreateCountrySimpleRepository(),
		UserRepository:               context.RepositoryFactory.CreateUserRepository(),
		HotelRepository:              context.RepositoryFactory.CreateHotelRepository(),
		HotelMappingRepository:       context.RepositoryFactory.CreateHotelMappingRepository(),
		HotelDescriptionRepository:   context.RepositoryFactory.CreateHotelDescriptionRepository(),
		ProviderRepository:           context.RepositoryFactory.CreateProviderRepository(),
		RapidHotelSpecificRepository: context.RepositoryFactory.CreateRapidHotelSpecificRepository(),
		HotelStatRepository:          context.RepositoryFactory.CreateHotelStatRepository(),
		AgencyRepository:             context.RepositoryFactory.CreateAgencyRepository(),
		AffiliateProfileRepository:   context.RepositoryFactory.CreateAffiliateProfileRepository(),
	}
}

func (m *HotelDetailAction) GetCountryList() []*model.Country {
	result := []*model.Country{}
	countries := m.CountrySimpleRepository.List()
	for _, country := range countries {
		result = append(result, &model.Country{
			CountryId:   country.Id,
			CountryName: country.Name,
			CountryCode: country.Code,
		})
	}
	return result
}

func (m *HotelDetailAction) GetUserSetting(userId int) *model.UserSetting {
	userProfile := m.Context.Profile

	settingData := userProfile.Variables[repository.StripePublicApiKyEnum]

	return &model.UserSetting{
		UserId:   userId,
		StripePk: settingData.Value,
	}
}

func (m *HotelDetailAction) GetHotelDetail(hotelId int) *model.HotelDetailResponse {
	var hotel *repository.Hotel = nil
	var description *repository.HotelDescription = nil
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("GetFullInfo Recovered ", err)
			}
		}()

		//hotel = m.HotelRepository.GetFullInfo(hotelId)
		hotel = m.HotelProviderContentAction.GetFullInfo(hotelId)
		wg.Done()
	}()
	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("HotelDescriptionRepository Recovered ", err)
			}
		}()

		//description = m.HotelDescriptionRepository.Get(hotelId)
		//description = m.HotelDescriptionRepository.Get(request.HotelFilterId)
		description = m.HotelProviderContentAction.GetHotelDescription(hotelId)
		wg.Done()
	}()
	wg.Wait()

	hotelImages := []*model.HotelImage{}
	attributes := []*model.Attribute{}
	for _, image := range hotel.HotelImages {
		hotelImages = append(hotelImages, &model.HotelImage{
			Url:     image.ImageUrl,
			UrlFull: strings.Replace(utils.MakeUrlSecure(image.ImageUrl), "_b", "_z", -1),
			Caption: image.Caption,
			Default: image.DefaultImage,
		})
	}

	for i := len(hotelImages) - 1; i < 3; i++ {
		hotelImages = append(hotelImages, &model.HotelImage{
			Url:     "https://content-room-res.s3.ap-southeast-2.amazonaws.com/no_room_image_available_hotelimage.png",
			UrlFull: "https://content-room-res.s3.ap-southeast-2.amazonaws.com/no_room_image_available_hotelimage.png",
			Caption: "",
			Default: false,
		})
	}

	for _, item := range hotel.HotelAttributes {
		attributes = append(attributes, &model.Attribute{
			Id:          item.AttributeId,
			Type:        item.Type,
			SubType:     item.SubType,
			Description: item.AttributeDesc,
		})
	}

	address := hotel.Address1
	if hotel.Address2 != "" {
		address += ", " + hotel.Address2
	}
	if hotel.City != "" {
		address += ", " + hotel.City
	}
	if hotel.State != "" {
		address += ", " + hotel.State
	}
	if hotel.PostalCode != "" {
		address += ", " + hotel.PostalCode
	}
	if hotel.Country != "" {
		address += ", " + hotel.Country
	}

	ret := &model.HotelDetailResponse{
		HotelId:    hotelId,
		Name:       hotel.Name,
		Address:    address,
		Address1:   hotel.Address1,
		Address2:   hotel.Address2,
		City:       hotel.City,
		State:      hotel.State,
		Postcode:   hotel.PostalCode,
		StarRating: hotel.StarRating,
		Country:    hotel.Country,
		Lat:        utils.ConvertFloat32ToString(hotel.Lat),
		Lon:        utils.ConvertFloat32ToString(hotel.Lon),
		Images:     hotelImages,
		Attributes: attributes,
		Rooms:      []*model.HotelRoom{},
	}

	if hotel.GuestRating != nil {
		ret.GuestRating = &hotelprovidercontent.GuestRating{
			Count:                 hotel.GuestRating.Count,
			RecommendationPercent: hotel.GuestRating.RecommendationPercent,
			OverallRating:         hotel.GuestRating.OverallRating,
			Items: func() []*hotelprovidercontent.GuestRatingItem {

				items := []*hotelprovidercontent.GuestRatingItem{}

				if hotel.GuestRating.Items != nil {
					for _, ratingItem := range hotel.GuestRating.Items {
						item := &hotelprovidercontent.GuestRatingItem{
							Name:          ratingItem.Name,
							Rating:        ratingItem.Rating,
							RatingPresent: true, //ratingItem.RatingPresent,
						}
						items = append(items, item)
					}
				}

				return items
			}(),
		}
	}

	if description != nil {
		ret.Description = &model.HotelDescription{
			LangCode: description.LanguageCode,
			Value:    description.PropertyDescription,
		}
	}

	return ret
}
func (m *HotelDetailAction) GetHotelDetailForBooking(request *model.HotelDetailRequest) *model.HotelDetailResponse {
	var hotel *repository.Hotel = nil
	//hotel = m.HotelRepository.GetFullInfo(request.HotelFilterId)
	hotel = m.HotelProviderContentAction.GetFullInfo(request.HotelFilterId)

	hotelImages := []*model.HotelImage{}
	for _, image := range hotel.HotelImages {
		hotelImages = append(hotelImages, &model.HotelImage{
			Url:     image.ImageUrl,
			UrlFull: strings.Replace(image.ImageUrl, "_b", "_z", -1),
			Caption: image.Caption,
			Default: image.DefaultImage,
		})
	}

	address := hotel.Address1
	if hotel.Address2 != "" {
		address += ", " + hotel.Address2
	}
	if hotel.City != "" {
		address += ", " + hotel.City
	}
	if hotel.State != "" {
		address += ", " + hotel.State
	}
	if hotel.PostalCode != "" {
		address += ", " + hotel.PostalCode
	}
	if hotel.Country != "" {
		address += ", " + hotel.Country
	}

	ret := &model.HotelDetailResponse{
		HotelId:    request.HotelFilterId,
		Name:       hotel.Name,
		Address:    address,
		Address1:   hotel.Address1,
		Address2:   hotel.Address2,
		City:       hotel.City,
		State:      hotel.State,
		Postcode:   hotel.PostalCode,
		StarRating: hotel.StarRating,
		Country:    hotel.Country,
		Lat:        utils.ConvertFloat32ToString(hotel.Lat),
		Lon:        utils.ConvertFloat32ToString(hotel.Lon),
		Images:     hotelImages,
	}

	return ret
}

type HotelDetailRequestWithSupplierId struct {
	Request         *model.HotelDetailRequest
	SupplierHotelId string
}

func (m *HotelDetailAction) GetInventory(request *model.HotelDetailRequest, mainProviderId int) ([]*models.HotelSearchResponse, map[int]*hotelprovidercontent.Rooms) {

	rules := m.ProviderInventoryAction.ListEnabledSupportingProviderInventoryRules(m.Context.Profile.Id, mainProviderId, m.ProviderRepository.ListProviders())
	affliateProfile := m.AffiliateProfileRepository.Get(m.Context.Agency.AffiliateProfileId)

	requests := []*HotelDetailRequestWithSupplierId{}
	reqBytes, _ := json.Marshal(request)

	for _, rule := range rules {

		if affliateProfile.CheckSupplierExclusion(rule.SupportingProviderId) {
			continue
		}

		if m.Context.Agency.CheckSupplierExclusion(rule.SupportingProviderId, m.Context.Profile.GetVariableValueOrEmpty(repository.ProvidersExcludedByDefaultEnum)) {
			continue
		}

		hotelMappings := m.HotelMappingRepository.ListHotelMappingByProviderAndEanHotelId_EnabledOnly(
			utils2.GetProviderIdForMapping(rule.SupportingProviderId), request.HotelFilterId)

		if len(hotelMappings) == 0 {

			fmt.Println("no mappings ", request.HotelFilterId, " ", rule.SupportingProviderId)

			continue
		}

		cloneRequest := &model.HotelDetailRequest{}
		json.Unmarshal(reqBytes, cloneRequest)

		cloneRequest.ProviderId = rule.SupportingProviderId

		requests = append(requests, &HotelDetailRequestWithSupplierId{
			Request:         cloneRequest,
			SupplierHotelId: hotelMappings[0].SupplierId,
		})

	}

	roomsContent := map[int]*hotelprovidercontent.Rooms{}

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("GetInventory HotelProviderContentAction.GetRooms Recovered ", err)
			}
		}()

		for _, request := range requests {

			var hotelProviderRooms = m.HotelProviderContentAction.GetRooms(
				request.Request.ProviderId,
				request.SupplierHotelId,
			)

			roomsContent[request.Request.ProviderId] = hotelProviderRooms
		}

		wg.Done()
	}()

	responses := m.SearchRequests(requests)

	wg.Wait()

	return responses, roomsContent
}

func (m *HotelDetailAction) GetPaymentMethods(userId int) []*model.PaymentMethod {
	result := []*model.PaymentMethod{}

	return result
}

func (m *HotelDetailAction) GetCreditLimitInfo(agencyId int) *model.CreditLimitInfo {
	agency := m.AgencyRepository.Get(agencyId)
	notBilledTotal := m.AgencyRepository.GetNotBilledAmount(agencyId)
	unpaid_total := m.AgencyRepository.GetUnpaidAmount(agencyId)
	deferred_total := m.AgencyRepository.GetDeferrdTotal(agencyId)
	remaining := float32(agency.CreditLimit) - notBilledTotal - unpaid_total
	remainingDeferredCredit := float32(agency.CreditDeferLimit) - deferred_total
	if remaining < 0 {
		remaining = 0
	}
	if remainingDeferredCredit < 0 {
		remainingDeferredCredit = 0
	}
	result := &model.CreditLimitInfo{
		CreditLimit:             float32(agency.CreditLimit),
		UnpaidTotal:             unpaid_total,
		NotBilledTotal:          notBilledTotal,
		RemainingCredit:         remaining,
		CreditDeferLimit:        float32(deferred_total),
		RemainingDeferredCredit: remainingDeferredCredit,
	}

	return result
}

func (m *HotelDetailAction) SearchRequests(requests []*HotelDetailRequestWithSupplierId) []*models.HotelSearchResponse {
	responses := []*models.HotelSearchResponse{}

	closableChannel := utils.NewClosableChannel()
	var i int = 0
	var maxBatches int = 100

	if len(requests) < maxBatches {
		maxBatches = len(requests)
	}

	for i < maxBatches {
		go m.SearchRequestChannel(closableChannel, requests[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = 15000

	for len(responses) < len(requests) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			responses = append(responses, response.(*models.HotelSearchResponse))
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
			go m.SearchRequestChannel(closableChannel, requests[i])
			i++
		}
	}

	return responses
}

func (m *HotelDetailAction) SearchRequestChannel(closableChannel *utils.ClosableChannel, request *HotelDetailRequestWithSupplierId) {
	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- nil
			})
		}
	}()

	response := m.SearchRequest(request)

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- response
	})
}

func (m *HotelDetailAction) SearchRequest(requestWithSupplietId *HotelDetailRequestWithSupplierId) *models.HotelSearchResponse {

	fmt.Println("called SearchRequest")

	if !m.Context.CheckBookingTresholdBookDateString(requestWithSupplietId.Request.CheckIn) {

		return nil
	}

	request := requestWithSupplietId.Request

	hbeSearchRequest := &models.HotelSearchRequest{}
	baseRequest := &model.BaseRequest{}
	PopulateBaseRequestHeadersInfo(baseRequest, m.Context.Request.Header)
	PopulateBaseHbeRequest(baseRequest, &hbeSearchRequest.BaseRequest)

	hbeSearchRequest.ProviderId = request.ProviderId
	hbeSearchRequest.AgencyId = request.AgencyId
	hbeSearchRequest.UserId = request.UserId

	hbeSearchRequest.ActionId = request.ActionId

	hbeSearchRequest.StrategyGroupId = request.StrategyGroupId

	hbeSearchRequest.CheckIn = request.CheckIn
	hbeSearchRequest.CheckOut = request.CheckOut
	//hbeSearchRequest.HotelFilterId = ConvertIntToString(request.HotelFilterId)
	hbeSearchRequest.RecommendationOnly = request.RecommendationOnly

	if request.ExternalRef != "" {
		hbeSearchRequest.ExternalRefs = []string{request.ExternalRef}
	}

	hbeSearchRequest.AutocompleteId = fmt.Sprintf("%d", request.AutocompleteId)

	/*hotelMappings := m.HotelMappingRepository.ListHotelMappingByProviderAndEanHotelId_EnabledOnly(GetProviderIdForMapping(request.ProviderId), request.HotelFilterId)

	if len(hotelMappings) == 0 {

		fmt.Printf("%s", " no mappings")
		return nil
	}

	hbeSearchRequest.HotelIds = []string{hotelMappings[0].SupplierId}*/

	hbeSearchRequest.HotelIds = []string{requestWithSupplietId.SupplierHotelId}

	// if request.HotelFilterId > 0 {
	// 	hbeSearchRequest.HotelFilterId = fmt.Sprintf("%d", request.HotelFilterId)
	// } else {
	// 	hbeSearchRequest.HotelFilterId = ""
	// }

	hbeSearchRequest.SortType = request.SortType
	hbeSearchRequest.StarRatings = request.StarRatings
	hbeSearchRequest.MaxPrice = request.MaxPrice
	hbeSearchRequest.MinPrice = request.MinPrice

	hbeSearchRequest.Packaging = request.Packaging

	hbeSearchRequest.RequestedRooms = request.RequestedRooms

	hbeSearchRequest.Lat = 0
	hbeSearchRequest.Lon = 0

	hbeSearchRequest.PageIndex = request.PageIndex
	hbeSearchRequest.PageSize = request.PageSize

	hbeSearchRequest.Details = true
	if request.RoomId != "" {
		hbeSearchRequest.RoomId = request.RoomId
		hbeSearchRequest.RoomRateCode = request.RoomRateCode
		if request.ProviderId == 1 || request.ProviderId == 5 {
			hbeSearchRequest.SpecificRoomRefs = []string{request.RoomId + "|" + request.RoomRateCode}
		} else {
			hbeSearchRequest.SpecificRoomRefs = []string{request.RoomRateCode}
		}

	}

	// admin agency profile and agency profile is assumed to be the same
	hbeSearchRequest.CurrencyCode = m.Context.Profile.CurrencyCode

	//requestStr, _ := json.Marshal(hbeSearchRequest)
	//fmt.Println("Additional Request Data", string(requestStr))

	hbeSearchResponse := m.HbeClient.SendSearchRequest(hbeSearchRequest)

	var commissionProvider commissionprovider.ICommissionProvider
	var wg sync.WaitGroup
	wg.Add(1)

	go func() {

		defer func() {
			if err := recover(); err != nil {
				fmt.Println("commissionprovider.ICommissionProvider Recovered ", err)
			}
		}()

		fmt.Println("request.AgencyId", request.AgencyId)
		if m.Context.Agency != nil {

			var strategyGroupResponse = m.StrategyAction.GetStrategyGroup(&strategy.StrategyGroupRequest{
				StrategyGroupId: request.StrategyGroupId,
				RequestDate:     time.Now().UTC(),
				AgencyId:        m.Context.Agency.Id,
				UserId:          request.UserId,
				StrategyTypeId:  repository.StrategyTypeId_Search,
			})

			commissionProvider = commissionprovider.ICommissionProvider(commissionprovider.NewFlexibleCommissionProvider(
				m.Context.Agency.ProfileId,
				request.ProviderId,
				m.Context.Agency.AffiliateProfileId,
				request.AgencyId,
				m.Context.RepositoryFactory))
			commissionProvider.ReloadCommissions()

			if strategyGroupResponse != nil {
				m.StrategyAction.AdjustCommissionProviderByProviderId(
					request.ProviderId,
					commissionProvider,
					strategyGroupResponse.MarginRules,
				)
			}
		} else {

			var strategyGroupResponse = m.StrategyAction.GetStrategyGroup(&strategy.StrategyGroupRequest{
				StrategyGroupId: request.StrategyGroupId,
				RequestDate:     time.Now().UTC(),
				AgencyId:        request.AgencyId,
				UserId:          request.UserId,
				StrategyTypeId:  repository.StrategyTypeId_Search,
			})

			agency := m.AgencyRepository.Get(request.AgencyId)
			commissionProvider = commissionprovider.ICommissionProvider(commissionprovider.NewFlexibleCommissionProvider(
				agency.ProfileId,
				request.ProviderId,
				agency.AffiliateProfileId,
				request.AgencyId,
				m.Context.RepositoryFactory))
			commissionProvider.ReloadCommissions()

			if strategyGroupResponse != nil {
				m.StrategyAction.AdjustCommissionProviderByProviderId(
					request.ProviderId,
					commissionProvider,
					strategyGroupResponse.MarginRules,
				)
			}
		}
		wg.Done()
	}()

	wg.Wait()

	if hbeSearchResponse != nil && len(hbeSearchResponse.Hotels) > 0 {

		hbeSearchResponse.Hotels[0].ProviderId = request.ProviderId

		if request.ProviderId != 23 {

			for _, roomType := range hbeSearchResponse.Hotels[0].RoomTypes {

				if request.ProviderId != 1 && request.ProviderId != 5 && request.ProviderId != 18 && request.ProviderId != 19 && request.ProviderId != 17 {
					// roomType.Rate.PerNight = commissionProvider.CalculateSellRate(roomType.Rate.PerNight)
					roomType.Rate.PerNightBase = commissionProvider.CalculateSellRate(roomType.Rate.PerNightBase)

					roomType.Rate.OriginalTotal = roomType.Rate.Total
					roomType.Rate.OriginalSurchargeTotal = roomType.Rate.SurchargeTotal

					roomType.Rate.Total = commissionProvider.CalculateSellRate(roomType.Rate.Total)
					// roomType.Rate.CommissionableTotal = commissionProvider.CalculateSellRate(roomType.Rate.CommissionableTotal)
					// roomType.Rate.NightlyRateTotal = commissionProvider.CalculateSellRate(roomType.Rate.NightlyRateTotal)
					// roomType.Rate.SurchargeTotal = commissionProvider.CalculateSellRate(roomType.Rate.SurchargeTotal)
					// roomType.Rate.GrossProfitOnline = commissionProvider.CalculateSellRate(roomType.Rate.GrossProfitOnline)

				} else {

					roomType.Rate.PerNight = commissionProvider.CalculateSellRate(roomType.Rate.PerNight)
					roomType.Rate.PerNightBase = commissionProvider.CalculateSellRate(roomType.Rate.PerNightBase)

					roomType.Rate.OriginalTotal = roomType.Rate.Total
					roomType.Rate.OriginalSurchargeTotal = roomType.Rate.SurchargeTotal

					roomType.Rate.Total = commissionProvider.CalculateSellRate(roomType.Rate.Total)
					//roomType.Rate.CommissionableTotal = commissionProvider.CalculateSellRate(roomType.Rate.CommissionableTotal)
					// roomType.Rate.NightlyRateTotal = commissionProvider.CalculateSellRate(roomType.Rate.NightlyRateTotal)
					roomType.Rate.SurchargeTotal = commissionProvider.CalculateSellRate(roomType.Rate.SurchargeTotal)
					// roomType.Rate.GrossProfitOnline = commissionProvider.CalculateSellRate(roomType.Rate.GrossProfitOnline)
				}
			}
		}
	}

	return hbeSearchResponse
}
