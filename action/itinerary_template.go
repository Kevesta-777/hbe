package action

import (
	"fmt"
	"roomres/action/attraction"
	"roomres/action/email"
	"roomres/action/gst"
	"roomres/action/hotelprovidercontent"
	"roomres/action/loyalty"
	"roomres/action/margin"
	"roomres/hbemodels"
	"roomres/holidaytaxis"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strings"
)

type ItineraryTemplateAction struct {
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
	HotelProviderContentAction *hotelprovidercontent.HotelProviderContentAction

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
	MetaRepository                  repository.IMetaRepository

	Log utils.ILog
}

func NewItineraryTemplateAction(context *rrcontext.Context) *ItineraryTemplateAction {
	htProfile := context.Profile.GetVariableValueOrEmpty(repository.HolidayTaxisSettingsEnum)

	return &ItineraryTemplateAction{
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
		HotelProviderContentAction: hotelprovidercontent.NewHotelProviderContentAction(context),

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
		MetaRepository:                  context.RepositoryFactory.CreateMetaRepository(),

		Log: context.Log,
	}
}

func (m *ItineraryTemplateAction) CreateTemplateItinerary(request *model.ItineraryTemplateRequest) (*repository.Itinerary, error) {
	itinerary := m.BookingItineraryRepository.Get(request.ItineraryId)

	err, itinerary := m.MetaRepository.CopyItinerary(itinerary.Id, request.TemplateName)
	if err != nil {
		fmt.Println("error", err)
	}

	// itinerary := m.LoadItineraryByStatus(request.ItineraryId, []int{
	// 	repository.BookingStatusConfirmed,
	// 	repository.BookingStatusItineraryDraft,
	// 	repository.BookingStatusItineraryHold,
	// 	repository.BookingStatusItineraryDeferred,
	// })

	// bookings := itinerary.Bookings
	// transfers := itinerary.TransferBookings
	// attractions := itinerary.AttractionBookings

	// itinerary.Id = 0
	// itinerary.Status = repository.ItineraryStatusTemplate

	// m.BookingItineraryRepository.Save(itinerary)
	// itinerary.Code = fmt.Sprintf("%s%d",
	// 	itinerary.Code[0:2],
	// 	itinerary.Id)

	// m.BookingItineraryRepository.Save(itinerary)

	// if !m.CreateHotelsForItineraryTemplate(itinerary, bookings) {
	// 	return nil, nil
	// }

	// if !m.CreateTransfersForItineraryTemplate(itinerary, transfers) {
	// 	return nil, nil
	// }

	// if !m.CreateAttractionsForItineraryTemplate(itinerary, attractions) {
	// 	return nil, nil
	// }

	// m.RefreshItineraryByItineraryId(itinerary.Id)
	// m.RecalculateItineraryById(itinerary.Id)
	return itinerary, nil
}

func (m *ItineraryTemplateAction) FinalizeTemplateItinerary(request *model.ItineraryTemplateRequest) (*repository.Itinerary, error) {
	itinerary := m.BookingItineraryRepository.Get(request.ItineraryId)

	itinerary.Status = repository.ItineraryStatusTemplate
	itinerary.Code = strings.ToUpper(request.TemplateName)

	m.BookingItineraryRepository.Save(itinerary)
	m.BookingItineraryRepository.UpdateBookingStatusByItineraryId(request.ItineraryId, repository.ItineraryStatusTemplate)

	return itinerary, nil
}

func (m *ItineraryTemplateAction) CheckTemplateName(request *model.RequestTemplateNameCheck) bool {
	return m.BookingItineraryRepository.CheckTemplateName(request.TemplateName, request.AgencyId)
}

func (m *ItineraryTemplateAction) CreateHotelsForItineraryTemplate(itinerary *repository.Itinerary, oldBookings []*repository.Booking) bool {

	if oldBookings != nil {
		for _, booking := range oldBookings {
			oldId := booking.BookingId

			booking.BookingId = 0
			booking.OriginalBookingId.Valid = true
			booking.OriginalBookingId.Int64 = int64(oldId)
			booking.UserId = m.Context.User.Id
			booking.AgencyId = m.Context.Agency.Id
			booking.ProfileId = m.Context.Profile.Id
			booking.AffiliateProfileId = m.Context.Agency.AffiliateProfileId
			booking.ItineraryId = itinerary.Id
			booking.BookingGroupCode = itinerary.Code
			booking.Email = m.Context.Agency.Email
			booking.Status = 100
			booking.ProviderBookingRef = ""

			booking.PaidAt = utils.NullTime{Valid: false}
			booking.PaymentRef = ""

			//create hotel booking
			m.BookingRepository.Save(booking)
		}
	}

	return true
}

func (m *ItineraryTemplateAction) CreateTransfersForItineraryTemplate(itinerary *repository.Itinerary, oldBookings []*repository.TransferBooking) bool {

	if oldBookings != nil {
		for _, transferBooking := range oldBookings {
			oldId := transferBooking.Id

			transferBooking.Id = 0
			transferBooking.OriginalBookingId.Valid = true
			transferBooking.OriginalBookingId.Int64 = int64(oldId)
			transferBooking.UserId = m.Context.User.Id
			transferBooking.AgencyId = m.Context.Agency.Id
			transferBooking.ProfileId = m.Context.Profile.Id
			transferBooking.AffiliateProfileId = m.Context.Agency.AffiliateProfileId
			transferBooking.ItineraryId = itinerary.Id
			transferBooking.ItineraryCode = itinerary.Code
			transferBooking.Status = 100
			transferBooking.BookingReference = ""

			transferBooking.PaidAt = utils.NullTime{Valid: false}
			transferBooking.PaymentRef = ""

			//create transfer booking
			m.TransferBookingRepository.Save(transferBooking)
		}
	}

	return true
}

func (m *ItineraryTemplateAction) CreateAttractionsForItineraryTemplate(itinerary *repository.Itinerary, oldBookings []*repository.Booking) bool {

	if oldBookings != nil {
		for _, booking := range oldBookings {

			oldId := booking.BookingId

			activityDb, err := model.NewAttractionBookingDbFromBooking(booking)

			if err != nil {
				return false
			}

			booking.BookingId = 0
			booking.OriginalBookingId.Valid = true
			booking.OriginalBookingId.Int64 = int64(oldId)
			booking.UserId = m.Context.User.Id
			booking.AgencyId = m.Context.Agency.Id
			booking.ProfileId = m.Context.Profile.Id
			booking.AffiliateProfileId = m.Context.Agency.AffiliateProfileId
			booking.ItineraryId = itinerary.Id
			activityDb.Details.BookingRequest.ItineraryId = itinerary.Id
			booking.BookingGroupCode = itinerary.Code
			booking.Email = m.Context.Agency.Email
			booking.Status = 100
			booking.ProviderBookingRef = ""

			booking.PaidAt = utils.NullTime{Valid: false}
			booking.PaymentRef = ""

			activityDb.Details.ConfirmationRequest = nil
			activityDb.Details.ConfirmationResponse = nil
			activityDb.Details.CancellationResponse = nil

			activityDb.UpdateAttractionDetailsBookingData()

			//create attraction booking
			m.BookingRepository.Save(booking)
		}

	}

	return true
}
