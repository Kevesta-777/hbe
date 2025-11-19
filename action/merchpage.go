package action

import (
	"fmt"
	. "roomres/action/attraction"
	"roomres/hbemodels"
	"roomres/hbemodels/models"
	"roomres/holidaytaxis"
	"roomres/model"
	"roomres/model/attraction"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"sync"

	uuid "github.com/satori/go.uuid"
)

// type ValidationResult struct {
// 	Success  bool
// 	Messages []string
// }

type MerchpageAction struct {
	Context                   *rrcontext.Context
	HbeClient                 *hbemodels.HbeClient
	HolidayTaxClient          *holidaytaxis.HolidayTaxClient
	HbeSearchClient           *hbemodels.HbeSearchClient
	PaymentAction             *PaymentAction
	HotelDetailAction         *HotelDetailAction
	AttractionAction          *AttractionAction
	RefundRepository          repository.IRefundRepository
	MerchpageRepository       repository.IMerchpageRepository
	HotelRepository           repository.IHotelRepository
	ContentblockRepository    repository.IContentblockRepository
	AttractionIndexRepository repository.IAttractionIndexRepository
	Log                       utils.ILog
}

func NewMerchpageAction(context *rrcontext.Context) *MerchpageAction {

	htProfile := context.Profile.GetVariableValueOrEmpty(repository.HolidayTaxisSettingsEnum)

	return &MerchpageAction{
		Context:                   context,
		HbeClient:                 hbemodels.NewHbeClientWithDefaults(context),
		HbeSearchClient:           hbemodels.NewHbeSearchClientWithDefaults(context),
		HolidayTaxClient:          holidaytaxis.NewTransferBookingProviderByDbProfile(htProfile, context.Log),
		MerchpageRepository:       context.RepositoryFactory.CreateMerchpageRepository(),
		ContentblockRepository:    context.RepositoryFactory.CreateContentblockRepository(),
		HotelRepository:           context.RepositoryFactory.CreateHotelRepository(),
		HotelDetailAction:         NewHotelDetailAction(context),
		AttractionAction:          NewAttractionAction(context),
		AttractionIndexRepository: context.RepositoryFactory.CreateAttractionIndexRepository(),
	}
}

func (m *MerchpageAction) GetMerchpageByGuid(id string) (*model.Merchpage, error) {
	merchpage := m.MerchpageRepository.GetByGuid(id)

	merchPageDb, err := model.NewMerchPageDb(merchpage)
	merchpageDetail := merchPageDb.PageDetails

	if err != nil {
		return nil, err
	}
	var merchHotels []*model.MerchHotelView

	if merchpageDetail.PageConfiguratons[0] != nil {
		if merchpageDetail.PageConfiguratons[0].PageConfigurationTypeId == 1 {
			for _, hotelId := range merchpageDetail.PageConfiguratons[0].HotelIds {
				// hotelDetail := m.HotelDetailAction.GetHotelDetail(hotelId)
				hotel := m.HotelRepository.Get(hotelId)
				merchHotel := &model.MerchHotelView{
					HotelName: hotel.Name,
					HotelId:   hotel.HotelId,
				}
				merchHotels = append(merchHotels, merchHotel)
			}
		}

	}
	bannerUrl := ""
	if merchpageDetail.BannerContentBlockAdId > 0 {
		banner := m.ContentblockRepository.GetAd(merchpageDetail.BannerContentBlockAdId)
		bannerUrl = banner.ImageUrl
	}

	resMerchPage := &model.Merchpage{
		Id:       merchpage.Id,
		PageUuid: merchpage.PageUuid,
		//PageDetails: merchpage.PageDetails,
		Hotels:    merchHotels,
		BannerUrl: bannerUrl,
		PageName:  merchpage.PageName,

		PageUrl:                m.GenerateMerchPageUrlByUuid(merchpage.PageUuid),
		BannerContentBlockAdId: merchpageDetail.BannerContentBlockAdId,
	}

	return resMerchPage, nil
}

func (m *MerchpageAction) GetMerchpageById(id int) (*model.Merchpage, error) {
	merchpage := m.MerchpageRepository.Get(id)

	merchPageDb, err := model.NewMerchPageDb(merchpage)
	merchpageDetail := merchPageDb.PageDetails

	if err != nil {
		return nil, err
	}
	var merchProducts []*model.MerchProductView

	if merchpageDetail.PageConfiguratons[0] != nil {
		if merchpageDetail.PageConfiguratons[0].PageConfigurationTypeId == 1 {
			for _, productId := range merchpageDetail.PageConfiguratons[0].ProductIds {
				if productId.TypeId == 1 {
					hotel := m.HotelRepository.Get(productId.Id)
					merchProduct := &model.MerchProductView{
						Id:     hotel.HotelId,
						TypeId: productId.TypeId,
						Name:   hotel.Name,
					}
					merchProducts = append(merchProducts, merchProduct)
				} else if productId.TypeId == 3 {
					attraction := m.AttractionIndexRepository.Get(productId.Id)
					merchProduct := &model.MerchProductView{
						Id:     attraction.Id,
						TypeId: productId.TypeId,
						Name:   attraction.AttractionName,
					}
					merchProducts = append(merchProducts, merchProduct)
				}
			}
		}
	}
	bannerUrl := ""
	if merchpageDetail.BannerContentBlockAdId > 0 {
		banner := m.ContentblockRepository.GetAd(merchpageDetail.BannerContentBlockAdId)
		bannerUrl = banner.ImageUrl
	}

	resMerchPage := &model.Merchpage{
		Id:       merchpage.Id,
		PageUuid: merchpage.PageUuid,
		//PageDetails: merchpage.PageDetails,
		Products:  merchProducts,
		BannerUrl: bannerUrl,
		PageName:  merchpage.PageName,

		PageUrl:                m.GenerateMerchPageUrlByUuid(merchpage.PageUuid),
		BannerContentBlockAdId: merchpageDetail.BannerContentBlockAdId,
	}

	return resMerchPage, nil
}

func (m *MerchpageAction) GenerateMerchPageUrl(pageId int) string {
	return fmt.Sprintf("%s/merch/%d", m.Context.Profile.GetVariableValueOrEmpty(repository.WebSiteUrlEnum), pageId)
}

func (m *MerchpageAction) GenerateMerchPageUrlByUuid(pageId string) string {
	return fmt.Sprintf("%s/merch/%s", m.Context.Profile.GetVariableValueOrEmpty(repository.WebSiteUrlEnum), pageId)
}

func (m *MerchpageAction) GetMerchpageList() []*model.Merchpage {
	merchpages := m.MerchpageRepository.GetList()
	resMerchpages := []*model.Merchpage{}
	for _, merchpage := range merchpages {
		resMerchPage := &model.Merchpage{
			Id: merchpage.Id,
			//PageDetails: merchpage.PageDetails,
			PageName: merchpage.PageName,
		}
		resMerchpages = append(resMerchpages, resMerchPage)
	}
	return resMerchpages
}

func (m *MerchpageAction) CreateMerchpage(request *model.NewMerchPageRequest) *model.CreateMerchpageResponse {

	guid := uuid.Must(uuid.NewV4())
	uuidstring := fmt.Sprintf("%s", guid)
	newMerchpage := &repository.Merchpage{
		Id:                request.Id,
		PageDetails:       request.PageDetails,
		AgencyCreatedById: m.Context.Agency.Id,
		UserCreatedById:   m.Context.User.Id,
		PageName:          request.PageName,
		PageUuid:          uuidstring,
	}

	merchPage := m.MerchpageRepository.Save(newMerchpage)

	merchPageResponse := &model.CreateMerchpageResponse{
		Result: true,
		Url:    m.GenerateMerchPageUrl(merchPage.Id),
	}

	return merchPageResponse
}

func (m *MerchpageAction) DeleteMerchpage(id int) error {

	error := m.MerchpageRepository.DeleteMerchpage(id)

	return error
}

func (m *MerchpageAction) SearchMerchHotels(request *model.SearchMerchHotelsRequest) *model.SearchMerchHotelResponse {

	var merchHotels []*model.MerchHotelView
	hotels := m.MerchpageRepository.SearchMerchHotels(request.SearchString)
	for _, hotel := range hotels {
		tempHotel := &model.MerchHotelView{
			HotelId:   hotel.Id,
			HotelName: hotel.Name,
		}
		merchHotels = append(merchHotels, tempHotel)
	}
	searchedMerchHotels := &model.SearchMerchHotelResponse{
		Hotels: merchHotels,
	}
	return searchedMerchHotels

}

func (m *MerchpageAction) SearchMerchHotelsWithAddress(request *model.SearchMerchHotelsRequest) *model.SearchMerchHotelWithAddressResponse {

	var merchHotels []*model.MerchHotelViewWithAddress
	hotels := m.MerchpageRepository.SearchMerchHotelsWithAddress(request.SearchString)
	for _, hotel := range hotels {
		tempHotel := &model.MerchHotelViewWithAddress{
			HotelId:      hotel.Id,
			HotelName:    hotel.Name,
			HotelAddress: hotel.Address,
		}
		merchHotels = append(merchHotels, tempHotel)
	}
	searchedMerchHotels := &model.SearchMerchHotelWithAddressResponse{
		Hotels: merchHotels,
	}
	return searchedMerchHotels

}

func (m *MerchpageAction) SearchAttractions(request *model.SearchAttractionsRequest) *attraction.AttractionSearchByAdminIndexResponse {

	response := &attraction.AttractionSearchByAdminIndexResponse{}

	indexes := m.AttractionIndexRepository.SearchByAdmin(request.Query)
	for _, index := range indexes {

		response.Items = append(response.Items, &attraction.AttractionSearchByAdminIndex{
			Id:              index.Id,
			AttractionCode:  index.AttractionCode,
			AttractionName:  index.AttractionName,
			DestinationCode: index.DestinationCode,
		})
	}

	return response
}

func (m *MerchpageAction) FilterActivityImages(images []*model.ActivityImage) []*model.ActivityImage {

	for _, image := range images {

		image.FilterImageUrls()
	}

	return images
}

func (m *MerchpageAction) GetMerchpage(request *model.MerchPageRequest) (*model.MerchpageResponse, error) {

	merchPage := m.MerchpageRepository.GetByGuid(request.MerchPageId)

	merchPageDb, err := model.NewMerchPageDb(merchPage)
	merchpageDetail := merchPageDb.PageDetails

	if err != nil {
		return nil, err
	}
	var merchHotels []*model.MerchHotel
	// var merchAttractions []*model.MerchAttraction

	var hotelIdList, attrCodeList []string

	contentblockAd := &model.ContentblockAd{}
	blockId := merchpageDetail.BannerContentBlockAdId
	if blockId > 0 {
		res := m.ContentblockRepository.GetAd(blockId)
		contentblockAd.Id = res.Id
		contentblockAd.ImageUrl = res.ImageUrl
		contentblockAd.DestinationUrl = res.DestinationUrl
		contentblockAd.Title = res.Title
		contentblockAd.Message = res.Message
		contentblockAd.AdType = res.AdType
		contentblockAd.CreatedAt = res.CreatedAt
		contentblockAd.UpdatedAt = res.UpdatedAt
	}

	merchpageResponse := &model.MerchpageResponse{
		ContentblockAd: contentblockAd,
	}

	if merchpageDetail.PageConfiguratons[0] != nil {
		if merchpageDetail.PageConfiguratons[0].PageConfigurationTypeId == 1 {
			for _, productId := range merchpageDetail.PageConfiguratons[0].ProductIds {
				if productId.TypeId == 1 {
					hotelIdStr := utils.ConvertIntToString(productId.Id)
					hotelIdList = append(hotelIdList, hotelIdStr)
					hotelDetail := m.HotelDetailAction.GetHotelDetail(productId.Id)
					merchHotel := &model.MerchHotel{
						HotelName:   hotelDetail.Name,
						Description: utils.GetPropertyLocation(hotelDetail.Description.Value),
						Images:      hotelDetail.Images,
						StarRating:  hotelDetail.StarRating,
						HotelId:     hotelDetail.HotelId,
					}
					merchHotels = append(merchHotels, merchHotel)
					merchpageResponse.Items = append(merchpageResponse.Items, map[string]interface{}{
						"productTypeId":   productId.TypeId,
						"hotelName":       hotelDetail.Name,
						"description":     utils.GetPropertyLocation(hotelDetail.Description.Value),
						"images":          hotelDetail.Images,
						"starRating":      hotelDetail.StarRating,
						"hotelId":         hotelDetail.HotelId,
						"price_per_night": "",
						"providerId":      0,
					})
				} else if productId.TypeId == 3 {
					attrDetail := m.AttractionAction.GetAttractionSummary(productId.Id)
					attrCodeList = append(attrCodeList, attrDetail.AttractionCode)
					merchpageResponse.Items = append(merchpageResponse.Items, map[string]interface{}{
						"productTypeId":   productId.TypeId,
						"attractionName":  attrDetail.AttractionName,
						"attractionCode":  attrDetail.AttractionCode,
						"destinationCode": attrDetail.DestinationCode,
						"description":     attrDetail.Description,
						"images":          m.FilterActivityImages(attrDetail.Images),
						"attractionId":    attrDetail.AttractionId,
					})
				}
			}
		}

	}

	if request.LiveRates {
		for _, item := range merchpageResponse.Items {
			itemMap := item.(map[string]interface{})
			if itemMap["productTypeId"] == 1 {
				itemMap["price_per_night"] = "0"
			} else if itemMap["productTypeId"] == 3 {
				itemMap["amounts_from"] = 0
				itemMap["activities"] = 0
			}
		}

		var hotelList []*models.SearchResponseHotel
		var activityList []*model.ActivitySimple
		var wg sync.WaitGroup
		wg.Add(2)

		var fetchHotelRates = func() {
			defer func() {
				wg.Done()
			}()

			hbeSearchRequest := &models.HotelSearchRequest{}
			hbeSearchRequest.AgencyId = request.AgencyId
			hbeSearchRequest.UserId = request.UserId
			hbeSearchRequest.CheckIn = request.CheckIn
			hbeSearchRequest.CheckOut = request.CheckOut
			hbeSearchRequest.Packaging = true
			hbeSearchRequest.RequestedRooms = request.RequestedRooms
			hbeSearchRequest.CurrencyCode = m.Context.Profile.CurrencyCode
			hbeSearchRequest.HotelIds = hotelIdList
			hbeSearchRequest.AutocompleteId = "0"
			hbeSearchRequest.PageIndex = 0
			hbeSearchRequest.PageSize = 20
			hbeSearchResponse := m.HbeSearchClient.SendSearchRequest(hbeSearchRequest)

			hotelList = hbeSearchResponse.Body
		}

		var fetchAttractionRates = func() {
			defer func() {
				wg.Done()
			}()

			paxes := []*attraction.Pax{}
			for _, room := range request.RequestedRooms {
				for i := 0; i < room.Adults; i++ {
					paxes = append(paxes, &attraction.Pax{
						Age: 30,
					})
				}
				for _, age := range room.ChildAges {
					paxes = append(paxes, &attraction.Pax{
						Age: age.Age,
					})
				}
			}

			searchRequest := &model.AttractionMultiCodeSearchRequest{
				From:          request.CheckIn,
				To:            request.CheckOut,
				Paxes:         paxes,
				ActivityCodes: attrCodeList,
				PageIndex:     1,
				PageSize:      20,
				Order:         "DEFAULT",
			}
			hbeSearchResponse := m.AttractionAction.SearchAttractionsMultiCodeFiltered(searchRequest)

			activityList = hbeSearchResponse.Result.Activities

			fmt.Println("attrCodeList", attrCodeList, len(activityList))
		}

		go fetchHotelRates()
		go fetchAttractionRates()
		wg.Wait()

		//apply hotel rates
		for _, hotelData := range hotelList {
			if hotelData.Net != nil {
				pricePerNight := float64(0.0)

				pricePerNight = float64(utils.Round(float32(hotelData.Net.PricePerNight), 0.5))
				//pricePerNight = math.Floor(float64(hotelData.Net.PricePerNight))

				for _, item := range merchpageResponse.Items {
					itemMap := item.(map[string]interface{})
					if itemMap["productTypeId"] == 1 {
						if itemMap["hotelId"] == hotelData.HotelId {
							itemMap["price_per_night"] = fmt.Sprintf("%.f", pricePerNight)
							itemMap["providerId"] = hotelData.Net.ProviderId
							break
						}
					}
				}

			} else {
				/*if hotelData.PayAtHotel != nil {
					pricePerNight = math.Ceil(float64(hotelData.PayAtHotel.PricePerNight))
				} else {
					if hotelData.Ota != nil {
						pricePerNight = math.Ceil(float64(hotelData.Ota.PricePerNight))
					}
				}*/
			}
		}
		//apply activity rates
		for _, activity := range activityList {
			for _, item := range merchpageResponse.Items {
				itemMap := item.(map[string]interface{})
				if itemMap["productTypeId"] == 3 {
					if itemMap["attractionCode"] == activity.Code {
						var amountFrom float32 = 0
						for _, paxAmount := range activity.PaxAmounts {
							if paxAmount.PaxType == "ADULT" {
								amountFrom = paxAmount.Amount
								break
							}
						}
						itemMap["amounts_from"] = amountFrom
						itemMap["activities"] = activity.ModalityCount
						break
					}
				}
			}
		}
	}

	return merchpageResponse, nil
}
