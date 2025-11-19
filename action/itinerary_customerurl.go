package action

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"regexp"
	"roomres/action/attraction"
	"roomres/action/email"
	"roomres/action/gst"
	hotelprovidercontent2 "roomres/action/hotelprovidercontent"
	"roomres/action/loyalty"
	"roomres/action/margin"
	utils2 "roomres/action/utils"
	"roomres/hbemodels"
	"roomres/holidaytaxis"
	"roomres/model"
	"roomres/model/hotelprovidercontent"
	"roomres/repository"
	resource "roomres/resource/email"
	"roomres/rrcontext"
	"roomres/utils"
	"strings"
	"time"

	. "github.com/ahmetb/go-linq"
	uuid "github.com/satori/go.uuid"
)

type ItineraryCustomerUrlAction struct {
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

	ItineraryQuotaRepository repository.IItineraryQuotaRepository

	Log utils.ILog
}

func NewItineraryCustomerUrlAction(context *rrcontext.Context) *ItineraryCustomerUrlAction {
	htProfile := context.Profile.GetVariableValueOrEmpty(repository.HolidayTaxisSettingsEnum)

	return &ItineraryCustomerUrlAction{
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

		Log: context.Log,
	}
}

func (m *ItineraryCustomerUrlAction) CustomerQuoteStep1Open(request *model.RequestItineraryCustomerUrlStep1Open) (*model.ResponseItineraryCustomerUrlStep1Open, error) {
	itinerary := m.ItineraryAction.GetItineraryForQuote(request.ItineraryId)

	result := &model.ResponseItineraryCustomerUrlStep1Open{
		Itinerary: &model.ItineraryForCustomerUrl{
			Id:          itinerary.Id,
			UserId:      itinerary.UserId,
			Name:        itinerary.Name,
			Code:        itinerary.Code,
			Status:      itinerary.Status,
			AllBookings: []*model.SimpleGeneralBooking{},
		},
	}

	//allocate bookings
	var firstBooking *repository.Booking = nil
	for _, booking := range itinerary.Bookings {
		if firstBooking == nil {
			firstBooking = booking
		}
		address := booking.Hotel.Address1 + " " + booking.Hotel.Address2
		result.Itinerary.AllBookings = append(result.Itinerary.AllBookings, &model.SimpleGeneralBooking{
			BookingId:        booking.BookingId,
			ProductTypeId:    booking.ProductTypeId,
			ProviderId:       booking.ProviderId,
			StartTime:        booking.GetStartDate(),
			Total:            booking.Total,
			CommissionPayout: booking.CommissionPayout,
			Name:             booking.Hotel.Name,
			Address:          address,
			CheckInDisplay:   booking.CheckInDisplay,
			Nights:           booking.Nights,
			Rating:           booking.Hotel.StarRating,
		})
	}

	for _, booking := range itinerary.TransferBookings {
		address := ""
		details := &model.TransferDetails{}
		err := json.Unmarshal([]byte(booking.DetailsJson), &details)
		if err != nil {
			fmt.Println("Unmarshal Error!")
		}
		Transfers := details.BookingRequest.Request.Transfers
		if len(Transfers) > 0 {
			toDetails := Transfers[0].ToDetails
			if toDetails.Flight != nil || toDetails.Cruise != nil {
				address = toDetails.Name + "(" + toDetails.Code + ")"
			} else if toDetails.Accommodation != nil {
				address = toDetails.Accommodation.Name
			}
		}

		result.Itinerary.AllBookings = append(result.Itinerary.AllBookings, &model.SimpleGeneralBooking{
			BookingId:        booking.Id,
			ProductTypeId:    booking.ProductTypeId,
			StartTime:        booking.GetStartDate(),
			Total:            booking.TotalPrice,
			CommissionPayout: booking.CommissionPayout,
			Address:          address,
			PickupOneway:     booking.PickupOneway.Format("2006-01-02"),
		})
	}

	for _, booking := range itinerary.AttractionBookings {
		if firstBooking == nil || firstBooking.CheckInDisplay > booking.CheckInDisplay {
			firstBooking = booking
		}

		address := ""
		name := ""
		attractionType := ""

		if booking.ActivityDetails.Valid {

			attractionDetails, err := model.NewAttractionDetailsFromJson(booking.ActivityDetails.String)

			if err == nil {
				address = attractionDetails.GetAddress()
				name = attractionDetails.GetName()
				attractionType = attractionDetails.ActivityDetail.Type
			}
		}
		result.Itinerary.AllBookings = append(result.Itinerary.AllBookings, &model.SimpleGeneralBooking{
			BookingId:        booking.BookingId,
			ProductTypeId:    booking.ProductTypeId,
			StartTime:        booking.GetStartDate(),
			Total:            booking.Total,
			CommissionPayout: booking.CommissionPayout,
			Name:             name,
			Address:          address,
			CheckInDisplay:   booking.CheckInDisplay,
			AttractionType:   attractionType,
		})
	}

	for _, booking := range itinerary.CarRentalBookings {
		if firstBooking == nil || firstBooking.CheckInDisplay > booking.CheckInDisplay {
			firstBooking = booking
		}

		address := ""
		name := ""

		if booking.ActivityDetails.Valid {

			carRentalDetails, err := model.NewCarRentalDetailsFromJson(booking.ActivityDetails.String)

			if err == nil {
				address = carRentalDetails.GetAddress()
				name = carRentalDetails.GetName()
			}
		}

		result.Itinerary.AllBookings = append(result.Itinerary.AllBookings, &model.SimpleGeneralBooking{
			BookingId:        booking.BookingId,
			ProductTypeId:    booking.ProductTypeId,
			StartTime:        booking.GetStartDate(),
			Total:            booking.Total,
			CommissionPayout: booking.CommissionPayout,
			Name:             name,
			Address:          address,
			CheckInDisplay:   booking.CheckInDisplay,
		})
	}

	for _, booking := range itinerary.MultiTourBookings {
		if firstBooking == nil || firstBooking.CheckInDisplay > booking.CheckInDisplay {
			firstBooking = booking
		}

		address := ""
		name := ""
		summary := ""

		if booking.ActivityDetails.Valid {

			multitourDetails, err := model.NewMultiTourDetailsFromJson(booking.ActivityDetails.String)

			if err == nil {
				address = multitourDetails.ActivityDetail.LocationCode.Location
				name = multitourDetails.ActivityDetail.Title
				summary = multitourDetails.ActivityDetail.Description
			}
		}

		result.Itinerary.AllBookings = append(result.Itinerary.AllBookings, &model.SimpleGeneralBooking{
			BookingId:        booking.BookingId,
			ProductTypeId:    booking.ProductTypeId,
			StartTime:        booking.GetStartDate(),
			Total:            booking.Total,
			CommissionPayout: booking.CommissionPayout,
			Name:             name,
			Address:          address,
			CheckInDisplay:   booking.CheckInDisplay,
			Summary:          summary,
		})
	}

	logos := []string{}

	var agencySetting = m.AgencyRepository.GetSettings(m.Context.Agency.Id)

	if agencySetting != nil && agencySetting.AgencyLogo != nil && agencySetting.AgencyLogo.Url != "" {

		logos = append(logos, agencySetting.AgencyLogo.Url)
		//result.Itinerary.AgencyLogo = agencySetting.AgencyLogo.Url
	}

	var user = m.UserRepository.Get(m.Context.User.Id)

	if user != nil && user.UserSettings.HasAvatar() {

		logos = append(logos, user.UserSettings.Avatar.ImgUrl)
	}

	if !m.Context.Agency.SettingsCheckVoucherUserAgencyLogoVsUserAvatar() {

		affiliateProfile := m.AffiliateProfileRepository.Get(m.Context.Agency.AffiliateProfileId)
		if affiliateProfile != nil && affiliateProfile.AffiliateProfileDetails != nil && affiliateProfile.AffiliateProfileDetails.LogoVoucher != "" {

			logos = append(logos, affiliateProfile.AffiliateProfileDetails.LogoVoucher)
		}

	}

	agency := m.AgencyRepository.Get(m.Context.Agency.Id)
	agencyDb, err := model.NewAgencyDbFromAgency(agency)
	if err == nil && agencyDb.Details != nil && agencyDb.Details.LogoLibrary != nil {
		for _, logo := range agencyDb.Details.LogoLibrary.Items {
			logos = append(logos, logo.Url)
		}
	}

	result.Itinerary.Logos = logos

	//destination url work
	city := ""
	country := ""
	if firstBooking != nil {
		if firstBooking.ProductTypeId == repository.ProductTypeIdHotel {
			city = firstBooking.Hotel.City
			country = firstBooking.Hotel.Country
		} else if firstBooking.ProductTypeId == repository.ProductTypeIdAttraction {
			attraction, err := model.NewAttractionBookingDbFromBooking(firstBooking)
			if err == nil {
				country = attraction.Details.ActivityDetail.CountryCode
				city = strings.ToLower(attraction.Details.ActivityDetail.DestinationName)
			}
		} else if firstBooking.ProductTypeId == repository.ProductTypeIdMultiTour {
			multitour, err := model.NewMultiTourBookingDbFromBooking(firstBooking)
			if err == nil {
				country = multitour.Details.ActivityDetail.GooglePlace.Country
				city = strings.ToLower(multitour.Details.ActivityDetail.GooglePlace.City)
			}
		} else if firstBooking.ProductTypeId == repository.ProductTypeIdTransfer {
			// booking := firstBooking.BookingData.(*repository.TransferBooking)
			// details := &model.TransferDetails{}
			// json.Unmarshal([]byte(booking.DetailsJson), &details)
			// transfer := details.BookingRequest.Request.Transfers[0]
			// transfer.ToDetails.
		}
	}

	result.DestinationCity = city
	result.DestinationCountry = country

	return result, nil
}

func (m *ItineraryCustomerUrlAction) CustomerQuoteStep1Confirm(request *model.RequestItineraryCustomerUrlStep1Confirm) (*model.ResponseItineraryCustomerUrlStep1Confirm, error) {
	//var totalPrice float32 = 0
	newPrices := []*repository.NewPriceInfo{}

	if len(request.NewPriceList) > 0 {
		for _, item := range request.NewPriceList {
			newPrice := &repository.NewPriceInfo{}

			newPrice.BookingId = item.BookingId
			newPrice.ProductTypeId = item.ProductTypeId
			newPrice.BookingTotal = item.BookingTotal
			//totalPrice = totalPrice + item.BookingTotal
			newPrices = append(newPrices, newPrice)
		}
	}

	itinerary := m.ItineraryAction.GetItineraryForQuote(request.ItineraryId)

	// isTemplate := itinerary.Status == 113
	// if !isTemplate {
	// 	request.MarginPercentage = 0
	// }

	newItinerary := m.ItineraryAction.ConvertItineraryForCustomer(itinerary, newPrices)

	itineraryQuota := m.GenerateItineraryGenerateItineraryQuota(newItinerary, request, itinerary.FirstCheckInString)
	/*hasDefaultQuota := m.ItineraryQuotaRepository.HasDefaultQuota(newItinerary.Id, request.AgencyId)
	isDefault := false
	if !hasDefaultQuota {
		isDefault = true
	}*/

	quotaDetailsJsonStr, _ := json.Marshal(itineraryQuota)
	ret := m.ItineraryQuotaRepository.Save(&repository.ItineraryQuota{
		ItineraryId:      newItinerary.Id,
		AgencyId:         request.AgencyId,
		UserId:           request.UserId,
		SharedUserId:     request.UserId,
		QuotaDetailsJson: string(quotaDetailsJsonStr),
		CreatedAt:        time.Now().UTC(),
		QuotaGuid:        fmt.Sprintf("%s", uuid.Must(uuid.NewV4())),
		IsDefault:        false,
		CustomizeStep:    1,
	})

	if m.Context.Agency != nil {
		affiliateProfile := m.AffiliateProfileRepository.Get(m.Context.Agency.AffiliateProfileId)

		if affiliateProfile.AffiliateProfileDetails.Settings.AgentsSeeOnlyPersonalTemplates {
			m.ItineraryQuotaRepository.UpdateDefaultQuotaByUser(ret.Id, ret.ItineraryId, ret.AgencyId, request.UserId)
		} else {
			m.ItineraryQuotaRepository.UpdateDefaultQuota(ret.Id, ret.ItineraryId, ret.AgencyId)
		}
	}
	config := m.Context.Profile.GetVariableValueOrEmpty(repository.SocialNetworkSettingEnum)
	var socialNetworkSetting model.SocialNetworkSetting
	json.Unmarshal([]byte(config), &socialNetworkSetting)
	return &model.ResponseItineraryCustomerUrlStep1Confirm{
		Id:                        ret.Id,
		Guid:                      ret.QuotaGuid,
		SocialNetworkSettingValue: &socialNetworkSetting,
	}, nil
}

func (m *ItineraryCustomerUrlAction) LikeCustomerQuote(request *model.RequestCustomerQuoteLike) bool {
	//send email
	itineraryQuota := m.ItineraryQuotaRepository.GetByGuid(request.Id)
	itineraryId := itineraryQuota.ItineraryId
	CustomerQuote := &model.ItineraryQuota{}
	json.Unmarshal([]byte(itineraryQuota.QuotaDetailsJson), CustomerQuote)

	itinerary := m.BookingItineraryRepository.Get(itineraryId)
	//agency := m.AgencyRepository.Get(CustomerQuote.AgencyId)
	agency := m.AgencyRepository.Get(itineraryQuota.AgencyId)
	userQuota := m.UserRepository.Get(itineraryQuota.UserId)
	var sharedUserQuota = m.UserRepository.Get(itineraryQuota.SharedUserId)
	// holdable := true

	// if itinerary.Status == repository.ItineraryStatusCustomerSubmitedSelection { //|| itinerary.Status == repository.ItineraryStatusCreated {
	// 	itinerary = m.ItineraryAction.LoadItinerary(itineraryId)
	// 	for _, booking := range itinerary.Bookings {
	// 		if booking.Status != repository.BookingStatusItineraryDraft && booking.Status != repository.BookingStatusItineraryCustomerSubmitedSelection {
	// 			holdable = false
	// 		}
	// 	}
	// 	for _, booking := range itinerary.AttractionBookings {
	// 		if booking.Status != repository.BookingStatusItineraryDraft && booking.Status != repository.BookingStatusItineraryCustomerSubmitedSelection {
	// 			holdable = false
	// 		}
	// 	}
	// 	for _, booking := range itinerary.TransferBookings {
	// 		if booking.Status != repository.BookingStatusItineraryDraft && booking.Status != repository.BookingStatusItineraryCustomerSubmitedSelection {
	// 			holdable = false
	// 		}
	// 	}
	// }

	// if holdable {
	// 	// addditional logic for hold
	// 	// 1) Check if an itinerary that is Liked has a date and a Customer Name (not a Template)
	// 	// 2) Check if the itinerary is made up of individual bookings that can ALL be held
	// 	// 3) If it is, Hold the items in
	// 	// 4) Change the email communication to the agent so that they know the result of our attempting to Hold - is it all held in at the original price, is some of it held in, what was the reason that some parts didn't hold (availability, or price change, or unknown)
	// 	// 5) Experience for end customer should not change at this stage (so the Website UI doesn't change)
	// 	// 6) We should initially look to apply this just to Customisable Quotes

	// 	//try to hold
	// 	confirmationRequest := &repository.ItineraryRequest{
	// 		AgencyId:    itineraryQuota.AgencyId,
	// 		UserId:      itineraryQuota.UserId,
	// 		ItineraryId: itinerary.Id,
	// 		CreateHold:  true,
	// 	}
	// 	m.ItineraryAction.HoldItinerary(confirmationRequest)
	// 	itinerary = m.ItineraryAction.LoadItinerary(itineraryId)

	// 	if itinerary.Status == repository.ItineraryStatusHold {
	// 		m.EmailAction.SendQuotaCustomizeHoldSuccess(itinerary.UserId, CustomerQuote.CustomerName, CustomerQuote.CustomerEmail, CustomerQuote.CustomerMobileNumber, request.Id, itinerary, CustomerQuote)
	// 	} else {
	// 		bookingStatusList := []string{}

	// 		for _, booking := range itinerary.Bookings {
	// 			if booking.Status == repository.BookingStatusItineraryHold {
	// 				bookingStatusList = append(bookingStatusList, fmt.Sprintf("<Booking ID %d> - Booking Held", booking.BookingId))
	// 			} else {
	// 				bookingStatusList = append(bookingStatusList, fmt.Sprintf("<Booking ID %d> - Booking Not Held - we are still in the process of confirming this with the supplier", booking.BookingId))
	// 			}
	// 		}

	// 		for _, booking := range itinerary.TransferBookings {
	// 			if booking.Status == repository.BookingStatusItineraryHold {
	// 				bookingStatusList = append(bookingStatusList, fmt.Sprintf("<Booking ID %d> - Booking Held", booking.Id))
	// 			} else {
	// 				bookingStatusList = append(bookingStatusList, fmt.Sprintf("<Booking ID %d> - Booking Not Held - we are still in the process of confirming this with the supplier", booking.Id))
	// 			}
	// 		}

	// 		for _, booking := range itinerary.AttractionBookings {
	// 			if booking.Status == repository.BookingStatusItineraryHold {
	// 				bookingStatusList = append(bookingStatusList, fmt.Sprintf("<Booking ID %d> - Booking Held", booking.BookingId))
	// 			} else {
	// 				bookingStatusList = append(bookingStatusList, fmt.Sprintf("<Booking ID %d> - Booking Not Held - we are still in the process of confirming this with the supplier", booking.BookingId))
	// 			}
	// 		}

	// 		m.EmailAction.SendQuotaCustomizeHoldFailure(itinerary.UserId, CustomerQuote.CustomerName, CustomerQuote.CustomerEmail, CustomerQuote.CustomerMobileNumber, request.Id, itinerary, CustomerQuote, bookingStatusList)
	// 	}
	// }

	title := ""

	if itinerary.IsTemplate() {
		title = fmt.Sprintf("A customer liked your Template Itinerary called %s", itinerary.Code)
	} else {
		title = fmt.Sprintf("Your customer liked your quote for Itinerary %s", itinerary.Code)
	}

	quoteUrl := fmt.Sprintf("https://room-res.com/CustomerQuote/%s?id=%s", strings.Replace(agency.Name, " ", "_", -1), itineraryQuota.QuotaGuid)
	itineraryUrl := fmt.Sprintf("https://room-res.com/account/itinerary?id=%d", itineraryId)

	userIds := []int{}

	if userQuota.AgencyId == agency.Id {
		userIds = append(userIds, userQuota.Id)
	} else if sharedUserQuota != nil && sharedUserQuota.AgencyId == agency.Id {
		userIds = append(userIds, sharedUserQuota.Id)
	} else {
		leadAgents := m.UserRepository.ListByAgencyIdAndRole(agency.Id, []string{repository.ROLE_ADMIN, repository.ROLE_AGENT_ADMIN})

		for _, agent := range leadAgents {

			if agent.Status == repository.USER_STATUS_ACTIVE || agent.Status == repository.USER_STATUS_ACTIVE2 {
				userIds = append(userIds, agent.Id)
			}
		}
	}

	m.EmailAction.SendAllQuotaLike(title, userIds, itinerary.IsTemplate(), itinerary.Code, quoteUrl, itineraryUrl, request.CustomerName, request.CustomerEmail)

	return m.ItineraryQuotaRepository.Like(request.Id)
}

func (m *ItineraryCustomerUrlAction) CustomizeCloneQuote1(request *model.RequestCustomizeQuote1) (error, *model.ResponseCustomizeQuote1) {
	itineraryQuota := m.ItineraryQuotaRepository.GetByGuid(request.Id)
	itineraryId := itineraryQuota.ItineraryId
	CustomerQuote := &model.ItineraryQuota{}
	json.Unmarshal([]byte(itineraryQuota.QuotaDetailsJson), CustomerQuote)

	itinerary := m.ItineraryAction.LoadItineraryByStatus(itineraryId, []int{
		repository.BookingStatusConfirmed,
		repository.BookingStatusItineraryDraft,
		repository.BookingStatusItineraryDraftExpired,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusItineraryDeferred,
		repository.BookingStatusItineraryTemplate,
	})

	cloneRequestOpen, err := m.ItineraryCloneAction.ItineraryCloneStep1Open(&model.RequestItineraryCloneStep1Open{
		ItineraryId: itineraryId,
	})

	if err != nil {
		fmt.Println("Failed to get clone open response", err)
		return err, nil
	}

	AdultGuests := []*model.RoomGuest{}
	ChildGuests := []*model.RoomGuest{}

	booking := From(itinerary.Bookings).OrderByDescending(func(item interface{}) interface{} {
		booking := item.(*repository.Booking)
		_adults := 0
		_children := 0
		for _, room := range booking.BookingDetails.Rooms {
			_adults += room.Adults
			_children += room.Children
		}

		return _adults + _children
	}).First()

	adults := 0
	children := 0
	if booking != nil {
		for _, room := range booking.(*repository.Booking).BookingDetails.Rooms {
			if room.Guests != nil {
				for _, guest := range room.Guests {
					if guest.Type == "CH" {
						ChildGuests = append(ChildGuests, &model.RoomGuest{
							FirstName: guest.FirstName,
							LastName:  guest.LastName,
							Type:      guest.Type,
							Age:       guest.Age,
							Title:     guest.Title,
						})
						children++
					} else {
						AdultGuests = append(AdultGuests, &model.RoomGuest{
							FirstName: guest.FirstName,
							LastName:  guest.LastName,
							Type:      guest.Type,
							Age:       guest.Age,
							Title:     guest.Title,
						})
						adults++
					}
				}
			}
		}
	}

	//attractions
	for _, attraction := range itinerary.AttractionBookings {
		activityDb, _ := model.NewAttractionBookingDbFromBooking(attraction)
		bookingRequest := activityDb.Details.BookingRequest
		attractionAdults := 0
		attractionChildren := 0
		for _, pax := range bookingRequest.Paxes {

			if pax.Type == "" {
				pax.Type = activityDb.Details.GetPaxType(pax.Age)
			}

			if pax.Type == "CHILD" {
				attractionChildren++
			} else {
				attractionAdults++
			}

			if attractionAdults > adults {
				adults++
				AdultGuests = append(AdultGuests, &model.RoomGuest{
					FirstName: pax.Firstname,
					LastName:  pax.Lastname,
					Type:      "AD",
					Age:       pax.Age,
					Title:     "",
				})
			}

			if attractionChildren > children {
				children++
				ChildGuests = append(ChildGuests, &model.RoomGuest{
					FirstName: pax.Firstname,
					LastName:  pax.Lastname,
					Type:      "CH",
					Age:       pax.Age,
					Title:     "",
				})
			}
		}
	}

	//carrentals
	for _, carrental := range itinerary.CarRentalBookings {
		carRentalDb, _ := model.NewCarRentalBookingDbFromBooking(carrental)
		bookingRequest := carRentalDb.Details.BookingRequest
		carRentalAdults := 1

		if carRentalAdults > adults {
			adults++
			AdultGuests = append(AdultGuests, &model.RoomGuest{
				FirstName: bookingRequest.Firstname,
				LastName:  bookingRequest.Lastname,
				Type:      "AD",
				Title:     "",
			})
		}

		if bookingRequest.HasAdditional {
			carRentalAdults++
			if carRentalAdults > adults {
				adults++
				AdultGuests = append(AdultGuests, &model.RoomGuest{
					FirstName: bookingRequest.Firstname2,
					LastName:  bookingRequest.Lastname2,
					Type:      "AD",
					Title:     "",
				})
			}
		}
	}

	newStartDate, _ := time.Parse(utils.LayoutYYYYMMDD, request.FirstCheckIn)
	oldStartDate := itinerary.FirstCheckIn.Time
	diffDate := newStartDate.Sub(oldStartDate)

	for _, transfer := range cloneRequestOpen.Transfers {
		oldpickupTime, _ := time.Parse(utils.LayoutUTC, transfer.PickUptime)
		transfer.PickUptime = oldpickupTime.Add(diffDate).Format(utils.LayoutUTC)
	}
	for _, attraction := range cloneRequestOpen.Attractions {
		oldFromTime, _ := time.Parse(utils.LayoutYYYYMMDD, attraction.From)
		oldToTime, _ := time.Parse(utils.LayoutYYYYMMDD, attraction.To)
		attraction.From = oldFromTime.Add(diffDate).Format(utils.LayoutYYYYMMDD)
		attraction.To = oldToTime.Add(diffDate).Format(utils.LayoutYYYYMMDD)
	}
	for _, carrental := range cloneRequestOpen.CarRentals {
		oldFromTime, _ := time.Parse(utils.LayoutYYYYMMDD, carrental.From)
		oldToTime, _ := time.Parse(utils.LayoutYYYYMMDD, carrental.To)
		carrental.From = oldFromTime.Add(diffDate).Format(utils.LayoutYYYYMMDD)
		carrental.To = oldToTime.Add(diffDate).Format(utils.LayoutYYYYMMDD)
	}

	cloneStep1Confirm, err := m.ItineraryCloneAction.ItineraryCloneSimple(
		itineraryQuota.AgencyId,
		itineraryQuota.UserId,
		&model.RequestItineraryCloneStep1Confirm{
			OldItineraryId: itineraryId,
			FirstCheckIn:   request.FirstCheckIn,
			AdultGuests:    AdultGuests,
			ChildGuests:    ChildGuests,
			Transfers:      cloneRequestOpen.Transfers,
			Attractions:    cloneRequestOpen.Attractions,
		})

	if err != nil {
		fmt.Println("Failed ItineraryCloneStep1Confirm", err)
		return err, nil
	}

	itinerary = m.ItineraryAction.LoadItineraryByStatus(cloneStep1Confirm.ItineraryId, []int{
		repository.BookingStatusConfirmed,
		repository.BookingStatusItineraryDraft,
		repository.BookingStatusItineraryDraftUnavailable,
		repository.BookingStatusItineraryDraftExpired,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusItineraryDeferred,
		repository.BookingStatusItineraryTemplate,
		repository.ItineraryStatusCustomerSelectedDates,
	})

	//check hotels if there is unavailable
	updatedHotel := 0

	for _, booking := range itinerary.Bookings {
		if booking.Status != repository.BookingStatusItineraryCustomerSelectedDates {
			if booking.TopRoomCategoryIndex > 0 {
				hotelDetail := m.ItineraryCloneAction.GenerateHotelDetailWithRecommendationRooms(booking, false)
				recommendedRooms := hotelDetail.RecommendedRooms
				selectedRoomIndexes := m.GetRoomByTopRoomCategoryIndex(recommendedRooms, booking.TopRoomCategoryIndex-1)

				for _, selectedRoomIndex := range selectedRoomIndexes {

					if selectedRoomIndex >= 0 {
						selectedRoom := hotelDetail.Rooms[selectedRoomIndex]

						fmt.Println("selectedRoom 0", selectedRoom)

						if selectedRoom.NonRefundable && !booking.BookingDetails.RoomNRF {
							continue
						}

						if booking.BookingDetails.Breakfast && !selectedRoom.IncludesBreakfast {
							continue
						}

						fmt.Println("selectedRoom 1", selectedRoom)

						m.UpdateHotelBooking(booking, selectedRoom, hotelDetail)

						m.ItineraryAction.RefreshBooking(booking)

						updatedHotel++

						break
					}
				}
			}
		}
	}

	available := false
	for _, booking := range itinerary.Bookings {
		// if booking.HotelId == 111573 { //just for test
		// 	booking.Status = repository.BookingStatusItineraryDraftUnavailable
		// 	m.BookingRepository.Save(booking)
		// }
		if booking.Status == repository.BookingStatusItineraryCustomerSelectedDates {
			available = true
		}
	}

	if updatedHotel > 0 {
		if available {
			//refresh itinerary
			itinerary.Status = repository.BookingStatusItineraryCustomerSelectedDates
			m.BookingItineraryRepository.Save(itinerary)
		}
		updatedItinerary := m.ItineraryAction.RecalculateItineraryById(itinerary.Id)
		itinerary.TotalChargeAmount = updatedItinerary.TotalChargeAmount
	}

	anotherElements := []*model.AnotherElement{}
	for _, item := range CustomerQuote.AnotherElements {
		oldCheckIn, _ := time.Parse(utils.LayoutYYYYMMDD, item.CheckIn)
		newCheckIn := oldCheckIn.Add(diffDate).Format(utils.LayoutYYYYMMDD)
		anotherElements = append(anotherElements, &model.AnotherElement{
			Title:       item.Title,
			CheckIn:     newCheckIn,
			Description: item.Description,
			Picture:     item.Picture,
			Price:       item.Price,
		})
	}

	for _, item := range CustomerQuote.Flights {
		if item.DateOfArrival != "" {
			oldDate, _ := time.Parse(utils.LayoutYYYYMMDD, item.DateOfArrival)
			item.DateOfArrival = oldDate.Add(diffDate).Format(utils.LayoutYYYYMMDD)
		}
		if item.DateOfFlight != "" {
			oldDate, _ := time.Parse(utils.LayoutYYYYMMDD, item.DateOfFlight)
			item.DateOfFlight = oldDate.Add(diffDate).Format(utils.LayoutYYYYMMDD)
		}
	}
	newTotal := m.GetNewTotalOfQuota(itinerary, CustomerQuote, false)

	cloneRequest := &model.RequestItineraryCustomerUrlStep1Confirm{
		ItineraryId:                  cloneStep1Confirm.ItineraryId,
		UserId:                       itineraryQuota.UserId,
		AgencyId:                     itineraryQuota.AgencyId,
		NewTotal:                     float32(newTotal),
		ShowEachPrice:                CustomerQuote.ShowEachPrice,
		ShowDetail:                   CustomerQuote.ShowDetail,
		ShowCancelPolicy:             CustomerQuote.ShowCancelPolicy,
		ShowTotalPrice:               !CustomerQuote.MutlipleHotelMode,
		ShowAgentNotes:               CustomerQuote.ShowAgentNotes,
		ShowCustomerName:             CustomerQuote.ShowCustomerName,
		ShowAddName:                  CustomerQuote.ShowAddName,
		ShowAddDescription:           CustomerQuote.ShowAddDescription,
		ShowItineraryDate:            true,
		ShowFlightDetail:             CustomerQuote.ShowFlightDetail,
		ShowContentForAnotherElement: CustomerQuote.ShowContentForAnotherElement,
		PackageName:                  CustomerQuote.PackageName,
		PackageDescription:           CustomerQuote.PackageDescription,
		PackageDescription2:          CustomerQuote.PackageDescription2,
		PackageDescription3:          CustomerQuote.PackageDescription3,
		AgentNotes:                   CustomerQuote.AgentNotes,
		HoldBooking:                  CustomerQuote.HoldBooking,
		AgencyLogo:                   CustomerQuote.AgencyLogo,
		Flights:                      CustomerQuote.Flights,
		MarginPercentage:             CustomerQuote.MarginPercentage,
		ShowMap:                      CustomerQuote.ShowMap,
		ShowTemplateCustomize:        false,
		ShowIncludeIntro:             CustomerQuote.ShowIncludeIntro,
		ShowIncludeTerms:             CustomerQuote.ShowIncludeTerms,
		IncludeIntro:                 CustomerQuote.IncludeIntro,
		IncludeTerms:                 CustomerQuote.IncludeTerms,
		ShowItineraryDateMode:        1,
		TemplateDateOption:           CustomerQuote.TemplateDateOption,
		TemplateStartDate:            CustomerQuote.TemplateStartDate,
		TemplateEndDate:              CustomerQuote.TemplateEndDate,
		TemplateDates:                CustomerQuote.TemplateDates,
		MutlipleHotelMode:            CustomerQuote.MutlipleHotelMode,

		AnotherElements: anotherElements,
	}

	// cloneRequestStr, _ := json.Marshal(cloneRequest)
	// fmt.Println("cloneRequest", string(cloneRequestStr))

	confirmResponse, err := m.CustomerQuoteStep1Confirm(cloneRequest)

	if err != nil {
		fmt.Println("Failed ItineraryCloneStep1Confirm", err)
		return err, nil
	}

	for _, booking := range itinerary.TransferBookings {
		if booking.Status != repository.BookingStatusItineraryCustomerSelectedDates {
			available = false
		}
	}
	for _, booking := range itinerary.AttractionBookings {
		if booking.Status != repository.BookingStatusItineraryCustomerSelectedDates {
			available = false
		}
	}
	for _, booking := range itinerary.CarRentalBookings {
		if booking.Status != repository.BookingStatusItineraryCustomerSelectedDates {
			available = false
		}
	}

	return nil, &model.ResponseCustomizeQuote1{
		Id:             confirmResponse.Id,
		Guid:           confirmResponse.Guid,
		Adults:         len(AdultGuests),
		Children:       len(ChildGuests),
		Available:      available,
		UseAlternative: updatedHotel,
	}
}

func (m *ItineraryCustomerUrlAction) CustomizeCloneQuote2(request *model.RequestCustomizeQuote2) (error, *model.ResponseCustomizeQuote2) {
	itineraryQuota := m.ItineraryQuotaRepository.GetByGuid(request.Id)
	itineraryId := itineraryQuota.ItineraryId
	CustomerQuote := &model.ItineraryQuota{}
	json.Unmarshal([]byte(itineraryQuota.QuotaDetailsJson), CustomerQuote)
	itinerary := m.ItineraryAction.LoadItineraryByStatus(itineraryId, []int{
		repository.BookingStatusConfirmed,
		repository.BookingStatusItineraryDraft,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusItineraryDeferred,
		repository.BookingStatusItineraryTemplate,
		repository.ItineraryStatusCustomerSelectedDates,
	})

	//just need to update customer detail in itinerary and quota
	//1) update customer details in itinerary
	firstName := request.Guests[0].FirstName
	lastName := request.Guests[0].LastName
	email := request.Guests[0].Email
	mobileNumber := request.Guests[0].MobileNumber

	m.ItineraryCloneAction.UpdateItineraryHotelCustomerDetail(itinerary, request, repository.ItineraryStatusCustomerSubmitedSelection)
	m.ItineraryCloneAction.UpdateItineraryTransferCustomerDetail(itinerary, request, repository.ItineraryStatusCustomerSubmitedSelection)
	m.ItineraryCloneAction.UpdateItineraryAttractionCustomerDetail(itinerary, request, repository.ItineraryStatusCustomerSubmitedSelection)
	m.ItineraryCloneAction.UpdateItineraryCarRentalCustomerDetail(itinerary, request, repository.ItineraryStatusCustomerSubmitedSelection)

	if request.IsMultiHotelMode {
		destinationCity := ""
		itinerary = m.ItineraryAction.GetItineraryForQuote(itineraryId)
		itinerary = m.ItineraryAction.RecalculateItinerary(itinerary)

		//update custom quota
		newHotels := []*model.HotelInfoForCustomer{}
		hotels := CustomerQuote.Hotels
		multipleBookingDates := request.MultipleBookingDates
		selectedBookings := request.SelectedBookings
		for _, hotel := range hotels {
			checkIn := hotel.CheckIn
			isMultiBooking := false
			for _, bookingDate := range multipleBookingDates {
				if bookingDate == checkIn {
					isMultiBooking = true
					break
				}
			}

			if isMultiBooking {
				//check if current booking id is in selected bookings
				bSelected := false
				for _, bookingId := range selectedBookings {
					if hotel.BookingId == bookingId {
						bSelected = true
						break
					}
				}

				if !bSelected {
					//delete booking from this quota
					continue
				}
			}

			newHotels = append(newHotels, hotel)
		}

		CustomerQuote.Hotels = newHotels
		total := m.GetNewTotalOfQuota(itinerary, CustomerQuote, true)

		CustomerQuote.Total = fmt.Sprintf("%.2f", total)
		CustomerQuote.ShowTotalPrice = true

		//change package descriptions
		hotelBookingNames := []string{}
		attractionBookingNames := []string{}
		carrentalBookingNames := []string{}
		var multiTourBookings = []string{}
		var multiTourSummary string = ""

		for _, hotel := range itinerary.Bookings {
			nightStr := "Nights"
			if hotel.Nights == 1 {
				nightStr = "Night"
			}
			hotelBookingNames = append(hotelBookingNames, fmt.Sprintf("%d %s at %.0f Star %s", hotel.Nights, nightStr, hotel.Hotel.StarRating, hotel.Hotel.Name))
			if destinationCity == "" {
				destinationCity = hotel.Hotel.City
			}
		}
		for _, booking := range itinerary.AttractionBookings {
			attractionBookingNames = append(attractionBookingNames, booking.BookingDetails.HotelName)
		}
		for _, booking := range itinerary.CarRentalBookings {
			carrentalBookingNames = append(carrentalBookingNames, booking.BookingDetails.HotelName)
		}
		if len(itinerary.MultiTourBookings) > 0 {
			multitour, err := model.NewMultiTourBookingDbFromBooking(itinerary.MultiTourBookings[0])
			if err == nil && multitour != nil && multitour.Details != nil && multitour.Details.ActivityDetail != nil {
				multiTourSummary = multitour.Details.ActivityDetail.Description
			}
		}
		descriptions := []string{}
		if len(hotelBookingNames) > 0 {
			descriptions = append(descriptions, strings.Join(hotelBookingNames, " & "))
		}
		if len(attractionBookingNames) > 0 {
			descriptions = append(descriptions, fmt.Sprintf("Includes %s", strings.Join(attractionBookingNames, " & ")))
		}
		if len(carrentalBookingNames) > 0 {
			descriptions = append(descriptions, fmt.Sprintf("Includes %s", strings.Join(carrentalBookingNames, " & ")))
		}
		if len(multiTourBookings) > 0 {
			// descriptions = append(descriptions, "Includes "+strings.Join(multiTourBookings, " OR "))
			regex, _ := regexp.Compile("<p>|</p>|¤")
			filtered := strings.Split(regex.ReplaceAllString(multiTourSummary, ""), "\n")

			for _, o := range filtered {
				if strings.Contains(o, "<strong>") && !strings.Contains(o, "TOUR HIGHLIGHT") {
					startIdx := strings.Index(o, "<strong>") + 8
					endIdx := strings.Index(o[startIdx-8:], ":")
					descriptions = append(descriptions, strings.TrimSpace(o[startIdx:endIdx]))
				}
			}
		}

		if len(itinerary.TransferBookings) > 0 {
			descriptions = append(descriptions, "Includes Transfers")
		}
		descriptions = append(descriptions, fmt.Sprintf("Enjoy Wonderful %s", destinationCity))
		descriptions = append(descriptions, "Great Value")

		CustomerQuote.PackageDescription = descriptions[0]
		CustomerQuote.PackageDescription2 = descriptions[1]
		CustomerQuote.PackageDescription3 = descriptions[2]
	}

	itinerary.Code = fmt.Sprintf("%s%d",
		strings.ToUpper(firstName[0:1])+strings.ToUpper(lastName[0:1]),
		itinerary.Id)

	itinerary.Name = fmt.Sprintf("%s %s", firstName, lastName)
	itinerary.Status = repository.ItineraryStatusCustomerSubmitedSelection
	m.BookingItineraryRepository.Save(itinerary)

	allBookings := m.BookingRepository.ListAllByItineraryId(itinerary.Id, m.ItineraryAction.LoadItineraryStatuses())
	for _, booking := range allBookings {
		booking.BookingGroupCode = itinerary.Code
		m.BookingRepository.Save(booking)
	}

	//update customer name with itinerary customer name
	CustomerQuote.ShowCustomerName = true
	CustomerQuote.CustomerName = itinerary.Name
	CustomerQuote.CustomerFirstName = firstName
	CustomerQuote.CustomerLastName = lastName
	CustomerQuote.CustomerEmail = email
	CustomerQuote.CustomerMobileNumber = mobileNumber
	customerQuoteStr, _ := json.Marshal(CustomerQuote)
	itineraryQuota.QuotaDetailsJson = string(customerQuoteStr)
	itineraryQuota.CustomizeStep = 2
	m.ItineraryQuotaRepository.Save(itineraryQuota)

	leadAgents := m.UserRepository.ListByAgencyIdAndRole(itinerary.AgencyId, []string{repository.ROLE_ADMIN, repository.ROLE_AGENT_ADMIN})

	holdable := false
	if CustomerQuote.HoldBooking {
		holdable = true
		if itinerary.Status == repository.ItineraryStatusCustomerSubmitedSelection { //|| itinerary.Status == repository.ItineraryStatusCreated {
			itinerary = m.ItineraryAction.LoadItinerary(itineraryId)
			for _, booking := range itinerary.Bookings {
				if booking.Status != repository.BookingStatusItineraryDraft && booking.Status != repository.BookingStatusItineraryCustomerSubmitedSelection {
					holdable = false
				}
			}
			for _, booking := range itinerary.AttractionBookings {
				if booking.Status != repository.BookingStatusItineraryDraft && booking.Status != repository.BookingStatusItineraryCustomerSubmitedSelection {
					holdable = false
				}
			}
			for _, booking := range itinerary.CarRentalBookings {
				if booking.Status != repository.BookingStatusItineraryDraft && booking.Status != repository.BookingStatusItineraryCustomerSubmitedSelection {
					holdable = false
				}
			}
			for _, booking := range itinerary.TransferBookings {
				if booking.Status != repository.BookingStatusItineraryDraft && booking.Status != repository.BookingStatusItineraryCustomerSubmitedSelection {
					holdable = false
				}
			}
		}

		if holdable {
			// addditional logic for hold
			// 1) Check if an itinerary that is Liked has a date and a Customer Name (not a Template)
			// 2) Check if the itinerary is made up of individual bookings that can ALL be held
			// 3) If it is, Hold the items in
			// 4) Change the email communication to the agent so that they know the result of our attempting to Hold - is it all held in at the original price, is some of it held in, what was the reason that some parts didn't hold (availability, or price change, or unknown)
			// 5) Experience for end customer should not change at this stage (so the Website UI doesn't change)
			// 6) We should initially look to apply this just to Customisable Quotes

			//try to hold
			confirmationRequest := &repository.ItineraryRequest{
				AgencyId:       itineraryQuota.AgencyId,
				UserId:         itineraryQuota.UserId,
				ItineraryId:    itinerary.Id,
				CreateHold:     true,
				IsCustomerHold: true,
			}
			m.ItineraryAction.HoldItinerary(confirmationRequest)
			itinerary = m.ItineraryAction.LoadItinerary(itineraryId)

			if itinerary.Status == repository.ItineraryStatusHold {
				m.EmailAction.SendQuotaCustomizeHoldSuccess(itinerary.UserId, CustomerQuote.CustomerName, CustomerQuote.CustomerEmail, CustomerQuote.CustomerMobileNumber, request.Id, itinerary, CustomerQuote)
			} else {
				bookingStatusList := []string{}

				for _, booking := range itinerary.Bookings {
					if booking.Status == repository.BookingStatusItineraryHold {
						bookingStatusList = append(bookingStatusList, fmt.Sprintf("<Booking ID %d> - Booking Held", booking.BookingId))
					} else {
						bookingStatusList = append(bookingStatusList, fmt.Sprintf("<Booking ID %d> - Booking Not Held - we are still in the process of confirming this with the supplier", booking.BookingId))
					}
				}

				for _, booking := range itinerary.TransferBookings {
					if booking.Status == repository.BookingStatusItineraryHold {
						bookingStatusList = append(bookingStatusList, fmt.Sprintf("<Booking ID %d> - Booking Held", booking.Id))
					} else {
						bookingStatusList = append(bookingStatusList, fmt.Sprintf("<Booking ID %d> - Booking Not Held - we are still in the process of confirming this with the supplier", booking.Id))
					}
				}

				for _, booking := range itinerary.AttractionBookings {
					if booking.Status == repository.BookingStatusItineraryHold {
						bookingStatusList = append(bookingStatusList, fmt.Sprintf("<Booking ID %d> - Booking Held", booking.BookingId))
					} else {
						bookingStatusList = append(bookingStatusList, fmt.Sprintf("<Booking ID %d> - Booking Not Held - we are still in the process of confirming this with the supplier", booking.BookingId))
					}
				}

				for _, booking := range itinerary.CarRentalBookings {
					if booking.Status == repository.BookingStatusItineraryHold {
						bookingStatusList = append(bookingStatusList, fmt.Sprintf("<Booking ID %d> - Booking Held", booking.BookingId))
					} else {
						bookingStatusList = append(bookingStatusList, fmt.Sprintf("<Booking ID %d> - Booking Not Held - we are still in the process of confirming this with the supplier", booking.BookingId))
					}
				}

				m.EmailAction.SendQuotaCustomizeHoldFailure(itinerary.UserId, CustomerQuote.CustomerName, CustomerQuote.CustomerEmail, CustomerQuote.CustomerMobileNumber, request.Id, itinerary, CustomerQuote, bookingStatusList)
			}
		}
	}
	if !holdable {
		fmt.Println("send email", leadAgents[0].Id, firstName, lastName, itinerary.Code, itinerary.Name, itinerary.FirstCheckInString)
		m.EmailAction.SendQuotaCustomize(itinerary.UserId, firstName, lastName, email, mobileNumber, request.Id, itinerary, CustomerQuote)
	}

	return nil, &model.ResponseCustomizeQuote2{
		Id:           itineraryQuota.Id,
		Guid:         itineraryQuota.QuotaGuid,
		CustomerName: itinerary.Name,
	}
}

func (m *ItineraryCustomerUrlAction) GetNewTotalOfQuota(itinerary *repository.Itinerary, CustomerQuote *model.ItineraryQuota, includeAddtional bool) float32 {
	var otaTotal float32 = 0
	var netTotal float32 = 0
	for _, booking := range itinerary.Bookings {
		// if booking.Status == repository.BookingStatusItineraryDraftUnavailable {
		// 	continue
		// }

		if booking.ProviderId == 18 {
			otaTotal += booking.Total
		} else {
			if booking.CommissionPayout == 0 {
				netTotal += booking.Total
			}
		}
	}

	for _, booking := range itinerary.TransferBookings {
		if booking.Status == repository.BookingStatusItineraryDraftUnavailable {
			continue
		}

		if booking.CommissionPayout == 0 {
			netTotal += booking.TotalPrice
		}
	}

	for _, booking := range itinerary.AttractionBookings {
		if booking.Status == repository.BookingStatusItineraryDraftUnavailable {
			continue
		}

		if booking.CommissionPayout == 0 {
			netTotal += booking.Total
		}
	}

	for _, booking := range itinerary.CarRentalBookings {
		if booking.Status == repository.BookingStatusItineraryDraftUnavailable {
			continue
		}

		if booking.CommissionPayout == 0 {
			netTotal += booking.Total
		}
	}

	newTotal := itinerary.TotalChargeAmount

	if CustomerQuote.MarginPercentage > 0 && netTotal > 0 {
		// if otaTotal == 0 {
		// 	newTotal = itinerary.TotalChargeAmount * 100.0 / (100.0 - CustomerQuote.MarginPercentage)
		// } else {
		// 	newTotal = (itinerary.TotalChargeAmount-otaTotal)*100.0/(100.0-CustomerQuote.MarginPercentage) + otaTotal
		// }

		newTotal = netTotal*100.0/(100.0-CustomerQuote.MarginPercentage) + (itinerary.TotalChargeAmount - netTotal)
	}

	fmt.Println("GetNewTotalOfQuota newTotal", newTotal, itinerary.TotalChargeAmount, CustomerQuote.MarginPercentage)

	if includeAddtional {
		for _, item := range CustomerQuote.AnotherElements {
			newTotal += item.Price
		}

		for _, item := range CustomerQuote.Flights {
			newTotal += item.Price
		}
	}

	return newTotal
}
func (m *ItineraryCustomerUrlAction) GetRoomByTopRoomCategoryIndex(rooms *model.RecommendedRooms, topCategoryIndex int) []int {
	if topCategoryIndex == 1 && rooms.ExclusiveIndex >= 0 {
		return []int{rooms.ExclusiveIndex}
	}
	if topCategoryIndex == 2 && rooms.CheapestRateIndex >= 0 {
		return rooms.CheapestRoomIndexes
	}
	if topCategoryIndex == 3 && rooms.CheapestRefundableIndex >= 0 {
		return []int{rooms.CheapestRefundableIndex}
	}
	if topCategoryIndex == 4 && rooms.CheapestRateBreakfastIndex >= 0 {
		return []int{rooms.CheapestRateBreakfastIndex}
	}
	if topCategoryIndex == 5 && rooms.CheapestRefundableWithBreakfastIndex >= 0 {
		return []int{rooms.CheapestRefundableWithBreakfastIndex}
	}
	if topCategoryIndex == 6 && rooms.CheapestIncludeSuitIndex >= 0 {
		return []int{rooms.CheapestIncludeSuitIndex}
	}
	if topCategoryIndex == 7 && rooms.CheapestRefundableIncludeSuitIndex >= 0 {
		return []int{rooms.CheapestRefundableIncludeSuitIndex}
	}
	if topCategoryIndex == 8 && rooms.CheapestRateBreakfastIncludeSuitIndex >= 0 {
		return []int{rooms.CheapestRateBreakfastIncludeSuitIndex}
	}
	if topCategoryIndex == 9 && rooms.CheapestRefundableWithBreakfastIncludeSuitIndex >= 0 {
		return []int{rooms.CheapestRefundableWithBreakfastIncludeSuitIndex}
	}
	if topCategoryIndex == 10 && rooms.CheapestIncludeDeluxeIndex >= 0 {
		return []int{rooms.CheapestIncludeDeluxeIndex}
	}
	if topCategoryIndex == 11 && rooms.CheapestRefundableIncludeDeluxeIndex >= 0 {
		return []int{rooms.CheapestRefundableIncludeDeluxeIndex}
	}
	if topCategoryIndex == 12 && rooms.CheapestRateBreakfastIncludeDeluxeIndex >= 0 {
		return []int{rooms.CheapestRateBreakfastIncludeDeluxeIndex}
	}
	if topCategoryIndex == 13 && rooms.CheapestRefundableWithBreakfastIncludeDeluxeIndex >= 0 {
		return []int{rooms.CheapestRefundableWithBreakfastIncludeDeluxeIndex}
	}
	if topCategoryIndex == 14 && rooms.CheapestIncludeFamilyIndex >= 0 {
		return []int{rooms.CheapestIncludeFamilyIndex}
	}
	if topCategoryIndex == 15 && rooms.CheapestRefundableIncludeFamilyIndex >= 0 {
		return []int{rooms.CheapestRefundableIncludeFamilyIndex}
	}
	if topCategoryIndex == 16 && rooms.CheapestRateBreakfastIncludeFamilyIndex >= 0 {
		return []int{rooms.CheapestRateBreakfastIncludeFamilyIndex}
	}
	if topCategoryIndex == 17 && rooms.CheapestRefundableWithBreakfastIncludeFamilyIndex >= 0 {
		return []int{rooms.CheapestRefundableWithBreakfastIncludeFamilyIndex}
	}
	if topCategoryIndex == 18 && rooms.CheapestIncludeSuperiorIndex >= 0 {
		return []int{rooms.CheapestIncludeSuperiorIndex}
	}
	if topCategoryIndex == 19 && rooms.CheapestRefundableIncludeSuperiorIndex >= 0 {
		return []int{rooms.CheapestRefundableIncludeSuperiorIndex}
	}
	if topCategoryIndex == 20 && rooms.CheapestRateBreakfastIncludeSuperiorIndex >= 0 {
		return []int{rooms.CheapestRateBreakfastIncludeSuperiorIndex}
	}
	if topCategoryIndex == 21 && rooms.CheapestRefundableWithBreakfastIncludeSuperiorIndex >= 0 {
		return []int{rooms.CheapestRefundableWithBreakfastIncludeSuperiorIndex}
	}

	return []int{-1}
}

func (m *ItineraryCustomerUrlAction) UpdateHotelBooking(booking *repository.Booking, room *model.HotelRoom, hotelDetial *model.HotelDetailResponse) {
	// hbeHotel := hbeResponse.Hotels[0]
	// hbeRoomType := hbeHotel.RoomTypes[0]

	booking.Status = repository.BookingStatusItineraryCustomerSelectedDates

	booking.ProviderId = room.Provider
	booking.RoomType = room.Description

	booking.BookingDetails.Breakfast = room.IncludesBreakfast
	booking.BookingDetails.CancelPolicies = room.CancellationPolicy
	booking.BookingDetails.FreeCancellation = room.FreeCancellation
	//booking.BookingDetails.DetailedCancellationPolicy = room.DetailedCancellationPolicy   to be added to room
	booking.BookingDetails.CancellationDeadline = room.DeferPaymentDate
	booking.BookingDetails.HotelNotes = hotelDetial.HotelNotes

	booking.BookingDetails.RoomId = room.Id
	booking.BookingDetails.RoomRateCode = room.RateCode
	booking.BookingDetails.RoomPromo = room.Promo

	if room.BedTypes != nil {

		booking.BookingDetails.AvailableBedTypes = []*repository.BedType{}
		for _, bedType := range room.BedTypes {

			booking.BookingDetails.AvailableBedTypes = append(booking.BookingDetails.AvailableBedTypes, &repository.BedType{
				Id:          bedType.Id,
				Description: bedType.Description,
			})
		}
	}

	booking.BookingDetails.RoomNRF = room.NonRefundable

	for _, roomItem := range booking.BookingDetails.Rooms {
		roomItem.BoardType = room.BoardType
		roomItem.BedTypeId2 = ""
		roomItem.BedTypeId2Description = ""

		if booking.BookingDetails.AvailableBedTypes != nil {
			for _, bedType := range booking.BookingDetails.AvailableBedTypes {

				if strings.ToLower(roomItem.BedTypeId2Description) == strings.ToLower(bedType.Description) {
					roomItem.BedTypeId2 = bedType.Id
					break
				}
			}

			if len(booking.BookingDetails.AvailableBedTypes) > 0 && roomItem.BedTypeId2 == "" {
				roomItem.BedTypeId2 = booking.BookingDetails.AvailableBedTypes[0].Id
				roomItem.BedTypeId2Description = booking.BookingDetails.AvailableBedTypes[0].Description
			}
		}
	}

	netRate := room.Total + utils.ConvertStringToFloat32(room.SurchargeTotal)
	grossProfitOnline := room.GrossProfitOnline

	marginOutput := m.MarginAction.CalculateMargins(&margin.MarginInput{
		ProfileId:          booking.ProfileId,
		ProviderId:         booking.ProviderId,
		AffiliateProfileId: booking.AffiliateProfileId,
		AgencyId:           booking.AgencyId,
		UserId:             booking.UserId,
		StrategyGroupId:    booking.StrategyGroupId,
		ProviderCost:       netRate,
		GrossProfitOnline:  grossProfitOnline,
	})

	booking.ProviderTotal = netRate
	booking.Total = marginOutput.SellRate
	booking.Commission = marginOutput.Commission
	booking.CommissionPayout = marginOutput.CommissionPayout
	booking.CommissionRr = marginOutput.CommissionCompany

	m.PopulateFeeAndTaxes(room, booking.BookingDetails)

	m.BookingRepository.Save(booking)
}

func (m *ItineraryCustomerUrlAction) PopulateFeeAndTaxes(hbeRoomType *model.HotelRoom, bookingDetails *repository.BookingDetails) {

	bookingDetails.Surcharges = []*repository.BookingSurcharge{}
	bookingDetails.HotelFees = []*repository.BookingSurcharge{}

	for _, surcharge := range hbeRoomType.Surcharges {

		item := &repository.BookingSurcharge{
			Name:   surcharge.Description,
			Type:   surcharge.Type,
			Amount: surcharge.Amount,
		}

		//bookingDetails.Surcharges = append(bookingDetails.Surcharges, item)
		bookingDetails.HotelFees = append(bookingDetails.HotelFees, item)
	}

	for _, tax := range hbeRoomType.HotelFees {

		item := &repository.BookingSurcharge{
			Name:   tax.Description,
			Type:   tax.Type,
			Amount: tax.Amount,
		}

		//bookingDetails.HotelFees = append(bookingDetails.HotelFees, item)
		bookingDetails.Surcharges = append(bookingDetails.Surcharges, item)
	}

}

func (m *ItineraryCustomerUrlAction) CustomizeCloneQuoteErrorReport(request *model.RequestCustomizeQuoteErrorReport) (error, *model.ResponseCustomizeQuoteErrorReport) {
	itineraryQuota := m.ItineraryQuotaRepository.GetByGuid(request.Id)

	m.EmailAction.SendQuotaCustomizeFail(itineraryQuota.ItineraryId, request)

	return nil, &model.ResponseCustomizeQuoteErrorReport{
		Success: true,
	}
}

func (m *ItineraryCustomerUrlAction) GetCustomerQuote(guid string) (*model.ResponseItineraryCustomerQuota, error) {
	itineraryQuota := m.ItineraryQuotaRepository.GetByGuid(guid)

	//incrase customer views
	itineraryQuota.CustomerViews++
	m.ItineraryQuotaRepository.UpdateViewCount(itineraryQuota.Id, itineraryQuota.CustomerViews)

	result := &model.ResponseItineraryCustomerQuota{
		CustomerQuote: &model.ItineraryQuota{},
	}

	json.Unmarshal([]byte(itineraryQuota.QuotaDetailsJson), result.CustomerQuote)
	itinerary := m.BookingItineraryRepository.Get(result.CustomerQuote.ItineraryId)
	result.ItineraryStatus = itinerary.Status
	if result.CustomerQuote.AgencyLogo != "" {
		result.AgencyLogo = result.CustomerQuote.AgencyLogo
	} else {
		agencySetting := m.AgencyRepository.GetSettings(itinerary.AgencyId)

		if agencySetting.AgencyLogo != nil {
			result.AgencyLogo = agencySetting.AgencyLogo.Url
		}
	}
	result.CustomerLikes = itineraryQuota.CustomerLikes
	result.CustomerViews = itineraryQuota.CustomerViews
	result.CustomizeStep = itineraryQuota.CustomizeStep
	agency := m.AgencyRepository.Get(itineraryQuota.AgencyId)
	result.AgencyName = agency.Name

	if result.CustomerQuote.ProfileCurrency == "" {
		result.CustomerQuote.ProfileCurrency = repository.GetProfileCurrencyCode(agency.ProfileId)
	}

	result.CustomerQuote.ProfileCurrencySign = utils.GetCurrencySignFromCurrencyCode(result.CustomerQuote.ProfileCurrency)

	//additional hotel description
	for _, hotel := range result.CustomerQuote.Hotels {
		booking := m.BookingRepository.Get(hotel.BookingId)

		if booking == nil {
			continue
		}

		description := m.HotelProviderContentAction.GetHotelDescription(booking.HotelId)
		if description != nil {
			hotel.AdditionalDescription = description.PropertyDescription
		}
		hotel.BreakfastDescription = booking.GetBreakfastDescription()
		// if booking.ProviderId != 18 {
		// 	hotel.Total = hotel.Total * 100 / (100 - result.CustomerQuote.MarginPercentage)
		// }
	}

	return result, nil
}

func (m *ItineraryCustomerUrlAction) GetCustomerQuoteById(id int) (*model.ResponseItineraryCustomerQuota, error) {
	itineraryQuota := m.ItineraryQuotaRepository.Get(id)

	//incrase customer views
	itineraryQuota.CustomerViews++
	m.ItineraryQuotaRepository.UpdateViewCount(itineraryQuota.Id, itineraryQuota.CustomerViews)

	result := &model.ResponseItineraryCustomerQuota{
		CustomerQuote: &model.ItineraryQuota{},
	}

	json.Unmarshal([]byte(itineraryQuota.QuotaDetailsJson), result.CustomerQuote)
	if result.CustomerQuote.AgencyLogo != "" {
		result.AgencyLogo = result.CustomerQuote.AgencyLogo
	} else {
		itinerary := m.BookingItineraryRepository.Get(result.CustomerQuote.ItineraryId)
		agencySetting := m.AgencyRepository.GetSettings(itinerary.AgencyId)

		if agencySetting.AgencyLogo != nil {
			result.AgencyLogo = agencySetting.AgencyLogo.Url
		}
	}
	result.CustomerLikes = itineraryQuota.CustomerLikes
	result.CustomerViews = itineraryQuota.CustomerViews
	agency := m.AgencyRepository.Get(itineraryQuota.AgencyId)
	result.AgencyName = agency.Name

	if result.CustomerQuote.ProfileCurrency == "" {
		result.CustomerQuote.ProfileCurrency = repository.GetProfileCurrencyCode(agency.ProfileId)
	}

	result.CustomerQuote.ProfileCurrencySign = utils.GetCurrencySignFromCurrencyCode(result.CustomerQuote.ProfileCurrency)

	return result, nil
}

func (m *ItineraryCustomerUrlAction) ItineraryVoucherFromQuote(id int) *model.Coupon {
	itineraryQuota := m.ItineraryQuotaRepository.Get(id)

	result := &model.ResponseItineraryCustomerQuota{
		CustomerQuote: &model.ItineraryQuota{},
	}

	json.Unmarshal([]byte(itineraryQuota.QuotaDetailsJson), result.CustomerQuote)

	if result.CustomerQuote.AgencyLogo != "" {
		result.AgencyLogo = result.CustomerQuote.AgencyLogo
	} else {
		itinerary := m.BookingItineraryRepository.Get(result.CustomerQuote.ItineraryId)
		agencySetting := m.AgencyRepository.GetSettings(itinerary.AgencyId)

		if agencySetting.AgencyLogo != nil {
			result.AgencyLogo = agencySetting.AgencyLogo.Url
		}
	}

	couponAttachments := []*utils.EmailAttachment{}

	coupon := m.GenerateItineraryCouponPdfFromQuote(result)

	if coupon != nil {
		couponAttachments = append(couponAttachments,
			&utils.EmailAttachment{
				Type:      "application/pdf",
				Name:      fmt.Sprintf("Voucher%d.pdf", result.CustomerQuote.ItineraryId),
				ContentId: "Itinerary Voucher",
				Payload:   coupon.Body,
			},
		)
	}
	return coupon
}

func (m *ItineraryCustomerUrlAction) GenerateItineraryGenerateItineraryQuota(itinerary *model.Itinerary, request *model.RequestItineraryCustomerUrlStep1Confirm, firstCheckIn string) *model.ItineraryQuota {
	data := &model.ItineraryQuota{
		Hotels:      []*model.HotelInfoForCustomer{},
		Transfers:   []*model.TransferInfoForCustomer{},
		Attractions: []*model.AttractionInfoForCustomer{},
		CarRentals:  []*model.CarRentalInfoForCustomer{},
	}
	lastCheckOut := ""
	adultsCount := 0
	childrenCount := 0
	if len(itinerary.AllBookings) > 0 {
		fmt.Println("itinerary.AllBookings length", len(itinerary.AllBookings))

		var firstBooking *model.CustomBooking = nil
		var hotelImage string = ""
		var hotelId int = 0
		for _, booking := range itinerary.AllBookings {
			bookingProductType := booking.BookingData.(repository.IProductType)

			if bookingProductType.GetProductType() == repository.ProductTypeIdHotel {
				if firstBooking == nil {
					firstBooking = booking
				}
				hb := booking.BookingData.(*repository.Booking)
				dataB := &model.HotelInfoForCustomer{}
				dataB.Total = hb.Total
				totalWithMargin := hb.Total
				if hb.ProviderId != 18 && hb.CommissionPayout == 0 {
					totalWithMargin = hb.Total * 100.0 / (100.0 - request.MarginPercentage)
				}
				dataB.TotalWithMargine = totalWithMargin

				dataB.ProfileCurrency = hb.ProfileCurrency
				dataB.CheckIn = hb.CheckIn.Format("2006-01-02")
				dataB.CheckOut = hb.CheckOut.Format("2006-01-02")
				dataB.CheckInDisplay = hb.CheckInDisplay
				dataB.CheckOutDisplay = hb.CheckOutDisplay
				dataB.RoomType = hb.RoomType
				if hotelId == 0 {
					hotelId = hb.HotelId
				}

				roomRateCode := ""

				if hb.BookingDetails != nil {

					roomRateCode = hb.BookingDetails.RoomRateCode

					dataB.NoRooms = len(hb.BookingDetails.Rooms)
					adults := 0
					children := 0

					if len(hb.BookingDetails.Rooms) > 0 {
						dataB.BoardType = hb.BookingDetails.Rooms[0].BoardType
						adults += hb.BookingDetails.Rooms[0].Adults
						children += hb.BookingDetails.Rooms[0].Children
					}
					dataB.Adults = adults
					dataB.Children = children

					if adults > adultsCount {
						adultsCount = adults
					}
					if children > childrenCount {
						childrenCount = children
					}

					dataB.RoomNRF = hb.BookingDetails.RoomNRF
					dataB.Breakfast = hb.BookingDetails.Breakfast
					dataB.HotelNotes = hb.BookingDetails.HotelNotes
					dataB.HotelAddress = hb.BookingDetails.HotelAddress
					dataB.CancelPolicies = hb.BookingDetails.CancelPolicies

					dataB.Rooms = []*model.SimpleRoomInfo{}
					for _, room := range hb.BookingDetails.Rooms {
						guests := []*model.RoomGuest{}
						for _, guest := range room.Guests {
							guests = append(guests, &model.RoomGuest{
								FirstName: guest.FirstName,
								LastName:  guest.LastName,
								Title:     guest.Title,
							})
						}
						dataB.Rooms = append(dataB.Rooms, &model.SimpleRoomInfo{
							Adults:    room.Adults,
							Children:  room.Children,
							BoardType: room.BoardType,
							Guests:    guests,
						})
					}
				}

				if hb.Hotel != nil {
					if hotelImage == "" {
						hotelImage = hb.Hotel.HotelImages[0].ImageUrl
					}

					hotel := m.HotelProviderContentAction.GetFullInfo(hb.HotelId)
					dataB.HotelName = hb.Hotel.Name
					dataB.City = hb.Hotel.City
					dataB.Country = hb.Hotel.Country
					dataB.Address1 = hb.Hotel.Address1
					dataB.Address2 = hb.Hotel.Address2
					dataB.Lat = hb.Hotel.Lat
					dataB.Lon = hb.Hotel.Lon

					hotelMappings := m.HotelMappingRepository.ListHotelMappingByProviderAndEanHotelId_EnabledOnly(
						utils2.GetProviderIdForMapping(hb.ProviderId), hb.HotelId)
					var hotelProviderRooms *hotelprovidercontent.Rooms = nil
					if len(hotelMappings) > 0 {
						hotelProviderRooms = m.HotelProviderContentAction.GetRooms(
							hb.ProviderId,
							hotelMappings[0].SupplierId)
					}

					if dataB.HotelImageUrl == "" && len(hb.Hotel.HotelImages) > 0 {
						dataB.HotelImageUrl = hb.Hotel.HotelImages[0].ImageUrl
					}

					dataB.HotelImages = []string{}
					if hotelProviderRooms != nil && hotelProviderRooms.Rooms != nil {

						roomCode := m.ExtractRoomCode(hb.ProviderId, roomRateCode)

						for _, room := range hotelProviderRooms.Rooms {

							if room.Code != roomCode {
								continue
							}

							if room.Images != nil && len(room.Images) > 0 {
								for _, image := range room.Images {
									dataB.HotelImages = append(dataB.HotelImages, image.Urls[0].ImageUrl)
								}
							}
						}
					}
					for _, hotelImage := range hotel.HotelImages {
						dataB.HotelImages = append(dataB.HotelImages, hotelImage.ImageUrl)
					}
					dataB.FullAddress = hotel.FullAddressFromContent
				}

				dataB.HotelDescription = booking.HotelDescription
				dataB.ProductTypeId = repository.ProductTypeIdHotel
				dataB.BookingId = hb.BookingId

				data.Hotels = append(data.Hotels, dataB)

				if dataB.CheckOut > lastCheckOut {
					lastCheckOut = dataB.CheckOut
				}
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdTransfer {
				tb := booking.BookingData.(*repository.TransferBooking)
				dataT := &model.TransferInfoForCustomer{
					ProductTypeId: repository.ProductTypeIdTransfer,
				}
				dataT.Total = tb.TotalPrice

				totalWithMargin := tb.TotalPrice
				if tb.CommissionPayout == 0 {
					totalWithMargin = tb.TotalPrice * 100.0 / (100.0 - request.MarginPercentage)
				}
				dataT.TotalWithMargine = totalWithMargin

				dataT.Currency = tb.ProfileCurrency
				dataT.CancelPolicy = tb.CancelPolicy
				details := &model.TransferDetails{}
				json.Unmarshal([]byte(tb.DetailsJson), &details)
				transfer := details.BookingRequest.Request.Transfers[0]
				dataT.ProductImage = utils.GetImageUrlByProductTypeNoBackgroundFromUrl(utils.GetImageUrlByProductType(transfer.ProductType))

				//flightInfo := m.GenerateTransferBookingFlightInfo(tb, details)

				dataT.ProductType = transfer.ProductType
				dataT.FromName = transfer.FromDetails.Name
				dataT.ToName = transfer.ToDetails.Name
				//pickupTime, _ := time.Parse(details.BookingRequest.PickupOneway, "2006-01-02T15:04:05")
				dataT.PickupTime = tb.PickupOneway.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
				dataT.PickupOneway = tb.PickupOneway
				dataT.MaxPax = transfer.MaxPax
				dataT.Luggage = transfer.Luggage
				dataT.Firstname = tb.Firstname
				dataT.Lastname = tb.Lastname
				dataT.Email = tb.Email
				dataT.BookingId = tb.Id

				data.Transfers = append(data.Transfers, dataT)
				if transfer.FromDetails.Flight != nil {

					flightTime, err := time.Parse(utils.LayoutUTC, transfer.FromDetails.Flight.ArrivalDateTime)

					if err == nil {
						dataT.FlightTime = flightTime.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
					}

					dataT.FlightNumber = transfer.FromDetails.Flight.FlightNumber
					dataT.Terminal = transfer.FromDetails.Flight.Terminal
					dataT.OriginAirport = transfer.FromDetails.Flight.OriginAirport
					dataT.DestinationAirport = transfer.FromDetails.Flight.DestinationAirport
				}

				if transfer.ToDetails.Flight != nil {

					//fmt.Printf("qq2->> %s \n", transfer.ToDetails.Flight.DepartureDateTime)

					flightTime, err := time.Parse(utils.LayoutUTC, transfer.ToDetails.Flight.DepartureDateTime)

					if err == nil {
						dataT.FlightTime = flightTime.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
					}

					dataT.FlightNumber = transfer.ToDetails.Flight.FlightNumber
					dataT.Terminal = transfer.ToDetails.Flight.Terminal
					dataT.OriginAirport = transfer.ToDetails.Flight.OriginAirport
					dataT.DestinationAirport = transfer.ToDetails.Flight.DestinationAirport
				}

				if transfer.FromDetails.Cruise != nil {

					cruiseTime, err := time.Parse(utils.LayoutUTC, transfer.FromDetails.Cruise.ArrivalDateTime)

					if err == nil {
						dataT.CruiseTime = cruiseTime.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
					}

					dataT.CruiseLabel = "Arrival Time:"
				}

				if transfer.ToDetails.Cruise != nil {

					//cruiseTime, err := time.Parse(utils.LayoutUTC, transfer.FromDetails.Cruise.DepartureDateTime)
					cruiseTime, err := time.Parse(utils.LayoutUTC, transfer.ToDetails.Cruise.DepartureDateTime)

					if err == nil {
						dataT.CruiseTime = cruiseTime.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
					}

					dataT.CruiseLabel = "Departure Time:"
				}

				if dataT.PickupOneway.Format(utils.LayoutYYYYMMDDHHMMSS) > lastCheckOut {
					lastCheckOut = dataT.PickupOneway.Format(utils.LayoutYYYYMMDD)
				}
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdAttraction {
				if firstBooking == nil {
					firstBooking = booking
				}

				booking := booking.BookingData.(*repository.Booking)

				attraction, err := model.NewAttractionBookingDbFromBooking(booking)

				if err != nil {

					m.Context.Log.LogEvent(utils.EventTypeError,
						fmt.Sprintf("GenerateItineraryCouponPdfForCustomer Error %v", *booking),
						fmt.Sprintf("%s", err),
					)

					continue
				}

				if attraction.Details.ActivityDetail == nil || attraction.Details.ActivityDetail.Modalities == nil {
					fmt.Println("GenerateItineraryCouponPdfForCustomer attraction.Details.ActivityDetail, attraction.Details.ActivityDetail.Modalities NULL", booking.BookingId)
					continue
				}

				imageUrls := attraction.Details.ActivityDetail.Content.Images
				images := []string{}
				for _, imageUrl := range imageUrls {
					image := From(imageUrl.Urls).Where(func(i interface{}) bool {
						sizeType := i.(*model.ActivityImageUrl).SizeType

						return sizeType == "LARGE" || sizeType == "LARGE2"
					}).First()

					images = append(images, image.(*model.ActivityImageUrl).Resource)
				}

				totalWithMargin := booking.Total
				if booking.CommissionPayout == 0 {
					totalWithMargin = booking.Total * 100.0 / (100.0 - request.MarginPercentage)
				}

				dataA := &model.AttractionInfoForCustomer{
					ProductTypeId:    repository.ProductTypeIdAttraction,
					Image:            images[0],
					Images:           images,
					Name:             attraction.Details.ActivityDetail.Name,
					ModalityName:     attraction.Details.ActivityDetail.Modalities[0].Name,
					From:             attraction.Details.BookingRequest.From,
					To:               attraction.Details.BookingRequest.To,
					Summary:          attraction.Details.ActivityDetail.Content.Summary,
					Description:      attraction.Details.ActivityDetail.Content.Description,
					CheckIn:          booking.CheckIn.Format("2006-01-02"),
					CheckOut:         booking.CheckOut.Format("2006-01-02"),
					CheckInDisplay:   booking.CheckInDisplay,
					CheckOutDisplay:  booking.CheckOutDisplay,
					Total:            booking.Total,
					TotalWithMargine: totalWithMargin,
					ProfileCurrency:  booking.ProfileCurrency,
					NonRefundable:    booking.IsNonRefundable(),
					Lat:              attraction.Details.ActivityDetail.Content.Lat,
					Lon:              attraction.Details.ActivityDetail.Content.Lon,
					BookingId:        attraction.Booking.BookingId,
				}
				dataA.Paxes = []*model.PaxInfo{}
				attractionChildren := 0
				attractionAdults := 0
				for _, pax := range attraction.Details.BookingRequest.Paxes {
					if pax.Type == "CHILD" {
						attractionChildren++
					} else {
						attractionAdults++
					}

					dataA.Paxes = append(dataA.Paxes, &model.PaxInfo{
						Firstname: pax.Firstname,
						Lastname:  pax.Lastname,
					})
				}

				if attractionAdults > adultsCount {
					adultsCount = attractionAdults
				}
				if attractionChildren > childrenCount {
					childrenCount = attractionChildren
				}

				data.Attractions = append(data.Attractions, dataA)

				if dataA.CheckOut > lastCheckOut {
					lastCheckOut = dataA.CheckOut
				}
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdCarRental {
				if firstBooking == nil {
					firstBooking = booking
				}

				booking := booking.BookingData.(*repository.Booking)

				carrental, err := model.NewCarRentalBookingDbFromBooking(booking)

				if err != nil {

					m.Context.Log.LogEvent(utils.EventTypeError,
						fmt.Sprintf("GenerateItineraryCouponPdfForCustomer Error %v", *booking),
						fmt.Sprintf("%s", err),
					)

					continue
				}

				if carrental.Details.RateDetail == nil || carrental.Details.RateDetail.RentalRate == nil {
					fmt.Println("GenerateItineraryCouponPdfForCustomer attraction.Details.ActivityDetail, attraction.Details.ActivityDetail.Modalities NULL", booking.BookingId)
					continue
				}

				totalWithMargin := booking.Total
				if booking.CommissionPayout == 0 {
					totalWithMargin = booking.Total * 100.0 / (100.0 - request.MarginPercentage)
				}

				dataA := &model.CarRentalInfoForCustomer{
					ProductTypeId:    repository.ProductTypeIdCarRental,
					Total:            booking.Total,
					TotalWithMargine: totalWithMargin,
					VehicleName:      carrental.Details.GetName(),
					VehicleCode:      carrental.Details.RateDetail.Vehicle.Code,
					PickupTime:       carrental.Details.GetPickupTime(),
					DropoffTime:      carrental.Details.GetDropoffTime(),
					FromLocation:     carrental.Details.GetFromLocation(),
					ToLocation:       carrental.Details.GetToLocation(),
					Image:            carrental.Details.GetVehicleImage(),
					SupplierImage:    carrental.Details.GetSupplierImage(),
					Currency:         carrental.Details.RateDetail.TotalCharge.CurrencyCode,
					Passengers:       carrental.Details.GetPassengers(),
					Doors:            carrental.Details.GetDoors(),
					Bags:             carrental.Details.GetBags(),
					Automatic:        carrental.Details.IsAutomatic(),
					AirCondition:     carrental.Details.IsAirCondition(),
					CheckIn:          booking.CheckIn.Format("2006-01-02"),
					CheckOut:         booking.CheckOut.Format("2006-01-02"),
					CheckInDisplay:   booking.CheckInDisplay,
					CheckOutDisplay:  booking.CheckOutDisplay,
					BookingId:        carrental.Booking.BookingId,
				}

				data.CarRentals = append(data.CarRentals, dataA)
				if dataA.CheckOut > lastCheckOut {
					lastCheckOut = dataA.CheckOut
				}
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdMultiTour {
				if firstBooking == nil {
					firstBooking = booking
				}

				booking := booking.BookingData.(*repository.Booking)

				multitour, err := model.NewMultiTourBookingDbFromBooking(booking)

				if err != nil {

					m.Context.Log.LogEvent(utils.EventTypeError,
						fmt.Sprintf("GenerateItineraryCouponPdfForCustomer Error %v", *booking),
						fmt.Sprintf("%s", err),
					)

					continue
				}

				if multitour.Details.ActivityDetail == nil {
					fmt.Println("GenerateItineraryCouponPdfForCustomer multitour.Details.ActivityDetail NULL", booking.BookingId)
					continue
				}

				totalWithMargin := booking.Total
				if booking.CommissionPayout == 0 {
					totalWithMargin = booking.Total * 100.0 / (100.0 - request.MarginPercentage)
				}

				selectedRates := []string{}
				paxIndex := 0
				for _, activityBooking := range multitour.Details.BookingRequest.CheckoutRequest.ShoppingCart.BookingAnswers.ActivityBookings {
					for _, rate := range multitour.Details.ActivityDetail.Rates {
						if rate.Id == activityBooking.RateId {
							adults := 0
							children := 0
							for pax := paxIndex; pax < paxIndex+len(activityBooking.Passengers); pax++ {
								if multitour.Details.BookingRequest.Paxes[pax].Type == "CHILD" {
									children++
								} else {
									adults++
								}
							}

							paxIndex += len(activityBooking.Passengers)

							passengerText := ""
							if adults == 1 {
								passengerText += fmt.Sprintf(", %d adult", adults)
							} else {
								passengerText += fmt.Sprintf(", %d adults", adults)
							}

							if children > 0 {
								if children == 1 {
									passengerText += fmt.Sprintf(" %d child", children)
								} else {
									passengerText += fmt.Sprintf(" %d children", children)
								}
							}
							selectedRates = append(selectedRates, rate.Title+passengerText)
						}
					}
				}
				selectedRate := strings.Join(selectedRates, ";")

				dataA := &model.MultitourInfoForCustomer{
					ProductTypeId:      repository.ProductTypeIdCarRental,
					Total:              booking.Total,
					TotalWithMargine:   totalWithMargin,
					CheckIn:            booking.CheckIn.Format("2006-01-02"),
					CheckOut:           booking.CheckOut.Format("2006-01-02"),
					CheckInDisplay:     booking.CheckInDisplay,
					CheckOutDisplay:    booking.CheckOutDisplay,
					BookingId:          multitour.Booking.BookingId,
					Title:              multitour.Details.ActivityDetail.Title,
					Description:        multitour.Details.ActivityDetail.Description,
					Excerpt:            multitour.Details.ActivityDetail.Excerpt,
					CancellationPolicy: multitour.Details.CancellationPolicyText,
					MainImage:          multitour.Details.ActivityDetail.KeyPhoto,
					Images:             multitour.Details.ActivityDetail.Photos,
					AgendaItems:        multitour.Details.ActivityDetail.AgendaItems,
					CustomFields:       multitour.Details.ActivityDetail.CustomFields,
					Vendor:             multitour.Details.ActivityDetail.Vendor.Title,
					IncludedHtml:       multitour.Details.ActivityDetail.Included,
					ExcludedHtml:       multitour.Details.ActivityDetail.Excluded,
					RequirementsHtml:   multitour.Details.ActivityDetail.Requirements,
					AttentionHtml:      multitour.Details.ActivityDetail.Attention,
					Country:            multitour.Details.ActivityDetail.GooglePlace.Country,
					City:               multitour.Details.ActivityDetail.GooglePlace.City,
					Latitude:           multitour.Details.ActivityDetail.GooglePlace.GeoLocationCenter.Lat,
					Longitude:          multitour.Details.ActivityDetail.GooglePlace.GeoLocationCenter.Lng,
					SelectedRate:       selectedRate,
				}

				data.Multitours = append(data.Multitours, dataA)
				if dataA.CheckOut > lastCheckOut {
					lastCheckOut = dataA.CheckOut
				}
			}
		}

		//destination url work
		city := ""
		country := ""
		if firstBooking != nil {
			bookingProductType := firstBooking.BookingData.(repository.IProductType)
			if bookingProductType.GetProductType() == repository.ProductTypeIdHotel {
				booking := firstBooking.BookingData.(*repository.Booking)
				city = strings.ToLower(booking.Hotel.City)
				country = strings.ToUpper(booking.Hotel.Country)
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdAttraction {
				booking := firstBooking.BookingData.(*repository.Booking)
				attraction, err := model.NewAttractionBookingDbFromBooking(booking)
				if err == nil {
					country = attraction.Details.ActivityDetail.CountryCode
					city = strings.ToLower(attraction.Details.ActivityDetail.DestinationName)
				}
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdCarRental {
				booking := firstBooking.BookingData.(*repository.Booking)
				carrental, err := model.NewCarRentalBookingDbFromBooking(booking)
				if err == nil {
					country = carrental.Details.RateDetail.LocationDetails[0].Address.CountryName
					city = strings.ToLower(carrental.Details.RateDetail.LocationDetails[0].Address.CityName)
				}
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdMultiTour {
				booking := firstBooking.BookingData.(*repository.Booking)
				multitour, err := model.NewMultiTourBookingDbFromBooking(booking)
				if err == nil {
					country = multitour.Details.ActivityDetail.GooglePlace.Country
					city = strings.ToLower(multitour.Details.ActivityDetail.GooglePlace.City)
				}
			} else if bookingProductType.GetProductType() == repository.ProductTypeIdTransfer {
				// booking := firstBooking.BookingData.(*repository.TransferBooking)
				// details := &model.TransferDetails{}
				// json.Unmarshal([]byte(booking.DetailsJson), &details)
				// transfer := details.BookingRequest.Request.Transfers[0]
				// transfer.ToDetails.
			}
		}

		destinationImage := m.DestinationImageRepository.Get(country, city, hotelImage, hotelId)
		if destinationImage != nil {
			data.DestinationImageUrl = destinationImage.DestinationImageUrl
		}
	}

	var additionalPrice float32 = 0
	data.AnotherElements = []*model.AnotherElementBooking{}
	for _, item := range request.AnotherElements {
		checkInTime, _ := time.Parse("2006-01-02", item.CheckIn)

		data.AnotherElements = append(data.AnotherElements, &model.AnotherElementBooking{
			Title:          item.Title,
			CheckIn:        item.CheckIn,
			CheckInDisplay: checkInTime.Format("02-Jan-2006"),
			Description:    item.Description,
			Picture:        item.Picture,
			Price:          item.Price,
			ProductTypeId:  99,
		})

		additionalPrice += item.Price
	}

	if request.Flights != nil {
		for _, flightInfo := range request.Flights {
			additionalPrice += flightInfo.Price
		}
	}

	data.ItineraryId = request.ItineraryId
	data.UserId = request.UserId
	data.AgencyId = request.AgencyId
	data.FirstCheckIn = firstCheckIn
	data.LastCheckOut = lastCheckOut
	data.Total = fmt.Sprintf("%.2f", request.NewTotal+additionalPrice)
	data.FromPrice = fmt.Sprintf("%.2f", request.FromPrice+additionalPrice)
	data.CustomerName = itinerary.Name
	data.ShowEachPrice = request.ShowEachPrice
	data.ShowDetail = request.ShowDetail
	data.ShowCancelPolicy = request.ShowCancelPolicy
	data.ShowTotalPrice = request.ShowTotalPrice
	data.ShowAgentNotes = request.ShowAgentNotes
	data.AgentNotes = request.AgentNotes
	data.AgencyLogo = request.AgencyLogo
	data.Adults = adultsCount
	data.Children = childrenCount

	data.ShowCustomerName = request.ShowCustomerName
	data.ShowAddName = request.ShowAddName
	data.ShowAddDescription = request.ShowAddDescription
	data.NoShowItineraryDate = !request.ShowItineraryDate
	data.ShowFlightDetail = request.ShowFlightDetail
	data.ShowContentForAnotherElement = request.ShowContentForAnotherElement
	data.PackageName = request.PackageName
	data.PackageDescription = request.PackageDescription
	data.PackageDescription2 = request.PackageDescription2
	data.PackageDescription3 = request.PackageDescription3
	data.HoldBooking = request.HoldBooking
	data.Flights = request.Flights

	data.MarginPercentage = request.MarginPercentage
	data.ShowFromPriceForTemplate = request.ShowFromPriceForTemplate
	data.ShowMap = request.ShowMap
	data.ShowTemplateCustomize = request.ShowTemplateCustomize
	data.ShowIncludeIntro = request.ShowIncludeIntro
	data.ShowIncludeTerms = request.ShowIncludeTerms
	data.IncludeIntro = request.IncludeIntro
	data.IncludeTerms = request.IncludeTerms
	data.ShowItineraryDateMode = request.ShowItineraryDateMode
	data.TemplateDateOption = request.TemplateDateOption
	data.TemplateStartDate = request.TemplateStartDate
	data.TemplateEndDate = request.TemplateEndDate
	data.TemplateDates = request.TemplateDates
	data.MutlipleHotelMode = request.MutlipleHotelMode

	return data
}

func (m *ItineraryCustomerUrlAction) GenerateTransferBookingFlightInfo(
	transferBooking *repository.TransferBooking,
	transferDetails *model.TransferDetails,
) *model.TransferBookingFlightInfo {

	info := &model.TransferBookingFlightInfo{}

	info.PickupTime = transferBooking.PickupOneway.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)

	//fmt.Printf("qq0->> %v \n", *transferDetails.BookingRequest)

	if transferDetails.BookingRequest != nil && len(transferDetails.BookingRequest.Request.Transfers) > 0 {

		transfer := transferDetails.BookingRequest.Request.Transfers[0]

		if transfer.FromDetails.Flight != nil {

			//fmt.Printf("qq1->> %s \n", transfer.FromDetails.Flight.ArrivalDateTime)

			flightTime, err := time.Parse(utils.LayoutUTC, transfer.FromDetails.Flight.ArrivalDateTime)

			if err == nil {
				info.FlightTime = flightTime.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
			}

			info.FlightNumber = transfer.FromDetails.Flight.FlightNumber
		}

		if transfer.ToDetails.Flight != nil {

			//fmt.Printf("qq2->> %s \n", transfer.ToDetails.Flight.DepartureDateTime)

			flightTime, err := time.Parse(utils.LayoutUTC, transfer.ToDetails.Flight.DepartureDateTime)

			if err == nil {
				info.FlightTime = flightTime.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
			}

			info.FlightNumber = transfer.ToDetails.Flight.FlightNumber
		}

		if transfer.FromDetails.Cruise != nil {

			cruiseTime, err := time.Parse(utils.LayoutUTC, transfer.FromDetails.Cruise.ArrivalDateTime)

			if err == nil {
				info.CruiseTime = cruiseTime.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
			}

			info.CruiseLabel = "Arrival Time:"
		}

		if transfer.ToDetails.Cruise != nil {

			cruiseTime, err := time.Parse(utils.LayoutUTC, transfer.FromDetails.Cruise.DepartureDateTime)

			if err == nil {
				info.CruiseTime = cruiseTime.Format(utils.LayoutDD_Month_YYYY_AT_HH_MM)
			}
			info.CruiseLabel = "Departure Time:"
		}
	}

	return info
}

func (m *ItineraryCustomerUrlAction) GenerateItineraryCouponPdfFromQuote(customerQuota *model.ResponseItineraryCustomerQuota) *model.Coupon {
	var output string

	var template *template.Template
	var err error
	template = resource.CreateItineraryForCustomerFromQuoteTemplate()

	user := m.UserRepository.Get(customerQuota.CustomerQuote.UserId)
	agency := m.AgencyRepository.Get(customerQuota.CustomerQuote.AgencyId)
	agencySettings := m.AgencyRepository.GetSettings(customerQuota.CustomerQuote.AgencyId)
	profile := m.ProfileRepository.Get(agency.ProfileId, false)
	affiliateProfile := m.AffiliateProfileRepository.Get(agency.AffiliateProfileId)
	if customerQuota.CustomerQuote.ProfileCurrency == "" {
		customerQuota.CustomerQuote.ProfileCurrency = repository.GetProfileCurrencyCode(agency.ProfileId)
	}

	customerQuota.CustomerQuote.ProfileCurrencySign = utils.GetCurrencySignFromCurrencyCode(customerQuota.CustomerQuote.ProfileCurrency)

	data := &model.ItineraryCustomerQuotaForPDF{
		AgencyLogo:       customerQuota.AgencyLogo,
		AgencyName:       agency.Name,
		Profile:          profile,
		User:             user,
		AffiliateProfile: affiliateProfile,
		AgencySettings:   agencySettings,
		CustomerQuote:    customerQuota.CustomerQuote,
	}

	data.TemplateBookings = []*model.CustomerTemplateBooking{}
	for _, b := range customerQuota.CustomerQuote.Hotels {
		data.TemplateBookings = append(data.TemplateBookings, &model.CustomerTemplateBooking{
			ProductTypeId: b.ProductTypeId,
			CheckIn:       b.CheckIn,
			Booking:       b,
		})
	}
	for _, b := range customerQuota.CustomerQuote.Transfers {
		data.TemplateBookings = append(data.TemplateBookings, &model.CustomerTemplateBooking{
			ProductTypeId: b.ProductTypeId,
			CheckIn:       b.CheckIn,
			Transfer:      b,
		})
	}
	for _, b := range customerQuota.CustomerQuote.Attractions {
		data.TemplateBookings = append(data.TemplateBookings, &model.CustomerTemplateBooking{
			ProductTypeId: b.ProductTypeId,
			CheckIn:       b.CheckIn,
			Attraction:    b,
		})
	}
	for _, b := range customerQuota.CustomerQuote.CarRentals {
		data.TemplateBookings = append(data.TemplateBookings, &model.CustomerTemplateBooking{
			ProductTypeId: b.ProductTypeId,
			CheckIn:       b.CheckIn,
			CarRental:     b,
		})
	}
	for _, b := range customerQuota.CustomerQuote.Flights {
		checkInTime, _ := time.Parse("2006-01-02", b.DateOfFlight)
		b.CheckInDisplay = checkInTime.Format("02-Jan-2006")
		data.TemplateBookings = append(data.TemplateBookings, &model.CustomerTemplateBooking{
			ProductTypeId: 98,
			CheckIn:       b.DateOfFlight,
			Flight:        b,
		})
	}
	for _, b := range customerQuota.CustomerQuote.AnotherElements {
		checkInTime, _ := time.Parse("2006-01-02", b.CheckIn)
		b.CheckInDisplay = checkInTime.Format("02-Jan-2006")
		data.TemplateBookings = append(data.TemplateBookings, &model.CustomerTemplateBooking{
			ProductTypeId:  99,
			CheckIn:        b.CheckIn,
			AnotherElement: b,
		})
	}

	From(data.TemplateBookings).Sort(func(i interface{}, j interface{}) bool {

		booking1 := i.(*model.CustomerTemplateBooking)
		booking2 := j.(*model.CustomerTemplateBooking)

		return booking1.CheckIn < booking2.CheckIn

	}).ToSlice(&data.TemplateBookings)

	output, err = email.ExecuteTemplate(template, data)
	if err != nil {
		//log.Fatal(err)
		fmt.Println(err)
	}

	// ------------------ Local test for email  -----------------------------------------
	email_itinerary, err := os.OpenFile(
		"../../email_itinerary_hold.html",
		os.O_WRONLY|os.O_TRUNC|os.O_CREATE,
		0666,
	)

	if err != nil {
		// print it out
		fmt.Println("File open fail!")
	}
	defer email_itinerary.Close()

	byteSlice := []byte(output)
	_, err = email_itinerary.Write(byteSlice)
	if err != nil {
		fmt.Println("File writing fail!")
	}

	// ------------------   voucher combining -----------------------------------------

	couponPdf, _ := m.EmailAction.PdfClient.HtmlToPdf(&utils.PdfRequest{Html: output})

	return &model.Coupon{Body: couponPdf.Pdf}
}
