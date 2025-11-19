package action

import (
	"encoding/json"
	"errors"
	"fmt"
	"roomres/action/attraction"
	"roomres/action/carrental"
	"roomres/action/crypt"
	"roomres/action/deferred"
	"roomres/action/email"
	"roomres/action/gst"
	"roomres/action/hotelprovidercontent"
	"roomres/action/loyalty"
	"roomres/action/margin"
	"roomres/action/multitour"
	carhire "roomres/carrental"
	"roomres/events"
	"roomres/hbemodels"
	"roomres/hbemodels/models"
	"roomres/holidaytaxis"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strings"
	"time"
)

type ValidationResult struct {
	Success  bool
	Messages []string
}

type ItineraryAction struct {
	Context          *rrcontext.Context
	HbeClient        *hbemodels.HbeClient
	HolidayTaxClient *holidaytaxis.HolidayTaxClient
	CarRentalClient  *carhire.CarRentalClient

	EventAction   *EventAction
	PaymentAction *PaymentAction
	TroovoAction  *TroovoAction
	GstAction     *gst.GstAction
	CryptAction   *crypt.CryptAction

	//CommissionProvider commissionprovider.ICommissionProvider
	MarginAction    *margin.MarginAction
	EmailAction     *email.EmailAction
	DeferRuleAction *deferred.DeferRuleAction

	LoyaltyAction              *loyalty.LoyaltyAction
	UserTransactionAction      *UserTransactionAction
	BookingAction              *BookingAction
	TransferAction             *TransferAction
	AttractionAction           *attraction.AttractionAction
	CarRentalAction            *carrental.CarRentalAction
	MultiTourAction            *multitour.MultiTourAction
	ProfileAction              *ProfileAction
	HotelProviderContentAction *hotelprovidercontent.HotelProviderContentAction

	BookingRepository                  repository.IBookingRepository
	BookingItineraryRepository         repository.IBookingItineraryRepository
	BookingItineraryTemplateRepository repository.IBookingItineraryTemplateRepository
	HotelRepository                    repository.IHotelRepository
	AgencyRepository                   repository.IAgencyRepository
	UserRepository                     repository.IUserRepository
	HotelMappingRepository             repository.IHotelMappingRepository
	ProviderRepository                 repository.IProviderRepository
	TransferBookingRepository          repository.ITransferBookingRepository
	TransferDestinationRepository      repository.ITransferDestinationRepository
	ProfileRepository                  repository.IProfileRepository
	AffiliateProfileRepository         repository.IAffiliateProfileRepository
	ItineraryReportRepository          repository.IItineraryReportRepository
	BookingSupplierInfoRepository      repository.IBookingSupplierInfoRepository
	AttractionBookingRepository        repository.IAttractionBookingRepository
	CarRentalBookingRepository         repository.ICarRentalBookingRepository
	AttractionDestinationRepository    repository.IAttractionDestinationRepository
	HotelDescriptionRepository         repository.IHotelDescriptionRepository
	ItineraryQuotaRepository           repository.IItineraryQuotaRepository
	MetaRepository                     repository.IMetaRepository
	ItineraryRangeRepository           repository.IItineraryRangeRepository
	ProviderlogRepository              repository.IProviderlogRepository
	ExchangeRateRepository             repository.IExchangeRateRepository
	MerchpageDestinationRepository     repository.IMerchpageDestinationRepository
	MerchpageClientRepository          repository.IMerchpageClientRepository
	EventScheduleRepository            repository.IEventScheduleRepository
	RapidHotelSpecificRepository       repository.IRapidHotelSpecificRepository

	Log utils.ILog
}

func NewItineraryAction(context *rrcontext.Context) *ItineraryAction {
	htProfile := context.Profile.GetVariableValueOrEmpty(repository.HolidayTaxisSettingsEnum)
	htProfileForCarHire := context.Profile.GetVariableValueOrEmpty(repository.CarRentalSettingsEnum)
	return &ItineraryAction{
		Context:          context,
		HbeClient:        hbemodels.NewHbeClientWithDefaults(context),
		HolidayTaxClient: holidaytaxis.NewTransferBookingProviderByDbProfile(htProfile, context.Log),
		CarRentalClient:  carhire.NewCarRentalBookingProviderByDbProfile(htProfileForCarHire, context.Log),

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
		CarRentalAction:            carrental.NewCarRentalAction(context),
		MultiTourAction:            multitour.NewMultiTourAction(context),
		GstAction:                  gst.NewGstAction(context),
		ProfileAction:              NewProfileAction(context),
		HotelProviderContentAction: hotelprovidercontent.NewHotelProviderContentAction(context),
		CryptAction:                crypt.NewCryptAction(context),
		DeferRuleAction:            deferred.NewDeferRuleAction(context),

		BookingRepository:                  context.RepositoryFactory.CreateBookingRepository(),
		BookingItineraryRepository:         context.RepositoryFactory.CreateBookingItineraryRepository(),
		BookingItineraryTemplateRepository: context.RepositoryFactory.CreateBookingItineraryTemplateRepository(),
		HotelRepository:                    context.RepositoryFactory.CreateHotelRepository(),
		AgencyRepository:                   context.RepositoryFactory.CreateAgencyRepository(),
		UserRepository:                     context.RepositoryFactory.CreateUserRepository(),
		HotelMappingRepository:             context.RepositoryFactory.CreateHotelMappingRepository(),
		ProviderRepository:                 context.RepositoryFactory.CreateProviderRepository(),
		TransferBookingRepository:          context.RepositoryFactory.CreateTransferBookingRepository(),
		TransferDestinationRepository:      context.RepositoryFactory.CreateTransferDestinationRepository(),
		ProfileRepository:                  context.RepositoryFactory.CreateProfileRepository(),
		AffiliateProfileRepository:         context.RepositoryFactory.CreateAffiliateProfileRepository(),
		ItineraryReportRepository:          context.RepositoryFactory.CreateItineraryReportRepository(),
		BookingSupplierInfoRepository:      context.RepositoryFactory.CreateBookingSupplierInfoRepository(),
		AttractionBookingRepository:        context.RepositoryFactory.CreateAttractionBookingRepository(),
		AttractionDestinationRepository:    context.RepositoryFactory.CreateAttractionDestinationRepository(),
		CarRentalBookingRepository:         context.RepositoryFactory.CreateCarRentalBookingRepository(),
		HotelDescriptionRepository:         context.RepositoryFactory.CreateHotelDescriptionRepository(),
		ItineraryQuotaRepository:           context.RepositoryFactory.CreateItineraryQuotaRepository(),
		ItineraryRangeRepository:           context.RepositoryFactory.CreateItineraryRangeRepository(),
		MetaRepository:                     context.RepositoryFactory.CreateMetaRepository(),
		ProviderlogRepository:              context.RepositoryFactory.CreateProviderlogRepository(),
		ExchangeRateRepository:             context.RepositoryFactory.CreateExchangeRateRepository(),
		MerchpageDestinationRepository:     context.RepositoryFactory.CreateMerchpageDestinationRepository(),
		MerchpageClientRepository:          context.RepositoryFactory.CreateMerchpageClientRepository(),
		EventScheduleRepository:            context.RepositoryFactory.CreateEventScheduleRepository(),
		RapidHotelSpecificRepository:       context.RepositoryFactory.CreateRapidHotelSpecificRepository(),

		Log: context.Log,
	}
}

/*
func (m *ItineraryAction) GetCommissionProvider(providerId int) commissionprovider.ICommissionProvider {

	if m.CommissionProvider == nil {
		m.CommissionProvider = commissionprovider.ICommissionProvider(commissionprovider.NewFlexibleCommissionProvider(
			m.Context.Agency.ProfileId,
			providerId,
			m.Context.Agency.Id,
			m.Context.RepositoryFactory))
		m.CommissionProvider.ReloadCommissions()
	}

	return m.CommissionProvider
}*/

func (m *ItineraryAction) DeleteItineraryBooking(itineraryBookingRequest *repository.ItineraryBookingRequest) *repository.Itinerary {

	booking := m.BookingRepository.Get(itineraryBookingRequest.BookingId)
	if !(booking.Status == 100 || booking.Status == 102 || booking.Status == 103 || booking.Status == 117) {
		m.Context.Log.LogEvent(utils.EventTypeWarning, "SOP003 ", "cancel booking called with potentially unauthorised status. Request Details: "+
			fmt.Sprintf("{ AgencyID: %d, UserID: %d, ItineraryID: %d, BookingID: %d}",
				itineraryBookingRequest.AgencyId,
				itineraryBookingRequest.UserId,
				itineraryBookingRequest.ItineraryId,
				itineraryBookingRequest.BookingId,
			),
		)
	}
	numNew := m.BookingRepository.CountByItineraryIdAndStatus(booking.ItineraryId,
		[]int{repository.BookingStatusNew, repository.BookingStatusItineraryDeferredNew, repository.BookingStatusItineraryHoldNew})
	if numNew > 0 {
		m.Context.Log.LogEvent(utils.EventTypeWarning, "SOP003", "cancel booking called in an itinerary with new bookings. BookingID:"+
			fmt.Sprintf("{ AgencyID: %d, UserID: %d, ItineraryID: %d, BookingID: %d}",
				itineraryBookingRequest.AgencyId,
				itineraryBookingRequest.UserId,
				itineraryBookingRequest.ItineraryId,
				itineraryBookingRequest.BookingId,
			),
		)
	}

	booking.ItineraryId = 0
	booking.Status = repository.BookingStatusItineraryDeleted

	m.BookingRepository.Save(booking)

	m.RefreshItineraryByItineraryId(itineraryBookingRequest.ItineraryId)

	itinerary := m.GetItinerary(itineraryBookingRequest.ItineraryId)

	itinerary = m.RecalculateItinerary(itinerary)

	m.SaveItinerary(itinerary)

	itinerary = m.GetItinerary(itinerary.Id)

	return itinerary
}

func (m *ItineraryAction) CancelItineraryBooking(itineraryBookingRequest *repository.ItineraryBookingRequest) *repository.Itinerary {

	booking := m.BookingRepository.Get(itineraryBookingRequest.BookingId)

	// m.EmailAction.SendTransCancelationRequest(itineraryBookingRequest.BookingId)

	itineraryRaw := m.BookingItineraryRepository.Get(itineraryBookingRequest.ItineraryId)

	//update record

	if itineraryRaw.Status == repository.ItineraryStatusHold || itineraryRaw.Status == repository.ItineraryStatusDeferred {
		booking.Status = repository.BookingStatusItineraryReadyToAutoCancel
	} else {
		booking.Status = repository.BookingStatusAgentRequestCancellation
	}

	// request cancellation
	//booking.Status = repository.BookingStatusAgentRequestCancellation

	m.BookingRepository.Save(booking)

	m.RefreshItineraryByItineraryId(itineraryBookingRequest.ItineraryId)
	itinerary := m.GetItinerary(itineraryBookingRequest.ItineraryId)
	itinerary = m.RecalculateItinerary(itinerary)

	m.EventAction.RaiseEvent(&events.AgentRequestedCancellationEvent{
		BookingId:         itineraryBookingRequest.BookingId,
		RequestedByUserId: itineraryBookingRequest.UserId,
	})

	m.Context.Log.LogEvent(utils.EventTypeError, "CancelItineraryBooking - cancellation requested", fmt.Sprint(itineraryBookingRequest))

	return itinerary
}

func (m *ItineraryAction) CancelItineraryBookingByAdmin(itineraryBookingRequest *repository.ItineraryBookingRequest) *repository.Itinerary {
	booking := m.BookingRepository.Get(itineraryBookingRequest.BookingId)

	if booking.ProductTypeId == repository.ProductTypeIdHotel {
		// request cancellation
		bookingCancelRequest := &models.BookingCancelRequest{}
		bookingCancelRequest.AgencyId = booking.AgencyId
		bookingCancelRequest.ProviderId = booking.ProviderId
		bookingCancelRequest.Email = "bookings@room-res.com"

		bookingCancelRequest.Ref = booking.ProviderBookingRef
		bookingCancelRequest.InternalRef = fmt.Sprintf("%d", booking.BookingId)

		bookingCancelRequest.RoomConfirmationRefs = []string{}
		for _, room := range booking.BookingDetails.Rooms {
			bookingCancelRequest.RoomConfirmationRefs = append(bookingCancelRequest.RoomConfirmationRefs, fmt.Sprintf("%d", room.ConfirmationRef))
		}

		bookingCancelResponse := m.HbeClient.CancelBooking(bookingCancelRequest)

		if bookingCancelResponse.Status != "200" {
			fmt.Printf("failed hotel booking cancel %d \n", booking.BookingId)
			return nil
		}

		for i, roomCancellationRef := range bookingCancelResponse.RoomCancelRefs {
			booking.BookingDetails.Rooms[i].CancellationRef = roomCancellationRef
		}

		booking.CancelRef = bookingCancelResponse.CancelRef

		m.BookingRepository.Save(booking)

		if models.IsConfirmationCancellationRequired(booking.ProviderId) {

			time.Sleep(time.Duration(10) * time.Second)

			// confirmed requested cancelltion
			bookingCancelConfirmationRequest := &models.BookingCancelConfirmationRequest{}
			bookingCancelConfirmationRequest.AgencyId = booking.AgencyId
			bookingCancelConfirmationRequest.ProviderId = booking.ProviderId
			bookingCancelConfirmationRequest.Ref = booking.ProviderBookingRef
			bookingCancelConfirmationRequest.InternalRef = fmt.Sprintf("%d", booking.BookingId)

			if bookingCancelResponse.Refund != nil {
				bookingCancelConfirmationRequest.Refund = bookingCancelResponse.Refund
			}

			bookingCancelConfirmationRequest.RoomConfirmationRefs = []string{}
			for _, room := range booking.BookingDetails.Rooms {
				bookingCancelConfirmationRequest.RoomConfirmationRefs = append(bookingCancelConfirmationRequest.RoomConfirmationRefs, fmt.Sprintf("%d", room.ConfirmationRef))
			}

			if bookingCancelResponse != nil {
				bookingCancelConfirmationRequest.CancelRef = bookingCancelResponse.CancelRef
			}

			bookingCancelConfirmResponse := m.HbeClient.CancelBookingConfirm(bookingCancelConfirmationRequest)

			if bookingCancelConfirmResponse == nil || bookingCancelConfirmResponse.Status != "200" {
				fmt.Printf("failed hotel booking cancel in confirm %d \n", booking.BookingId)
				return nil
			}

			for i, roomCancellationRef := range bookingCancelConfirmResponse.RoomCancelRefs {
				booking.BookingDetails.Rooms[i].CancellationRef = roomCancellationRef
			}

			m.BookingRepository.Save(booking)
		}

		booking.Status = repository.BookingStatusCancelled
		booking.CancelledAt = utils.NullTime{Time: time.Now().UTC(), Valid: true}
		m.BookingRepository.Save(booking)
	} else if booking.ProductTypeId == repository.ProductTypeIdTransfer {
		fmt.Printf("Transfer = %s\n", booking.ProviderBookingRef)
		transferBooking := m.TransferBookingRepository.Get(booking.BookingId)
		if transferBooking == nil {
			return nil
		}

		bookingResponse, error := m.HolidayTaxClient.CancelBooking(transferBooking.BookingReference, "")
		if error != nil {
			fmt.Printf("failed transfer booking cancel %d \n", booking.BookingId)
			return nil
		}

		if bookingResponse.Error != nil {
			errorStr, _ := json.Marshal(bookingResponse.Error)
			if !strings.Contains(string(errorStr), "This booking is already cancelled.") {
				fmt.Printf("failed transfer booking cancel %d \n", booking.BookingId)
				return nil
			}
		}

		//update record
		transferBooking.Status = repository.BookingStatusCancelled
		cancelledAt := time.Now().UTC()
		transferBooking.CancelledAt = cancelledAt

		m.TransferBookingRepository.Save(transferBooking)

		booking.Status = repository.BookingStatusCancelled
		booking.CancelledAt = utils.NullTime{Time: cancelledAt, Valid: true}

		m.BookingRepository.Save(booking)
	} else if booking.ProductTypeId == repository.ProductTypeIdCarRental {
		fmt.Printf("Car Rental = %s\n", booking.ProviderBookingRef)
		carRentalBooking := m.BookingRepository.Get(booking.BookingId)
		if carRentalBooking == nil {
			return nil
		}

		m.CarRentalAction.CancelCarRental(carRentalBooking)

		//update record
		cancelledAt := time.Now().UTC()

		carRentalBooking.Status = repository.BookingStatusCancelled
		carRentalBooking.CancelledAt = utils.NullTime{Time: cancelledAt, Valid: true}

		m.BookingRepository.Save(booking)
	}
	m.RefreshItineraryByItineraryId(itineraryBookingRequest.ItineraryId)
	itinerary := m.GetItinerary(itineraryBookingRequest.ItineraryId)
	itinerary = m.RecalculateItinerary(itinerary)

	return itinerary
}

func (m *ItineraryAction) ValidateBookingRequest(bookingRequest *repository.BookingRequest) *ValidationResult {

	validation := &ValidationResult{Success: true}

	return validation
}

func (m *ItineraryAction) CreateItineraryRecord(itineraryRequest *repository.ItineraryCreationRequest) *repository.Itinerary {

	itinerary := itineraryRequest.Itinerary

	itineraryAgency := m.AgencyRepository.Get(itinerary.AgencyId)

	itinerary.ProfileId = itineraryAgency.ProfileId
	itinerary.DetailsJson = "{}"
	itinerary.HotelNames = "[\"carrental\"]"

	itinerary.ActionId = itineraryRequest.ActionId
	itinerary.StrategyGroupId = itineraryRequest.StrategyGroupId
	itinerary.StrategyGroupIds = itineraryRequest.StrategyGroupIds

	if itinerary.Id == 0 && itineraryRequest.UseTemplate {
		itinerary.Status = repository.BookingStatusItineraryTemplateDraft
	}

	m.BookingItineraryRepository.Save(itinerary)

	firstName := strings.Trim(itinerary.ItineraryDetails.Rooms[0].Guests[0].FirstName, " ")
	lastName := strings.Trim(itinerary.ItineraryDetails.Rooms[0].Guests[0].LastName, " ")

	bookingGroupCode := strings.Trim(itineraryRequest.BookingRequest.BookingGroupCode, " ")

	if itineraryAgency.SettingsCheckGdsIntegration() && bookingGroupCode != "" {
		itinerary.Code = bookingGroupCode

	} else {
		itinerary.Code = fmt.Sprintf("%s%d",
			strings.ToUpper(firstName[0:1])+strings.ToUpper(lastName[0:1]),
			itinerary.Id)

	}

	itinerary.Name = fmt.Sprintf("%s %s", firstName, lastName)

	m.BookingItineraryRepository.Save(itinerary)

	return itinerary
}

func (m *ItineraryAction) CreateItinerary(itineraryRequest *repository.ItineraryCreationRequest) (*repository.Itinerary, error) {

	validationResult := m.ValidateBookingRequest(itineraryRequest.BookingRequest)

	if !validationResult.Success {
		return nil, errors.New("Validation Error")
	}

	itinerary, _ := m.CreateItineraryFirstBooking(itineraryRequest)

	return itinerary, nil
}

func (m *ItineraryAction) CreateItineraryFirstBooking(itineraryRequest *repository.ItineraryCreationRequest) (*repository.Itinerary, error) {

	m.CreateItineraryRecord(itineraryRequest)

	itineraryRequest.BookingRequest.ItineraryId = itineraryRequest.Itinerary.Id
	itineraryRequest.BookingRequest.BookingGroupCode = itineraryRequest.Itinerary.Code
	itineraryRequest.BookingRequest.UseTemplate = itineraryRequest.UseTemplate
	itineraryRequest.BookingRequest.TopRoomCategoryIndex = itineraryRequest.TopRoomCategoryIndex

	m.CreateBooking(itineraryRequest.BookingRequest)

	m.RefreshItineraryByItineraryId(itineraryRequest.Itinerary.Id)

	itinerary := m.GetItinerary(itineraryRequest.Itinerary.Id)

	itinerary = m.RecalculateItinerary(itinerary)

	//itinerary.TotalChargeAmount = itinerary.Total
	m.SaveItinerary(itinerary)

	return itinerary, nil
}

func (m *ItineraryAction) AddBookingToItinerary(itineraryRequest *repository.ItineraryCreationRequest) (*repository.Itinerary, error) {
	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	logScope.LogEvent(utils.EventTypeInfo1, "AddBookingToItinerary - request", fmt.Sprintf("%v", *itineraryRequest))

	itineraryRecord := m.BookingItineraryRepository.Get(itineraryRequest.Itinerary.Id)

	if itineraryRecord.Status != repository.ItineraryStatusCreated && itineraryRecord.Status != repository.ItineraryStatusTemplateDraft {
		logScope.LogEvent(utils.EventTypeError, "AddBookingToItinerary - itinerary status is wrong", fmt.Sprintf("%d", itineraryRecord.Status))
		return nil, errors.New("Unable to add booking to a Processed Itinerary")
	}

	itineraryRequest.BookingRequest.ItineraryId = itineraryRecord.Id
	itineraryRequest.BookingRequest.BookingGroupCode = itineraryRecord.Code
	itineraryRequest.BookingRequest.UseTemplate = itineraryRequest.UseTemplate
	itineraryRequest.BookingRequest.TopRoomCategoryIndex = itineraryRequest.TopRoomCategoryIndex

	booking := m.CreateBooking(itineraryRequest.BookingRequest)
	logScope.LogEvent(utils.EventTypeInfo1, "AddBookingToItinerary - booking created", fmt.Sprintf("%v", *booking))

	m.BookingAction.PreserveBookingLoyaltyScopeRequest(&model.BookingScopeRequest{BookingIds: []int{booking.BookingId}})

	err := m.RefreshBooking(booking)

	if err != nil {

		// set booking in deleted ( or failed ) status
		logScope.LogEvent(utils.EventTypeError, "AddBookingToItinerary - refresh booking error", fmt.Sprintf("%s", err.Error()))

		return nil, err
	}
	logScope.LogEvent(utils.EventTypeInfo1, "AddBookingToItinerary - refresh booking", fmt.Sprintf("%v", *booking))

	m.RefreshItineraryByItineraryId(itineraryRequest.Itinerary.Id)

	itinerary := m.GetItinerary(itineraryRequest.Itinerary.Id)

	itinerary = m.RecalculateItinerary(itinerary)

	//itinerary.TotalChargeAmount = itinerary.Total
	m.SaveItinerary(itinerary)
	logScope.LogEvent(utils.EventTypeInfo1, "AddBookingToItinerary - save itinerary", fmt.Sprintf("%v", *itinerary))
	//itinerary = m.RecalculateItinerary(itinerary)

	return itinerary, nil
}

func (m *ItineraryAction) SaveItinerary(itinerary *repository.Itinerary) (*repository.Itinerary, error) {

	m.BookingItineraryRepository.Save(itinerary)

	return itinerary, nil
}

func (m *ItineraryAction) RefreshItinerary(itineraryRequest *repository.ItineraryRequest) error {

	m.RefreshItineraryByItineraryId(itineraryRequest.ItineraryId)
	m.RecalculateItineraryById(itineraryRequest.ItineraryId)

	return nil
}

func (m *ItineraryAction) RefreshItineraryByItineraryId(itineraryId int) error {
	fmt.Println("RefreshItineraryByItineraryId", itineraryId)
	bookings := m.BookingRepository.ListByItineraryId(itineraryId, []int{
		repository.BookingStatusItineraryDraft,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusDeferredConfirmed,
		repository.BookingStatusItineraryTemplateDraft,
		repository.BookingStatusItineraryCustomerSelectedDates,
		repository.BookingStatusItineraryCustomerSubmitedSelection,
	})

	transferBookings := m.TransferBookingRepository.ListByItineraryId(itineraryId, []int{
		repository.BookingStatusItineraryDraft,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusDeferredConfirmed,
		repository.BookingStatusItineraryTemplateDraft,
		repository.BookingStatusItineraryCustomerSelectedDates,
		repository.BookingStatusItineraryCustomerSubmitedSelection,
	})

	attractionBookings := m.BookingRepository.ListByItineraryIdProductAndStatus(itineraryId,
		[]int{repository.ProductTypeIdAttraction},
		[]int{
			repository.BookingStatusItineraryDraft,
			repository.BookingStatusItineraryHold,
			repository.BookingStatusDeferredConfirmed,
			repository.BookingStatusItineraryTemplateDraft,
			repository.BookingStatusItineraryCustomerSelectedDates,
			repository.BookingStatusItineraryCustomerSubmitedSelection,
		})

	carRentalBookings := m.BookingRepository.ListByItineraryIdProductAndStatus(itineraryId,
		[]int{repository.ProductTypeIdCarRental},
		[]int{
			repository.BookingStatusItineraryDraft,
			repository.BookingStatusItineraryHold,
			repository.BookingStatusDeferredConfirmed,
			repository.BookingStatusItineraryTemplateDraft,
			repository.BookingStatusItineraryCustomerSelectedDates,
			repository.BookingStatusItineraryCustomerSubmitedSelection,
		})

	multiTourBookings := m.BookingRepository.ListByItineraryIdProductAndStatus(itineraryId,
		[]int{repository.ProductTypeIdMultiTour},
		[]int{
			repository.BookingStatusItineraryDraft,
			repository.BookingStatusItineraryHold,
			repository.BookingStatusDeferredConfirmed,
			repository.BookingStatusItineraryTemplateDraft,
			repository.BookingStatusItineraryCustomerSelectedDates,
			repository.BookingStatusItineraryCustomerSubmitedSelection,
		})

	allBookingExpired := true

	for _, booking := range bookings {

		if booking.Status == repository.BookingStatusItineraryDraft ||
			booking.Status == repository.BookingStatusItineraryTemplateDraft ||
			booking.Status == repository.BookingStatusItineraryCustomerSelectedDates ||
			booking.Status == repository.BookingStatusItineraryCustomerSubmitedSelection {
			m.RefreshBooking(booking)
		}

		if booking.Status == repository.BookingStatusItineraryDraft ||
			booking.Status == repository.BookingStatusItineraryHold ||
			booking.Status == repository.BookingStatusDeferredConfirmed ||
			booking.Status == repository.BookingStatusItineraryTemplateDraft ||
			booking.Status == repository.BookingStatusItineraryCustomerSelectedDates ||
			booking.Status == repository.BookingStatusItineraryCustomerSubmitedSelection {
			allBookingExpired = false
		}
	}

	for _, booking := range transferBookings {
		if booking.Status == repository.BookingStatusItineraryDraft ||
			booking.Status == repository.BookingStatusItineraryTemplateDraft ||
			booking.Status == repository.BookingStatusItineraryCustomerSelectedDates ||
			booking.Status == repository.BookingStatusItineraryCustomerSubmitedSelection {
			m.RefreshTransferBooking(booking)
		}

		if booking.Status == repository.BookingStatusItineraryDraft ||
			booking.Status == repository.BookingStatusItineraryHold ||
			booking.Status == repository.BookingStatusDeferredConfirmed ||
			booking.Status == repository.BookingStatusItineraryTemplateDraft ||
			booking.Status == repository.BookingStatusItineraryCustomerSelectedDates ||
			booking.Status == repository.BookingStatusItineraryCustomerSubmitedSelection {
			allBookingExpired = false
		}
	}

	for _, booking := range attractionBookings {
		if booking.Status == repository.BookingStatusItineraryDraft ||
			booking.Status == repository.BookingStatusItineraryTemplateDraft ||
			booking.Status == repository.BookingStatusItineraryCustomerSelectedDates ||
			booking.Status == repository.BookingStatusItineraryCustomerSubmitedSelection {
			m.RefreshAttractionBooking(booking)
		}

		if booking.Status == repository.BookingStatusItineraryDraft ||
			booking.Status == repository.BookingStatusItineraryHold ||
			booking.Status == repository.BookingStatusDeferredConfirmed ||
			booking.Status == repository.BookingStatusItineraryTemplateDraft ||
			booking.Status == repository.BookingStatusItineraryCustomerSelectedDates ||
			booking.Status == repository.BookingStatusItineraryCustomerSubmitedSelection {
			allBookingExpired = false
		}
	}

	for _, booking := range carRentalBookings {
		if booking.Status == repository.BookingStatusItineraryDraft ||
			booking.Status == repository.BookingStatusItineraryTemplateDraft ||
			booking.Status == repository.BookingStatusItineraryCustomerSelectedDates ||
			booking.Status == repository.BookingStatusItineraryCustomerSubmitedSelection {
			m.RefreshCarRentalBooking(booking)
		}

		if booking.Status == repository.BookingStatusItineraryDraft ||
			booking.Status == repository.BookingStatusItineraryHold ||
			booking.Status == repository.BookingStatusDeferredConfirmed ||
			booking.Status == repository.BookingStatusItineraryTemplateDraft ||
			booking.Status == repository.BookingStatusItineraryCustomerSelectedDates ||
			booking.Status == repository.BookingStatusItineraryCustomerSubmitedSelection {
			allBookingExpired = false
		}
	}

	for _, booking := range multiTourBookings {
		if booking.Status == repository.BookingStatusItineraryDraft ||
			booking.Status == repository.BookingStatusItineraryTemplateDraft ||
			booking.Status == repository.BookingStatusItineraryCustomerSelectedDates ||
			booking.Status == repository.BookingStatusItineraryCustomerSubmitedSelection ||
			booking.Status == repository.BookingStatusDepositTaken {
			m.RefreshMultiTourBooking(booking)
		}

		if booking.Status == repository.BookingStatusItineraryDraft ||
			booking.Status == repository.BookingStatusItineraryHold ||
			booking.Status == repository.BookingStatusDeferredConfirmed ||
			booking.Status == repository.BookingStatusItineraryTemplateDraft ||
			booking.Status == repository.BookingStatusItineraryCustomerSelectedDates ||
			booking.Status == repository.BookingStatusItineraryCustomerSubmitedSelection ||
			booking.Status == repository.BookingStatusDepositTaken {
			allBookingExpired = false
		}
	}

	itinerary := m.BookingItineraryRepository.Get(itineraryId)
	if itinerary.Status != repository.ItineraryStatusTemplateDraft && allBookingExpired {
		itinerary.Status = repository.ItineraryStatusExpired
		m.BookingItineraryRepository.Save(itinerary)
	}

	return nil
}

/*
func (m *ItineraryAction) ListItineraries(itineraryFilter *repository.ItineraryFilterRequest) []*repository.Itinerary {

	itineraries := m.BookingItineraryRepository.ListByAgencyUserStatus(itineraryFilter.AgencyId, itineraryFilter.UserId, itineraryFilter.Status)

	for _, itinerary := range itineraries {

		bookings := m.BookingRepository.ListByItineraryId(itinerary.Id)

		for _, booking := range bookings {
			m.PrepareBooking(booking)
		}

		m.PopulateItineraryInfo(itinerary, bookings)
	}

	return itineraries
}*/

func (m *ItineraryAction) PrepareBooking(booking *repository.Booking) {

	//booking.Hotel = m.HotelRepository.GetFullInfo(booking.HotelId)
	booking.Hotel = m.HotelProviderContentAction.GetFullInfo(booking.HotelId)

	attractionDestinations := m.AttractionDestinationRepository.SearchByNameAndCountryCode(booking.Hotel.City, booking.Hotel.Country)

	if len(attractionDestinations) > 0 {
		booking.AttractionDestination = attractionDestinations[0]
	}

	booking.Hotel.HotelImages = booking.Hotel.GetDefaultImagesOrFirst()

	booking.CheckInFormat = booking.CheckIn.Format(utils.LayoutDDMMYYYY)
	booking.CheckOutFormat = booking.CheckOut.Format(utils.LayoutDDMMYYYY)

	booking.CheckInDisplay = booking.CheckIn.Format(utils.LayoutDD_Month_YYYY)
	booking.CheckOutDisplay = booking.CheckOut.Format(utils.LayoutDD_Month_YYYY)

	booking.RatePerNight = booking.GetPricePerNight() - booking.GetSurchargePerNight()
	booking.Nights = booking.GetLos()

	booking.NumOfRoomsDisplay = booking.GetNumRooms()
	booking.NumOfGuestsDisplay = booking.GetNumOfGuests()

	booking.IsConfirmedDisplay = booking.IsConfirmed()

	booking.Details = ""
	booking.DisplayGstMessage, booking.GstMessage = m.GstAction.GenerateGstMessage(booking.GstType, booking.GstValue, booking.ProfileId)
}

func (m *ItineraryAction) PrepareBookingForAdmin(booking *repository.Booking) {

	//booking.Hotel = m.HotelRepository.GetFullInfo(booking.HotelId)
	booking.Hotel = m.HotelProviderContentAction.GetFullInfo(booking.HotelId)

	attractionDestinations := m.AttractionDestinationRepository.SearchByNameAndCountryCode(booking.Hotel.City, booking.Hotel.Country)

	if len(attractionDestinations) > 0 {
		booking.AttractionDestination = attractionDestinations[0]
	}

	booking.Hotel.HotelImages = booking.Hotel.GetDefaultImagesOrFirst()

	booking.CheckInFormat = booking.CheckIn.Format(utils.LayoutDDMMYYYY)
	booking.CheckOutFormat = booking.CheckOut.Format(utils.LayoutDDMMYYYY)

	booking.CheckInDisplay = booking.CheckIn.Format(utils.LayoutDD_Month_YYYY)
	booking.CheckOutDisplay = booking.CheckOut.Format(utils.LayoutDD_Month_YYYY)

	booking.RatePerNight = booking.GetPricePerNight() - booking.GetSurchargePerNight()
	booking.Nights = booking.GetLos()

	booking.NumOfRoomsDisplay = booking.GetNumRooms()
	booking.NumOfGuestsDisplay = booking.GetNumOfGuests()

	booking.IsConfirmedDisplay = booking.IsConfirmed()
	booking.CommissionForAdmin = booking.Commission

	booking.Details = ""

	booking.DisplayGstMessage, booking.GstMessage = m.GstAction.GenerateGstMessage(booking.GstType, booking.GstValue, booking.ProfileId)
}

func (m *ItineraryAction) PrepareTransferBooking(booking *repository.TransferBooking) {
	booking.DisplayGstMessage, booking.GstMessage = m.GstAction.GenerateGstMessage(booking.GstType, booking.GstValue, booking.ProfileId)
}

func (m *ItineraryAction) PrepareAttractionBooking(booking *repository.Booking) {

	booking.Details = ""

	booking.CheckInFormat = booking.CheckIn.Format(utils.LayoutDDMMYYYY)
	booking.CheckOutFormat = booking.CheckOut.Format(utils.LayoutDDMMYYYY)

	booking.CheckInDisplay = booking.CheckIn.Format(utils.LayoutDD_Month_YYYY)
	booking.CheckOutDisplay = booking.CheckOut.Format(utils.LayoutDD_Month_YYYY)
	booking.DisplayGstMessage, booking.GstMessage = m.GstAction.GenerateGstMessage(booking.GstType, booking.GstValue, booking.ProfileId)

	var attractionToClone = m.ProduceAttractionBookingToClone(booking)

	if attractionToClone != nil {
		booking.AttractionToCloneGeneric = attractionToClone.AttractionToClone
	}
}

func (m *ItineraryAction) PrepareAttractionBookingForAdmin(booking *repository.Booking) {

	booking.Details = ""

	booking.CheckInFormat = booking.CheckIn.Format(utils.LayoutDDMMYYYY)
	booking.CheckOutFormat = booking.CheckOut.Format(utils.LayoutDDMMYYYY)

	booking.CheckInDisplay = booking.CheckIn.Format(utils.LayoutDD_Month_YYYY)
	booking.CheckOutDisplay = booking.CheckOut.Format(utils.LayoutDD_Month_YYYY)

	booking.DisplayGstMessage, booking.GstMessage = m.GstAction.GenerateGstMessage(booking.GstType, booking.GstValue, booking.ProfileId)

	var attractionToClone = m.ProduceAttractionBookingToClone(booking)

	if attractionToClone != nil {
		booking.AttractionToCloneGeneric = attractionToClone.AttractionToClone
	}

	booking.CommissionForAdmin = booking.Commission
}

func (m *ItineraryAction) PrepareMultiTourBookingForAdmin(booking *repository.Booking) {

	booking.Details = ""
	booking.CheckInFormat = booking.CheckIn.Format(utils.LayoutDDMMYYYY)
	booking.CheckOutFormat = booking.CheckOut.Format(utils.LayoutDDMMYYYY)

	booking.CheckInDisplay = booking.CheckIn.Format(utils.LayoutDD_Month_YYYY)
	booking.CheckOutDisplay = booking.CheckOut.Format(utils.LayoutDD_Month_YYYY)

	booking.DisplayGstMessage, booking.GstMessage = m.GstAction.GenerateGstMessage(booking.GstType, booking.GstValue, booking.ProfileId)

	var multiTourToClone = m.ProduceMultiTourBookingToClone(booking)

	if multiTourToClone != nil {
		booking.MultiTourToCloneGeneric = multiTourToClone.MultiTourToClone
	}

	booking.CommissionForAdmin = booking.Commission
}

func (m *ItineraryAction) PrepareCarRentalBooking(booking *repository.Booking) {

	booking.Details = ""

	booking.CheckInFormat = booking.CheckIn.Format(utils.LayoutDDMMYYYY)
	booking.CheckOutFormat = booking.CheckOut.Format(utils.LayoutDDMMYYYY)

	booking.CheckInDisplay = booking.CheckIn.Format(utils.LayoutDD_Month_YYYY)
	booking.CheckOutDisplay = booking.CheckOut.Format(utils.LayoutDD_Month_YYYY)

	booking.DisplayGstMessage, booking.GstMessage = m.GstAction.GenerateGstMessage(booking.GstType, booking.GstValue, booking.ProfileId)

	var carRentalToClone = m.ProduceCarRentalBookingToClone(booking)

	if carRentalToClone != nil {
		booking.CarRentalToCloneGeneric = carRentalToClone.CarRentalToClone
	}
}

func (m *ItineraryAction) PrepareCarRentalBookingForAdmin(booking *repository.Booking) {

	booking.Details = ""

	booking.CheckInFormat = booking.CheckIn.Format(utils.LayoutDDMMYYYY)
	booking.CheckOutFormat = booking.CheckOut.Format(utils.LayoutDDMMYYYY)

	booking.CheckInDisplay = booking.CheckIn.Format(utils.LayoutDD_Month_YYYY)
	booking.CheckOutDisplay = booking.CheckOut.Format(utils.LayoutDD_Month_YYYY)

	booking.DisplayGstMessage, booking.GstMessage = m.GstAction.GenerateGstMessage(booking.GstType, booking.GstValue, booking.ProfileId)

	var carRentalToClone = m.ProduceCarRentalBookingToClone(booking)

	if carRentalToClone != nil {
		booking.CarRentalToCloneGeneric = carRentalToClone.CarRentalToClone
	}
	booking.CommissionForAdmin = booking.Commission
}

func (m *ItineraryAction) PrepareMultiTourBooking(booking *repository.Booking) {

	booking.Details = ""

	booking.CheckInFormat = booking.CheckIn.Format(utils.LayoutDDMMYYYY)
	booking.CheckOutFormat = booking.CheckOut.Format(utils.LayoutDDMMYYYY)

	booking.CheckInDisplay = booking.CheckIn.Format(utils.LayoutDD_Month_YYYY)
	booking.CheckOutDisplay = booking.CheckOut.Format(utils.LayoutDD_Month_YYYY)

	booking.DisplayGstMessage, booking.GstMessage = m.GstAction.GenerateGstMessage(booking.GstType, booking.GstValue, booking.ProfileId)

	var multitourToClone = m.ProduceMultiTourBookingToClone(booking)

	if multitourToClone != nil {
		booking.MultiTourToCloneGeneric = multitourToClone.MultiTourToClone
	}
}

/*
func (m *ItineraryAction) PopulateItineraryInfo(itinerary *repository.Itinerary, bookings []*repository.Booking) {

	var (
		firstCheckIn time.Time = time.Now().AddDate(1000, 0, 0)
		lastCheckOut time.Time

		numOfAvailableHotels int
		numOfHotels          int

		availableHotelNames    bytes.Buffer
		notAvailableHotelNames bytes.Buffer
	)

	for _, booking := range bookings {

		if !(booking.Status == repository.BookingStatusConfirmed || booking.Status == repository.BookingStatusItineraryDraft) {
			continue
		}

		if booking.CheckIn.Before(firstCheckIn) {
			firstCheckIn = booking.CheckIn
		}

		if booking.CheckOut.After(lastCheckOut) {
			lastCheckOut = booking.CheckOut
		}

		//itinerary.Total += booking.Total
		numOfHotels++
		if booking.ItineraryStatus == 0 {
			numOfAvailableHotels++

			availableHotelNames.WriteString(booking.BookingDetails.HotelName)
			availableHotelNames.WriteString("\n")
		} else {

			notAvailableHotelNames.WriteString(booking.BookingDetails.HotelName)
			notAvailableHotelNames.WriteString("\n")
		}
	}

	//itinerary.FirstCheckIn = firstCheckIn.Format(utils.LayoutDDMMYYYY)
	//itinerary.LastCheckOut = lastCheckOut.Format(utils.LayoutDDMMYYYY)

	if numOfAvailableHotels == numOfHotels {
		//itinerary.NumOfHotelsMsg = fmt.Sprintf("%d", numOfAvailableHotels)
		itinerary.HotelNames = availableHotelNames.String()
	} else {
		//itinerary.NumOfHotelsMsg = fmt.Sprintf("%d (%s are not available)", numOfAvailableHotels, notAvailableHotelNames.String())
		itinerary.HotelNames = fmt.Sprintf("%s (%s are not available)", availableHotelNames.String(), notAvailableHotelNames.String())
	}

}

*/
