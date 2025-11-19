package action

import (
	"fmt"
	"roomres/action/attraction"
	"roomres/action/email"
	"roomres/action/gst"
	hotelprovidercontent2 "roomres/action/hotelprovidercontent"
	"roomres/action/loyalty"
	"roomres/action/margin"
	"roomres/hbemodels"
	"roomres/holidaytaxis"
	"roomres/model"
	attraction2 "roomres/model/attraction"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	roomresutils "roomres/utils"
	"time"

	"sync"
)

type ItineraryAttractionQuoteAction struct {
	Context          *rrcontext.Context
	HbeClient        *hbemodels.HbeClient
	HolidayTaxClient *holidaytaxis.HolidayTaxClient

	EventAction   *EventAction
	PaymentAction *PaymentAction
	TroovoAction  *TroovoAction
	GstAction     *gst.GstAction

	//CommissionProvider commissionprovider.ICommissionProvider
	MarginAction *margin.MarginAction
	EmailAction  *email.EmailAction

	LoyaltyAction              *loyalty.LoyaltyAction
	UserTransactionAction      *UserTransactionAction
	BookingAction              *BookingAction
	TransferAction             *TransferAction
	AttractionAction           *attraction.AttractionAction
	ProfileAction              *ProfileAction
	ItineraryAction            *ItineraryAction
	HotelDetailAction          *HotelDetailAction
	HotelProviderContentAction *hotelprovidercontent2.HotelProviderContentAction
	ItineraryCloneAction       *ItineraryCloneAction

	BookingRepository               repository.IBookingRepository
	BookingItineraryRepository      repository.IBookingItineraryRepository
	HotelRepository                 repository.IHotelRepository
	AgencyRepository                repository.IAgencyRepository
	UserRepository                  repository.IUserRepository
	HotelMappingRepository          repository.IHotelMappingRepository
	ProviderRepository              repository.IProviderRepository
	TransferBookingRepository       repository.ITransferBookingRepository
	ProfileRepository               repository.IProfileRepository
	AffiliateProfileRepository      repository.IAffiliateProfileRepository
	ItineraryReportRepository       repository.IItineraryReportRepository
	BookingSupplierInfoRepository   repository.IBookingSupplierInfoRepository
	AttractionBookingRepository     repository.IAttractionBookingRepository
	AttractionDestinationRepository repository.IAttractionDestinationRepository
	HotelDescriptionRepository      repository.IHotelDescriptionRepository
	ExternalHashTableRepository     repository.IExternalHashTableRepository
	DestinationImageRepository      repository.IDestinationImageRepository

	ItineraryQuotaRepository  repository.IItineraryQuotaRepository
	MerchpageClientRepository repository.IMerchpageClientRepository
	MerchpageRepository       repository.IMerchpageRepository
	ContentblockRepository    repository.IContentblockRepository
	AttractionIndexRepository repository.IAttractionIndexRepository

	Log utils.ILog
}

func NewItineraryAttractionQuoteAction(context *rrcontext.Context) *ItineraryAttractionQuoteAction {
	htProfile := context.Profile.GetVariableValueOrEmpty(repository.HolidayTaxisSettingsEnum)

	return &ItineraryAttractionQuoteAction{
		Context:          context,
		HbeClient:        hbemodels.NewHbeClientWithDefaults(context),
		HolidayTaxClient: holidaytaxis.NewTransferBookingProviderByDbProfile(htProfile, context.Log),

		EventAction:                NewEventAction(context),
		PaymentAction:              NewPaymentAction(context),
		TroovoAction:               NewTroovoAction(context),
		MarginAction:               margin.NewMarginAction(context),
		EmailAction:                email.NewEmailAction(context),
		LoyaltyAction:              loyalty.NewLoyaltyAction(context),
		UserTransactionAction:      NewUserTransactionAction(context),
		BookingAction:              NewBookingAction(context),
		TransferAction:             NewTransferAction(context),
		AttractionAction:           attraction.NewAttractionAction(context),
		GstAction:                  gst.NewGstAction(context),
		ProfileAction:              NewProfileAction(context),
		ItineraryAction:            NewItineraryAction(context),
		HotelDetailAction:          NewHotelDetailAction(context),
		HotelProviderContentAction: hotelprovidercontent2.NewHotelProviderContentAction(context),
		ItineraryCloneAction:       NewItineraryCloneAction(context),

		BookingRepository:               context.RepositoryFactory.CreateBookingRepository(),
		BookingItineraryRepository:      context.RepositoryFactory.CreateBookingItineraryRepository(),
		HotelRepository:                 context.RepositoryFactory.CreateHotelRepository(),
		AgencyRepository:                context.RepositoryFactory.CreateAgencyRepository(),
		UserRepository:                  context.RepositoryFactory.CreateUserRepository(),
		HotelMappingRepository:          context.RepositoryFactory.CreateHotelMappingRepository(),
		ProviderRepository:              context.RepositoryFactory.CreateProviderRepository(),
		TransferBookingRepository:       context.RepositoryFactory.CreateTransferBookingRepository(),
		ProfileRepository:               context.RepositoryFactory.CreateProfileRepository(),
		AffiliateProfileRepository:      context.RepositoryFactory.CreateAffiliateProfileRepository(),
		ItineraryReportRepository:       context.RepositoryFactory.CreateItineraryReportRepository(),
		BookingSupplierInfoRepository:   context.RepositoryFactory.CreateBookingSupplierInfoRepository(),
		AttractionBookingRepository:     context.RepositoryFactory.CreateAttractionBookingRepository(),
		AttractionDestinationRepository: context.RepositoryFactory.CreateAttractionDestinationRepository(),
		HotelDescriptionRepository:      context.RepositoryFactory.CreateHotelDescriptionRepository(),
		ExternalHashTableRepository:     context.RepositoryFactory.CreateExternalHashTableRepository(),
		ItineraryQuotaRepository:        context.RepositoryFactory.CreateItineraryQuotaRepository(),
		DestinationImageRepository:      context.RepositoryFactory.CreateDestinationImageRepository(),
		MerchpageClientRepository:       context.RepositoryFactory.CreateMerchpageClientRepository(),
		MerchpageRepository:             context.RepositoryFactory.CreateMerchpageRepository(),
		AttractionIndexRepository:       context.RepositoryFactory.CreateAttractionIndexRepository(),
		ContentblockRepository:          context.RepositoryFactory.CreateContentblockRepository(),
		Log:                             context.Log,
	}
}

func (m *ItineraryAttractionQuoteAction) GetCustomerQuote(request *model.RequestAttractionQuoteByGuid) (*model.ResponseAttractionCustomerQuota, error) {
	merchpageClient := m.MerchpageClientRepository.GetByGuid(request.Id)
	if merchpageClient == nil {
		return nil, fmt.Errorf("Wrong page guid")
	}

	//get merchpage detail
	merchpage := m.MerchpageRepository.Get(merchpageClient.MerchPageId)
	if merchpage == nil {
		return nil, fmt.Errorf("Wrong merchpage id")
	}

	merchPageDb, err := model.NewMerchPageDb(merchpage)
	if err != nil {
		return nil, err
	}

	merchpageDetail := merchPageDb.PageDetails
	booking := m.BookingRepository.Get(merchpageClient.BookingId)
	if booking == nil {
		return nil, fmt.Errorf("Wrong booking id")
	}

	attractionCodes := []string{} //{"E-SG1-A9NSNO0098", "E-SG1-SG-CITY", "E-SG1-SG-NIGHTSF", "E-SG1-SG-CHINA", "E-SG1-SG-GARDEN", "E-SG1-A0NSNO0190"}
	for _, item := range merchpageDetail.PageConfiguratons {
		for _, productId := range item.ProductIds {
			if productId.TypeId == 3 { //attraction
				var attractionIndex = m.AttractionIndexRepository.Get(productId.Id)

				if attractionIndex != nil {
					attractionCodes = append(attractionCodes, attractionIndex.AttractionCode)
				}
			}
		}
	}

	user := m.UserRepository.Get(merchpageClient.UserId)
	agency := m.AgencyRepository.Get(merchpageClient.AgencyId)
	profileRepository := m.ProfileRepository
	profile := profileRepository.Get(agency.ProfileId, true)
	profiles := profileRepository.List(true)
	contextProfiles := map[int]*repository.Profile{}
	for _, profile := range profiles {
		contextProfiles[profile.Id] = profile
	}

	attractionAction := attraction.NewAttractionAction(&rrcontext.Context{
		User:              user,
		Agency:            agency,
		Profile:           profile,
		Profiles:          contextProfiles,
		Request:           nil,
		RepositoryFactory: m.Context.RepositoryFactory,
		Log:               m.Log,
	})

	//get pax from booking
	paxes := []*attraction2.Pax{}
	if request.Adults > 0 || len(booking.BookingDetails.Rooms) == 0 {
		for i := 0; i < request.Adults; i++ {
			paxes = append(paxes, &attraction2.Pax{
				Age:  30,
				Type: "ADULT",
			})
		}
		for i := 0; i < len(request.ChildrenAges); i++ {
			paxes = append(paxes, &attraction2.Pax{
				Age:  request.ChildrenAges[i],
				Type: "CHILD",
			})
		}
	} else {
		room := booking.BookingDetails.Rooms[0]
		guests := room.Guests
		counter := 0
		for i := 0; i < room.Adults; i++ {
			counter++
			age := 30
			if len(guests) > counter && guests[counter].Age > 0 {
				age = guests[counter].Age
			}
			paxes = append(paxes, &attraction2.Pax{
				Age:  age,
				Type: "ADULT",
			})
		}
		for i := 0; i < room.Children; i++ {
			age := 10
			counter++
			if len(guests) > counter && guests[counter].Age > 0 {
				age = guests[counter].Age
			}
			paxes = append(paxes, &attraction2.Pax{
				Age:  age,
				Type: "CHILD",
			})
		}
	}

	startDate := request.StartDate
	if request.Adults == 0 && booking.CheckIn.After(time.Now()) {
		startDate = booking.CheckIn.AddDate(0, 0, 1).Format(utils.LayoutYYYYMMDD)
	}

	attractionSearchResult := attractionAction.SearchAttractionsMultiCodeFiltered(&model.AttractionMultiCodeSearchRequest{
		From:          startDate,
		To:            startDate,
		Paxes:         paxes,
		ActivityCodes: attractionCodes,
		PageIndex:     1,
		PageSize:      100,
	})

	fmt.Println("search result", attractionSearchResult.Error, len(attractionSearchResult.Result.Activities))

	if attractionSearchResult.Error != nil {
		return nil, fmt.Errorf("Error on attraction search")
	}

	//add 12% fee
	m.ApplyAdditionalMarkup(attractionSearchResult)
	activities := attractionSearchResult.Result.Activities

	//logo
	logos := []string{}

	var agencySetting = m.AgencyRepository.GetSettings(agency.Id)

	if agencySetting != nil && agencySetting.AgencyLogo != nil && agencySetting.AgencyLogo.Url != "" {
		logos = append(logos, agencySetting.AgencyLogo.Url)
	}

	if len(logos) == 0 && user != nil && user.UserSettings.HasAvatar() {

		logos = append(logos, user.UserSettings.Avatar.ImgUrl)
	}

	if len(logos) == 0 && !agency.SettingsCheckVoucherUserAgencyLogoVsUserAvatar() {

		affiliateProfile := m.AffiliateProfileRepository.Get(agency.AffiliateProfileId)
		if affiliateProfile != nil && affiliateProfile.AffiliateProfileDetails != nil && affiliateProfile.AffiliateProfileDetails.LogoVoucher != "" {

			logos = append(logos, affiliateProfile.AffiliateProfileDetails.LogoVoucher)
		}
	}

	if len(logos) == 0 {
		agencyDb, err := model.NewAgencyDbFromAgency(agency)
		if err == nil && agencyDb.Details != nil && agencyDb.Details.LogoLibrary != nil {
			for _, logo := range agencyDb.Details.LogoLibrary.Items {
				logos = append(logos, logo.Url)
			}
		}
	}

	result := &model.ResponseAttractionCustomerQuota{
		Id:                  merchpageClient.Id,
		UserId:              merchpageClient.UserId,
		AgencyId:            merchpageClient.AgencyId,
		BookingId:           merchpageClient.BookingId,
		PageUuid:            merchpageClient.PageUuid,
		MerchPageId:         merchpageClient.MerchPageId,
		CustomerName:        booking.CustomerName,
		CustomerEmail:       booking.Email,
		PackageName:         "Our Best Selling Singapore Activities",
		PackageDescription:  "Check out some of our top activity recommendations",
		PackageDescription2: "Enter your date to see prices for all available options",
		PackageDescription3: "Pay and confirm your activity instantly",
		DestinationImageUrl: "https://content-room-res.s3-ap-southeast-2.amazonaws.com/destinations/Sydney.png",
		MerchpageDetail:     merchpageDetail,
		Attractions:         activities,
		Paxes:               paxes,
		StartDate:           startDate,
	}

	if len(logos) > 0 {
		result.AgencyLogo = logos[0]
	}

	//get title and image url

	if merchpageDetail.BannerContentBlockAdId > 0 {
		banner := m.ContentblockRepository.GetAd(merchpageDetail.BannerContentBlockAdId)
		if banner != nil {
			result.DestinationImageUrl = banner.ImageUrl
			result.PackageName = banner.Title
		}
	}

	return result, nil
}

func (m *ItineraryAttractionQuoteAction) GetAttractionQuoteStep2(request *model.RequestAttractionQuoteStep2) (*model.ResponseAttractionQuoteStep2, error) {
	merchpageClient := m.MerchpageClientRepository.GetByGuid(request.Uuid)
	if merchpageClient == nil {
		return nil, fmt.Errorf("Wrong page guid")
	}

	user := m.UserRepository.Get(merchpageClient.UserId)
	agency := m.AgencyRepository.Get(merchpageClient.AgencyId)
	profileRepository := m.ProfileRepository
	profile := profileRepository.Get(agency.ProfileId, true)
	profiles := profileRepository.List(true)
	contextProfiles := map[int]*repository.Profile{}
	for _, profile := range profiles {
		contextProfiles[profile.Id] = profile
	}

	attractionAction := attraction.NewAttractionAction(&rrcontext.Context{
		User:              user,
		Agency:            agency,
		Profile:           profile,
		Profiles:          contextProfiles,
		Request:           nil,
		RepositoryFactory: m.Context.RepositoryFactory,
		Log:               m.Log,
	})

	taskCount := len(request.ActivityCodes)
	MaxConcurrentCount := 3

	taskQueue := make(chan int, taskCount)
	resultChannel := make(chan *model.ActivityDetail, taskCount)
	var wg sync.WaitGroup

	// Create a channel to control the number of concurrent tasks
	concurrentSem := make(chan struct{}, MaxConcurrentCount)

	for i := 1; i <= taskCount; i++ {
		taskQueue <- i
	}

	close(taskQueue)

	paxes := []*model.PaxRequest{}
	for i := 0; i < request.Adults; i++ {
		paxes = append(paxes, &model.PaxRequest{
			Age:  30,
			Type: "ADULT",
		})
	}
	for i := 0; i < len(request.ChildrenAges); i++ {
		paxes = append(paxes, &model.PaxRequest{
			Age:  request.ChildrenAges[i],
			Type: "CHILD",
		})
	}

	for i := 0; i < MaxConcurrentCount; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for taskNumber := range taskQueue {
				concurrentSem <- struct{}{} // Acquire a slot in the semaphore

				// Perform the task
				activity := attractionAction.GetDetailActivity(&model.AttractionDetailRequest{
					From:         request.StartDate,
					To:           request.EndDate,
					ActivityCode: request.ActivityCodes[taskNumber-1],
					Paxes:        paxes,
				})

				// Send the result back to the main Goroutine
				resultChannel <- activity.Result

				<-concurrentSem // Release the slot in the semaphore
			}
		}()
	}

	wg.Wait()
	close(resultChannel)

	// Collect and process the results
	activityDetails := []*model.ActivityDetail{}
	for result := range resultChannel {
		if result != nil {
			fmt.Printf("Task %d result: %s\n", result.Name)
			activityDetails = append(activityDetails, result)
		}
	}

	wg.Wait()
	fmt.Println("All tasks completed.")

	fmt.Println("search result", len(activityDetails))

	//add 12% fee
	m.ApplyAdditionalMarkup2(activityDetails)

	result := &model.ResponseAttractionQuoteStep2{
		Attractions: activityDetails,
	}

	return result, nil
}

func (m *ItineraryAttractionQuoteAction) GetAttractionQuoteStep3(request *model.RequestAttractionQuoteStep3) (*model.ResponseAttractionQuoteStep3, error) {
	merchpageClient := m.MerchpageClientRepository.GetByGuid(request.Uuid)
	if merchpageClient == nil {
		return nil, fmt.Errorf("Wrong page guid")
	}

	user := m.UserRepository.Get(merchpageClient.UserId)
	agency := m.AgencyRepository.Get(merchpageClient.AgencyId)
	profileRepository := m.ProfileRepository
	profile := profileRepository.Get(agency.ProfileId, true)

	settingData := profile.Variables[repository.StripePublicApiKyEnum]

	profiles := profileRepository.List(true)
	contextProfiles := map[int]*repository.Profile{}
	for _, profile := range profiles {
		contextProfiles[profile.Id] = profile
	}

	attractionAction := attraction.NewAttractionAction(&rrcontext.Context{
		User:              user,
		Agency:            agency,
		Profile:           profile,
		Profiles:          contextProfiles,
		Request:           nil,
		RepositoryFactory: m.Context.RepositoryFactory,
		Log:               m.Log,
	})

	paxes := []*model.PaxRequest{}
	for i := 0; i < request.Adults; i++ {
		paxes = append(paxes, &model.PaxRequest{
			Age:  30,
			Type: "ADULT",
		})
	}
	for i := 0; i < len(request.ChildrenAges); i++ {
		paxes = append(paxes, &model.PaxRequest{
			Age:  request.ChildrenAges[i],
			Type: "CHILD",
		})
	}

	activity := attractionAction.GetDetailActivity(&model.AttractionDetailRequest{
		From:         request.StartDate,
		To:           request.EndDate,
		ActivityCode: request.ActivityCode,
		ModalityCode: request.ModalityCode,
		Paxes:        paxes,
	})

	//add 12% fee
	m.ApplyAdditionalMarkup3(activity.Result)

	return &model.ResponseAttractionQuoteStep3{
		Activity: activity.Result,
		StripePk: settingData.Value,
	}, nil
}

func (m *ItineraryAttractionQuoteAction) ConfirmAttractionQuoteBooking(request *model.RequestAttractionQuoteBookingConfirm) (*model.ResponseAttractionQuoteBookingConfirm, error) {
	merchpageClient := m.MerchpageClientRepository.GetByGuid(request.Uuid)
	if merchpageClient == nil {
		return nil, fmt.Errorf("Wrong page guid")
	}

	user := m.UserRepository.Get(merchpageClient.UserId)
	agency := m.AgencyRepository.Get(merchpageClient.AgencyId)
	agency.AgencySettingsParams = m.AgencyRepository.GetSettings(merchpageClient.AgencyId)
	profileRepository := m.ProfileRepository
	profile := profileRepository.Get(agency.ProfileId, true)
	profiles := profileRepository.List(true)
	contextProfiles := map[int]*repository.Profile{}
	for _, profile := range profiles {
		contextProfiles[profile.Id] = profile
	}

	itineraryAction := NewItineraryAction(&rrcontext.Context{
		User:              user,
		Agency:            agency,
		Profile:           profile,
		Profiles:          contextProfiles,
		Request:           nil,
		RepositoryFactory: m.Context.RepositoryFactory,
		Log:               m.Log,
	})

	itinerary, err := itineraryAction.CreateClientAttractionItinerary(&model.AttractionItineraryRequest{
		AgencyId: agency.Id,
		UserId:   user.Id,
		BookingRequest: &model.AttractionBookingRequest{
			AgencyId:     agency.Id,
			UserId:       user.Id,
			From:         request.From,
			To:           request.To,
			RateKey:      request.RateKey,
			Sessions:     request.Sessions,
			ActivityCode: request.ActivityCode,
			ModalityCode: request.ModalityCode,
			Paxes:        request.Paxes,
			Email:        request.Email,
			Phone:        request.Phone,
			UseTemplate:  false,
			Answers:      request.Answers,
		},
		UseTemplate: false,
	})

	if err != nil {
		fmt.Println("Failed to create itinerary", err)
		return nil, err
	}

	fmt.Println("itinerary", itinerary.Id)

	//confirm itinerary
	ret := itineraryAction.ConfirmClientItinerary(&repository.ItineraryRequest{
		AgencyId: agency.Id,
		UserId:   user.Id,

		ItineraryId: itinerary.Id,

		PaymentMethodId: request.CcId,
		PaymentIntentId: request.PaymentIntentId,
		Token:           request.StripeToken,
		PaymentType:     request.PaymentType,
		CCType:          request.CCType,
		CCNumber:        request.CCNumber,
		CCName:          request.CCName,
		CCExpMonth:      request.CCExpMonth,
		CCExpYear:       request.CCExpYear,
		Cvv:             request.Cvv,
	})

	fmt.Println("itinerary confirmation", ret.Id)

	return &model.ResponseAttractionQuoteBookingConfirm{
		Result: ret,
	}, nil
}

const ADDITIONAL_MARKUP_FEE = 15

func (m *ItineraryAttractionQuoteAction) ApplyAdditionalMarkup(searchResponse *model.AttractionSearchResponse) {
	for _, activity := range searchResponse.Result.Activities {
		for _, paxAmount := range activity.PaxAmounts {
			paxAmount.Amount = roomresutils.Round(paxAmount.Amount*(100+ADDITIONAL_MARKUP_FEE)/100.0, 0.05)
			paxAmount.BoxOfficeAmount = roomresutils.Round(paxAmount.BoxOfficeAmount*(100+ADDITIONAL_MARKUP_FEE)/100.0, 0.05)
		}
	}
}

func (m *ItineraryAttractionQuoteAction) ApplyAdditionalMarkup2(activities []*model.ActivityDetail) {
	for _, activity := range activities {
		for _, paxAmount := range activity.PaxAmounts {
			// fmt.Println("paxAmount.Amount before", paxAmount.Amount)
			paxAmount.Amount = roomresutils.Round(paxAmount.Amount*(100+ADDITIONAL_MARKUP_FEE)/100.0, 0.05)
			paxAmount.BoxOfficeAmount = roomresutils.Round(paxAmount.BoxOfficeAmount*(100+ADDITIONAL_MARKUP_FEE)/100.0, 0.05)
			// fmt.Println("paxAmount.Amount after", paxAmount.Amount)
		}

		for _, modality := range activity.Modalities {
			for _, rate := range modality.Rates {
				for _, rateDetail := range rate.RateDetails {
					rateDetail.TotalAmount.Amount = roomresutils.Round(rateDetail.TotalAmount.Amount*(100+ADDITIONAL_MARKUP_FEE)/100.0, 0.05)
					rateDetail.TotalAmount.BoxOfficeAmount = roomresutils.Round(rateDetail.TotalAmount.BoxOfficeAmount*(100+ADDITIONAL_MARKUP_FEE)/100.0, 0.05)
				}
			}
		}
	}
}

func (m *ItineraryAttractionQuoteAction) ApplyAdditionalMarkup3(activity *model.ActivityDetail) {
	for _, paxAmount := range activity.PaxAmounts {
		// fmt.Println("paxAmount.Amount before", paxAmount.Amount)
		paxAmount.Amount = roomresutils.Round(paxAmount.Amount*(100+ADDITIONAL_MARKUP_FEE)/100.0, 0.05)
		paxAmount.BoxOfficeAmount = roomresutils.Round(paxAmount.BoxOfficeAmount*(100+ADDITIONAL_MARKUP_FEE)/100.0, 0.05)
		// fmt.Println("paxAmount.Amount after", paxAmount.Amount)
	}

	for _, modality := range activity.Modalities {
		for _, rate := range modality.Rates {
			for _, rateDetail := range rate.RateDetails {
				rateDetail.TotalAmount.Amount = roomresutils.Round(rateDetail.TotalAmount.Amount*(100+ADDITIONAL_MARKUP_FEE)/100.0, 0.05)
				rateDetail.TotalAmount.BoxOfficeAmount = roomresutils.Round(rateDetail.TotalAmount.BoxOfficeAmount*(100+ADDITIONAL_MARKUP_FEE)/100.0, 0.05)
				for _, opDate := range rateDetail.OperationDates {
					for _, item := range opDate.CancellationPolicies {
						item.Amount = roomresutils.Round(item.Amount*(100+ADDITIONAL_MARKUP_FEE)/100.0, 0.05)
					}
				}
			}
		}
	}
}
