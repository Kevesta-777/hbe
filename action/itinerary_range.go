package action

import (
	"encoding/json"
	"fmt"
	"roomres/action/attraction"
	"roomres/action/email"
	"roomres/action/gst"
	"roomres/action/hotelprovidercontent"
	"roomres/action/loyalty"
	"roomres/action/margin"
	"roomres/hbemodels"
	"roomres/hbemodels/commissionprovider"
	"roomres/hbemodels/models"
	"roomres/holidaytaxis"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"time"

	"github.com/go-errors/errors"
	uuid "github.com/satori/go.uuid"
	// . "github.com/ahmetb/go-linq"
)

type ItineraryRangeAction struct {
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
	HotelProviderContentAction *hotelprovidercontent.HotelProviderContentAction

	ItineraryRangeRepository        repository.IItineraryRangeRepository
	BookingRepository               repository.IBookingRepository
	BookingItineraryRepository      repository.IBookingItineraryRepository
	HotelRepository                 repository.IHotelRepository
	AgencyRepository                repository.IAgencyRepository
	UserRepository                  repository.IUserRepository
	HotelMappingRepository          repository.IHotelMappingRepository
	ProviderRepository              repository.IProviderRepository
	TransferBookingRepository       repository.ITransferBookingRepository
	TransferDestinationRepository   repository.ITransferDestinationRepository
	ProfileRepository               repository.IProfileRepository
	AffiliateProfileRepository      repository.IAffiliateProfileRepository
	ItineraryReportRepository       repository.IItineraryReportRepository
	BookingSupplierInfoRepository   repository.IBookingSupplierInfoRepository
	AttractionBookingRepository     repository.IAttractionBookingRepository
	AttractionDestinationRepository repository.IAttractionDestinationRepository
	HotelDescriptionRepository      repository.IHotelDescriptionRepository
	ExternalHashTableRepository     repository.IExternalHashTableRepository

	Log utils.ILog
}

func NewItineraryRangeAction(context *rrcontext.Context) *ItineraryRangeAction {
	htProfile := context.Profile.GetVariableValueOrEmpty(repository.HolidayTaxisSettingsEnum)

	return &ItineraryRangeAction{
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
		HotelProviderContentAction: hotelprovidercontent.NewHotelProviderContentAction(context),

		ItineraryRangeRepository:        context.RepositoryFactory.CreateItineraryRangeRepository(),
		BookingRepository:               context.RepositoryFactory.CreateBookingRepository(),
		BookingItineraryRepository:      context.RepositoryFactory.CreateBookingItineraryRepository(),
		HotelRepository:                 context.RepositoryFactory.CreateHotelRepository(),
		AgencyRepository:                context.RepositoryFactory.CreateAgencyRepository(),
		UserRepository:                  context.RepositoryFactory.CreateUserRepository(),
		HotelMappingRepository:          context.RepositoryFactory.CreateHotelMappingRepository(),
		ProviderRepository:              context.RepositoryFactory.CreateProviderRepository(),
		TransferBookingRepository:       context.RepositoryFactory.CreateTransferBookingRepository(),
		TransferDestinationRepository:   context.RepositoryFactory.CreateTransferDestinationRepository(),
		ProfileRepository:               context.RepositoryFactory.CreateProfileRepository(),
		AffiliateProfileRepository:      context.RepositoryFactory.CreateAffiliateProfileRepository(),
		ItineraryReportRepository:       context.RepositoryFactory.CreateItineraryReportRepository(),
		BookingSupplierInfoRepository:   context.RepositoryFactory.CreateBookingSupplierInfoRepository(),
		AttractionBookingRepository:     context.RepositoryFactory.CreateAttractionBookingRepository(),
		AttractionDestinationRepository: context.RepositoryFactory.CreateAttractionDestinationRepository(),
		HotelDescriptionRepository:      context.RepositoryFactory.CreateHotelDescriptionRepository(),
		ExternalHashTableRepository:     context.RepositoryFactory.CreateExternalHashTableRepository(),

		Log: context.Log,
	}
}

func (m *ItineraryRangeAction) CreateItineraryRange(request *model.RequestItineraryRangeCreate) (*model.ItineraryRange, error) {
	startDate, error := time.Parse("2006-01-02", request.StartDate)
	if error != nil {
		return nil, errors.New("Invalid start date")
	}

	if request.RangeContext == nil || request.RangeContext.RangeDays <= 0 {
		return nil, errors.New("Invalid range context")
	}

	//check template id is valid
	itinerary := m.BookingItineraryRepository.Get(request.ItineraryTemplateId)
	if itinerary == nil || itinerary.Status != repository.ItineraryStatusTemplate {
		return nil, errors.New("Invalid template id")
	}

	rangeRepo := m.ItineraryRangeRepository.Save(&repository.ItineraryRange{
		AgencyId:    request.AgencyId,
		UserId:      request.UserId,
		ItineraryId: request.ItineraryTemplateId,
		RangeDays:   request.RangeContext.RangeDays,
		StartDate:   startDate,
	})
	return m.ConvertRepositoryToModel(rangeRepo), nil
}

func (m *ItineraryRangeAction) StartItineraryRange(request *model.ItineraryRangeRequest) (*model.ItineraryRange, error) {
	startDate, error := time.Parse("2006-01-02", request.StartDate)
	if error != nil {
		return nil, errors.New("Invalid start date")
	}

	itinerary := m.BookingItineraryRepository.Get(request.Id)
	if itinerary == nil || itinerary.Status != repository.ItineraryStatusTemplate {
		return nil, errors.New("Invalid template id")
	}

	itineraryRange := m.ItineraryRangeRepository.GetByItinerary(itinerary.Id)
	if itineraryRange == nil {
		rangeRepo := m.ItineraryRangeRepository.Save(&repository.ItineraryRange{
			AgencyId:    itinerary.AgencyId,
			UserId:      itinerary.UserId,
			ItineraryId: itinerary.Id,
			RangeDays:   request.RangeDays,
			StartDate:   startDate,
			Frequency:   request.Frequency,
			//CollectedAt: time.Now().UTC(),
			Enabled: true,
		})
		return m.ConvertRepositoryToModel(rangeRepo), nil
	} else {
		itineraryRange.StartDate = startDate
		itineraryRange.Frequency = request.Frequency
		itineraryRange.Enabled = true
		m.ItineraryRangeRepository.Save(itineraryRange)
		return m.ConvertRepositoryToModel(itineraryRange), nil
	}
}

func (m *ItineraryRangeAction) StopItineraryRange(request *model.ItineraryRangeRequest) (*model.ItineraryRange, error) {
	itineraryRange := m.ItineraryRangeRepository.Get(request.ItineraryRangeId)
	itineraryRange.Enabled = false
	m.ItineraryRangeRepository.Save(itineraryRange)
	return m.ConvertRepositoryToModel(itineraryRange), nil
}

func (m *ItineraryRangeAction) RefreshItineraryRange(request *model.RequestItineraryRangeRefresh) (*model.ItineraryRange, error) {
	itineraryRangeRepo := m.ItineraryRangeRepository.Get(request.ItineraryRangeId)
	if itineraryRangeRepo == nil {
		return nil, errors.New("Invalid itinerary range id")
	}
	itineraryRangeDb, err := model.NewItineraryRangeDb(itineraryRangeRepo)
	if err != nil {
		return nil, err
	}
	availabilty := &model.ItineraryRangeAvailability{}

	//get itinerary
	itineraryId := itineraryRangeRepo.ItineraryId

	itinerary := m.ItineraryAction.LoadItineraryByStatus(itineraryId, []int{
		repository.BookingStatusConfirmed,
		repository.BookingStatusItineraryDraft,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusItineraryDeferred,
		repository.BookingStatusItineraryTemplate,
		repository.BookingStatusItineraryCustomerSubmitedSelection,
	})
	if itinerary == nil {
		return nil, errors.New("Invalid itinerary")
	}
	fmt.Println("0 - itinerary.Bookings", len(itinerary.Bookings))
	fmt.Println("0 - itinerary.TransferBookings", len(itinerary.TransferBookings))
	fmt.Println("0 - itinerary.AttractionBookings", len(itinerary.AttractionBookings))

	//refresh range availability
	err = m.Refresh(itineraryId, itineraryRangeRepo, availabilty)
	if err != nil {
		return nil, err
	}

	itineraryRangeDb.Avaialbility = availabilty
	itineraryRangeDb.UpdateAvailabilityData()
	itineraryRangeRepo = m.ItineraryRangeRepository.Save(itineraryRangeRepo)
	return m.ConvertRepositoryToModel(itineraryRangeRepo), nil
}

func (m *ItineraryRangeAction) RefreshItineraryRanges() error {
	itineraryRanges := m.ItineraryRangeRepository.GetEnabledItineraryRanges()

	if len(itineraryRanges) > 0 {
		for _, itineraryRangeRepo := range itineraryRanges {
			itineraryRangeDb, err := model.NewItineraryRangeDb(itineraryRangeRepo)
			if err != nil {
				return err
			}
			availabilty := &model.ItineraryRangeAvailability{}

			//get itinerary
			itineraryId := itineraryRangeRepo.ItineraryId

			itinerary := m.ItineraryAction.LoadItineraryByStatus(itineraryId, []int{
				repository.BookingStatusConfirmed,
				repository.BookingStatusItineraryDraft,
				repository.BookingStatusItineraryHold,
				repository.BookingStatusItineraryDeferred,
				repository.BookingStatusItineraryTemplate,
				repository.BookingStatusItineraryCustomerSubmitedSelection,
			})
			if itinerary == nil {
				return errors.New("Invalid itinerary")
			}
			fmt.Println("0 - itinerary.Bookings", len(itinerary.Bookings))
			fmt.Println("0 - itinerary.TransferBookings", len(itinerary.TransferBookings))
			fmt.Println("0 - itinerary.AttractionBookings", len(itinerary.AttractionBookings))

			//refresh range availability
			err = m.Refresh(itineraryId, itineraryRangeRepo, availabilty)
			if err != nil {
				return err
			}

			itineraryRangeDb.Avaialbility = availabilty
			itineraryRangeDb.UpdateAvailabilityData()
			itineraryRangeRepo.CollectedAt = time.Now()
			itineraryRangeRepo = m.ItineraryRangeRepository.Save(itineraryRangeRepo)
		}
	}

	return nil
}

func (m *ItineraryRangeAction) ConvertRepositoryToModel(data *repository.ItineraryRange) *model.ItineraryRange {
	itineraryRangeDb, err := model.NewItineraryRangeDb(data)
	if err != nil {
		return nil
	}

	result := &model.ItineraryRange{
		Id:           data.Id,
		AgencyId:     data.AgencyId,
		UserId:       data.UserId,
		ItineraryId:  data.ItineraryId,
		RangeDays:    data.RangeDays,
		StartDate:    data.StartDate.Format("2006-01-02"),
		Availability: itineraryRangeDb.Avaialbility,
		Frequency:    data.Frequency,
		Enabled:      data.Enabled,
	}

	return result
}

func (m *ItineraryRangeAction) Refresh(itineraryId int, itineraryRangeRepo *repository.ItineraryRange, availability *model.ItineraryRangeAvailability) error {
	requests := []*model.RequestItineraryRangeAvailability{}
	for i := 0; i < itineraryRangeRepo.RangeDays; i++ {
		startDate := itineraryRangeRepo.StartDate.AddDate(0, 0, i)

		// itineraryStr, _ := json.Marshal(itinerary)
		// var clonedItinerary repository.Itinerary
		// json.Unmarshal(itineraryStr, &clonedItinerary)
		requests = append(requests, &model.RequestItineraryRangeAvailability{
			StartDate:   startDate,
			AgencyId:    itineraryRangeRepo.AgencyId,
			UserId:      itineraryRangeRepo.UserId,
			ItineraryId: itineraryId,
			Index:       i,
		})
	}

	results := m.SendGetAvailabilityRequests(requests)

	availability.StartDate = itineraryRangeRepo.StartDate.Format("2006-01-02")
	availability.Range = results

	return nil
}

func (m *ItineraryRangeAction) SendGetAvailabilityRequests(requests []*model.RequestItineraryRangeAvailability) map[int]*model.ItineraryRangeAvailabilityItem {
	closableChannel := utils.NewClosableChannel()

	responses := map[int]*model.ItineraryRangeAvailabilityItem{}

	var i int = 0
	var maxBatches int = 3

	if len(requests) < maxBatches {
		maxBatches = len(requests)
	}
	for i < maxBatches {
		go m.SendGetAvailabilityChannel(closableChannel, requests[i])
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = 60

	for len(responses) < len(requests) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			if response != nil {
				respWithIndex := response.(*model.ItineraryRangeAvailabilityItemWithIndex)
				responses[respWithIndex.Index] = respWithIndex.Item
			}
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
			go m.SendGetAvailabilityChannel(closableChannel, requests[i])
			i++
		}
	}

	return responses
}
func (m *ItineraryRangeAction) SendGetAvailabilityChannel(closableChannel *utils.ClosableChannel, request *model.RequestItineraryRangeAvailability) {

	defer func() {
		if err := recover(); err != nil {
			m.Log.LogEvent(utils.EventTypeError,
				fmt.Sprintf("SendGetAvailabilityChannel[%d, %s]", request.ItineraryId, request.StartDate.Format("2006-01-02")),
				fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
			)

			closableChannel.Execute(func(channel chan interface{}) {
				channel <- &model.ItineraryRangeAvailabilityItemWithIndex{
					Item: &model.ItineraryRangeAvailabilityItem{
						Availability: 0,
						Price:        0,
						Commission:   0,
					},
					Index: request.Index,
				}
			})
		}
	}()

	//get availability item
	itinerary := m.ItineraryAction.LoadItineraryByStatus(request.ItineraryId, []int{
		repository.BookingStatusConfirmed,
		repository.BookingStatusItineraryDraft,
		repository.BookingStatusItineraryHold,
		repository.BookingStatusItineraryDeferred,
		repository.BookingStatusItineraryTemplate,
		repository.BookingStatusItineraryCustomerSubmitedSelection,
	})

	oldStartDate := itinerary.FirstCheckIn.Time
	diffDate := request.StartDate.Sub(oldStartDate)

	fmt.Println("itinerary.Bookings", len(itinerary.Bookings))
	fmt.Println("itinerary.TransferBookings", len(itinerary.TransferBookings))
	fmt.Println("itinerary.AttractionBookings", len(itinerary.AttractionBookings))
	bookings := m.RefreshHotelBookings(itinerary.Bookings, diffDate)
	transfers := m.RefreshTransferBookings(itinerary.TransferBookings, diffDate)
	attractions := m.RefreshAttractionBookings(itinerary.AttractionBookings, diffDate)

	var Availability int = 1
	var Price float32 = 0
	var Commission float32 = 0
	ItineraryRangeBooking := map[int]*model.ItineraryRangeBooking{}

	if len(bookings) > 0 {
		for _, booking := range bookings {
			ItineraryRangeBooking[booking.BookingId] = booking
			if booking.Availability == 0 {
				Availability = 0
				Price = 0
				Commission = 0
			} else {
				if Availability == 1 {
					Price += booking.Price
					Commission += booking.Commission
				}
			}
		}
	}

	if len(transfers) > 0 {
		for _, booking := range transfers {
			ItineraryRangeBooking[booking.BookingId] = booking
			if booking.Availability == 0 {
				Availability = 0
				Price = 0
				Commission = 0
			} else {
				if Availability == 1 {
					Price += booking.Price
					Commission += booking.Commission
				}
			}
		}
	}

	if len(attractions) > 0 {
		for _, booking := range attractions {
			ItineraryRangeBooking[booking.BookingId] = booking
			if booking.Availability == 0 {
				Availability = 0
				Price = 0
				Commission = 0
			} else {
				if Availability == 1 {
					Price += booking.Price
					Commission += booking.Commission
				}
			}
		}
	}

	ret := &model.ItineraryRangeAvailabilityItem{
		Availability: Availability,
		Price:        Price,
		Commission:   Commission,
		Bookings:     ItineraryRangeBooking,
	}

	closableChannel.Execute(func(channel chan interface{}) {
		channel <- &model.ItineraryRangeAvailabilityItemWithIndex{
			Item:  ret,
			Index: request.Index,
		}
	})
}

func (m *ItineraryRangeAction) RefreshHotelBookings(bookings []*repository.Booking, diffDate time.Duration) []*model.ItineraryRangeBooking {
	responses := []*model.ItineraryRangeBooking{}

	closableChannel := utils.NewClosableChannel()
	var i int = 0
	var maxBatches int = 3

	if len(bookings) < maxBatches {
		maxBatches = len(bookings)
	}

	for i < maxBatches {
		go m.RefreshHotelBookinglRequestChannel(closableChannel, bookings[i], diffDate)
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = 10000

	for len(responses) < len(bookings) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			{
				if response != nil {
					responses = append(responses, response.(*model.ItineraryRangeBooking))
				} else {
					responses = append(responses, &model.ItineraryRangeBooking{
						Availability: 0,
						Price:        0,
						Commission:   0,
					})
				}
			}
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

		if i < len(bookings) {
			go m.RefreshHotelBookinglRequestChannel(closableChannel, bookings[i], diffDate)
			i++
		}
	}

	return responses
}

func (m *ItineraryRangeAction) RefreshHotelBookinglRequestChannel(closableChannel *utils.ClosableChannel, booking *repository.Booking, diffDate time.Duration) {
	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- &model.ItineraryRangeBooking{
					BookingId:    booking.BookingId,
					Availability: 0,
					Price:        0,
					Commission:   0,
				}
			})
		}
	}()

	booking.CheckIn = booking.CheckIn.Add(diffDate)
	booking.CheckOut = booking.CheckOut.Add(diffDate)
	availability := m.RefreshBooking(booking)

	closableChannel.Execute(func(channel chan interface{}) {
		if availability {
			channel <- &model.ItineraryRangeBooking{
				BookingId:    booking.BookingId,
				Availability: 1,
				Price:        booking.Total,
				Commission:   booking.CommissionPayout,
			}
		} else {
			channel <- &model.ItineraryRangeBooking{
				BookingId:    booking.BookingId,
				Availability: 0,
				Price:        0,
				Commission:   0,
			}
		}
	})
}

func (m *ItineraryRangeAction) RefreshBooking(booking *repository.Booking) bool {
	logScope := m.Log.StartLogScope(utils.LogScopeRef{})

	request := m.ItineraryAction.GenerateHbeRequest(booking)

	request.Check = true

	if request == nil {
		logScope.LogEvent(utils.EventTypeError, "RefreshBooking - GenerateHbeRequest", fmt.Sprintf("%s", "error"))
		return false
	}
	logScope.LogEvent(utils.EventTypeInfo1, "RefreshBooking - request", fmt.Sprintf("%v", *request))

	guid := uuid.Must(uuid.NewV4())
	request.SessionId = fmt.Sprintf("%s", guid)
	if m.Context.Request != nil {
		request.IpAddress = m.Context.Request.Header.Get("X-Forwarded-For")
		request.UserAgent = m.Context.Request.Header.Get("User-Agent")
	}

	response := m.HbeClient.SearchRequest(request)

	if len(response.ErrorMessages) > 0 {
		for _, error := range response.ErrorMessages {
			logScope.LogEvent(utils.EventTypeError, "RefreshBooking - SearchRequest error", fmt.Sprintf("%s %s", error.Code, error.Message))
		}
		booking.Status = repository.BookingStatusItineraryDraftUnavailable

		return false
	}
	logScope.LogEvent(utils.EventTypeInfo1, "RefreshBooking - Search Response", fmt.Sprintf("%v", *response))

	return m.RecalcBooking(booking, response)
}

func (m *ItineraryRangeAction) RecalcBooking(booking *repository.Booking, hbeResponse *models.HotelSearchResponse) bool {
	if len(hbeResponse.Hotels) == 0 {
		fmt.Print("not hotels found ")

		booking.Status = repository.BookingStatusItineraryDraftUnavailable

		return false
	}

	if len(hbeResponse.Hotels) == 0 || len(hbeResponse.Hotels[0].RoomTypes) == 0 {

		booking.Status = repository.BookingStatusItineraryDraftUnavailable

		return false
	}

	hbeHotel := hbeResponse.Hotels[0]
	hbeRoomType := hbeHotel.RoomTypes[0]

	netRate := hbeRoomType.Rate.Total + hbeRoomType.Rate.SurchargeTotal
	grossProfitOnline := hbeRoomType.Rate.GrossProfitOnline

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

	return true
}

func (m *ItineraryRangeAction) RefreshTransferBookings(bookings []*repository.TransferBooking, diffDate time.Duration) []*model.ItineraryRangeBooking {
	responses := []*model.ItineraryRangeBooking{}

	closableChannel := utils.NewClosableChannel()
	var i int = 0
	var maxBatches int = 3

	if len(bookings) < maxBatches {
		maxBatches = len(bookings)
	}

	for i < maxBatches {
		go m.RefreshTransferBookinglRequestChannel(closableChannel, bookings[i], diffDate)
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = 10000

	for len(responses) < len(bookings) {

		remaining := float64(smartTimeout) - totalTime.Seconds()
		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			{
				if response != nil {
					responses = append(responses, response.(*model.ItineraryRangeBooking))
				} else {
					responses = append(responses, &model.ItineraryRangeBooking{
						Availability: 0,
						Price:        0,
						Commission:   0,
					})
				}
			}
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

		if i < len(bookings) {
			go m.RefreshTransferBookinglRequestChannel(closableChannel, bookings[i], duration)
			i++
		}
	}

	return responses
}

func (m *ItineraryRangeAction) RefreshTransferBookinglRequestChannel(closableChannel *utils.ClosableChannel, booking *repository.TransferBooking, diffDate time.Duration) {
	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- &model.ItineraryRangeBooking{
					BookingId:    booking.Id,
					Availability: 0,
					Price:        0,
					Commission:   0,
				}
			})
		}
	}()

	availability := m.RefreshTransferBooking(booking, diffDate)

	closableChannel.Execute(func(channel chan interface{}) {
		if availability {
			channel <- &model.ItineraryRangeBooking{
				BookingId:    booking.Id,
				Availability: 1,
				Price:        booking.TotalPrice,
				Commission:   booking.CommissionPayout,
			}
		} else {
			channel <- &model.ItineraryRangeBooking{
				BookingId:    booking.Id,
				Availability: 0,
				Price:        0,
				Commission:   0,
			}
		}
	})
}

func (m *ItineraryRangeAction) RefreshTransferBooking(booking *repository.TransferBooking, diffDate time.Duration) bool {

	flexibleCommissionProvider := commissionprovider.NewFlexibleCommissionProvider(
		booking.ProfileId,
		HolidayTaxisProviderId,
		booking.AffiliateProfileId,
		booking.AgencyId,
		m.Context.RepositoryFactory,
	)
	flexibleCommissionProvider.ReloadCommissions()

	transferBookingDetail := &model.TransferDetails{}
	err := json.Unmarshal([]byte(booking.DetailsJson), &transferBookingDetail)
	if err != nil {
		return false
	}
	request := transferBookingDetail.BookingRequest

	if request == nil {
		return false
	}

	transfer := request.Request.Transfers[0]
	fromTime := ""
	if transfer.FromDetails.Flight != nil {
		fromTime = transfer.FromDetails.Flight.ArrivalDateTime
	} else if transfer.FromDetails.Cruise != nil {
		fromTime = transfer.FromDetails.Cruise.ArrivalDateTime

		if transfer.ToDetails.Flight != nil {

			fromTime = transfer.ToDetails.Flight.DepartureDateTime
		}

	} else {

		if transfer.ToDetails.Flight != nil {

			fromTime = transfer.ToDetails.Flight.DepartureDateTime

		} else if transfer.ToDetails.Cruise != nil {

			fromTime = transfer.ToDetails.Cruise.DepartureDateTime
		}

		//fromTime = transfer.FromDetails.Accommodation.PickupDateTime
	}

	_fromTime, _ := time.Parse("2006-01-02T15:04:05", fromTime)
	ToCode2 := ""
	FromCode2 := ""
	if transfer.FromDetails.CodeType == "PRT" {
		//fetch code2 from destination
		transferDestination := m.TransferDestinationRepository.GetTransferResortByAirportCode(transfer.FromDetails.Code)
		if transferDestination != nil {
			FromCode2 = transferDestination.Code
		}
		//fetch code2 from destination
		transferDestination = m.TransferDestinationRepository.GetTransferDestinationByGeoCode(transfer.ToDetails.Code, transfer.ToDetails.CodeType)
		if transferDestination != nil {
			ToCode2 = transferDestination.Code
		}
	}

	transferSearchRequest := &model.TransferSearchRequest{
		FromType:   transfer.FromDetails.CodeType,
		FromCode:   transfer.FromDetails.Code,
		ToType:     transfer.ToDetails.CodeType,
		ToCode:     transfer.ToDetails.Code,
		ToCode2:    ToCode2,
		FromCode2:  FromCode2,
		TravelTime: _fromTime.Add(diffDate).Format("2006-01-02T15:04:05"),
		Adults:     transfer.NoAdults,
		Children:   transfer.NoChildren,
		Infants:    transfer.NoInfants,
		IsReturn:   false,
	}

	transferAction := NewTransferAction(m.Context)
	searchResponse := transferAction.SearchTransfer(transferSearchRequest)

	if searchResponse.Travelling == nil || searchResponse.Travelling.Products == nil {
		return false
	}

	products := searchResponse.Travelling.Products
	productId := transfer.ProductId

	//find a product

	var product *model.Product = nil
	for _, prod := range products {
		if prod.General.ProductId == productId {
			product = prod
			break
		}
	}
	if product == nil {
		return false
	}

	var ref model.ProductRef
	refTxt, _ := utils.DecryptText(product.ProductRef)
	json.Unmarshal([]byte(refTxt), &ref)

	//check if there exists update
	if utils.ConvertStringToFloat32(ref.ProviderTotal) != booking.ProviderTotal {
		//update prices

		booking.ProviderTotal = utils.ConvertStringToFloat32(ref.ProviderTotal)

		booking.TotalPrice = utils.ConvertStringToFloat32(product.Pricing.Price)
		booking.CarbonOffset = utils.ConvertStringToFloat32(product.Pricing.CarbonOffset)

		commissionPayout := flexibleCommissionProvider.CalculateUserMargin(booking.ProviderTotal)
		commissionCompany := flexibleCommissionProvider.CalculateCompanyMargin(booking.ProviderTotal)

		booking.CommissionPayout = commissionPayout
		booking.CommissionCompany = commissionCompany

		//update detailed json
		request.Request.Pricing.SalePrice = ref.ProviderTotal
		request.Request.Ref = product.ProductRef
		transfer.Saleprice = ref.ProviderTotal
	}

	return true
}

func (m *ItineraryRangeAction) RefreshAttractionBookings(bookings []*repository.Booking, diffDate time.Duration) []*model.ItineraryRangeBooking {
	responses := []*model.ItineraryRangeBooking{}

	closableChannel := utils.NewClosableChannel()
	var i int = 0
	var maxBatches int = 30

	if len(bookings) < maxBatches {
		maxBatches = len(bookings)
	}

	for i < maxBatches {
		go m.RefreshAttractionBookinglRequestChannel(closableChannel, bookings[i], diffDate)
		i++
	}

	var totalTime time.Duration

	var smartTimeout int = 30

	for len(responses) < len(bookings) {

		remaining := float64(smartTimeout) - totalTime.Seconds()

		if remaining < 0 {
			remaining = 0
		}

		time1 := time.Now()

		select {
		case response := <-closableChannel.Channel:
			{
				if response != nil {
					responses = append(responses, response.(*model.ItineraryRangeBooking))
				} else {
					responses = append(responses, &model.ItineraryRangeBooking{
						Availability: 0,
						Price:        0,
						Commission:   0,
					})
				}
			}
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

		if i < len(bookings) {
			go m.RefreshAttractionBookinglRequestChannel(closableChannel, bookings[i], diffDate)
			i++
		}
	}

	return responses
}

func (m *ItineraryRangeAction) RefreshAttractionBookinglRequestChannel(closableChannel *utils.ClosableChannel, booking *repository.Booking, diffDate time.Duration) {
	defer func() {
		if err := recover(); err != nil {
			closableChannel.Execute(func(channel chan interface{}) {
				channel <- &model.ItineraryRangeBooking{
					BookingId:    booking.BookingId,
					Availability: 0,
					Price:        0,
					Commission:   0,
				}
			})
		}
	}()
	availability := m.RefreshAttractionBooking(booking, diffDate)

	closableChannel.Execute(func(channel chan interface{}) {
		if availability {
			channel <- &model.ItineraryRangeBooking{
				BookingId:    booking.BookingId,
				Availability: 1,
				Price:        booking.Total,
				Commission:   booking.CommissionPayout,
			}
		} else {
			channel <- &model.ItineraryRangeBooking{
				BookingId:    booking.BookingId,
				Availability: 0,
				Price:        0,
				Commission:   0,
			}
		}
	})
}

func (m *ItineraryRangeAction) RefreshAttractionBooking(booking *repository.Booking, diffDate time.Duration) bool {

	attractionBookingDb, err := model.NewAttractionBookingDbFromBooking(booking)

	if err != nil || attractionBookingDb.Details.BookingRequest == nil {
		return false
	}

	bookingRequest := attractionBookingDb.Details.BookingRequest

	fromTime, _ := time.Parse("2006-01-02", bookingRequest.From)
	toTime, _ := time.Parse("2006-01-02", bookingRequest.To)

	if bookingRequest.From == bookingRequest.To {
		toTime = fromTime.AddDate(0, 0, 1)
	}

	fromTime = fromTime.Add(diffDate)
	toTime = toTime.Add(diffDate)

	attractionDetailRequest := &model.AttractionDetailRequest{
		From: fromTime.Format("2006-01-02"),
		To:   toTime.Format("2006-01-02"),

		ActivityCode: bookingRequest.ActivityCode,
		ModalityCode: bookingRequest.ModalityCode,
		Paxes:        bookingRequest.Paxes,
	}

	detailResponse := m.AttractionAction.GetDetailActivity(attractionDetailRequest)

	if detailResponse == nil || detailResponse.Error != nil || detailResponse.Result == nil {
		return false
	}

	attractionBookingDb.Details.ActivityDetail = detailResponse.Result
	attractionBookingDb.Details.Errors = detailResponse.Error

	modality := detailResponse.Result.Modalities[0]

	totalAmount := modality.Rates[0].RateDetails[0].TotalProviderAmount

	//check if there exists update
	//if totalAmount.Amount != booking.TotalPrice {

	//update prices

	marginOutput := m.MarginAction.CalculateMargins(&margin.MarginInput{
		ProfileId:          booking.ProfileId,
		ProviderId:         booking.ProviderId,
		AffiliateProfileId: booking.AffiliateProfileId,
		AgencyId:           booking.AgencyId,
		UserId:             booking.UserId,
		StrategyGroupId:    booking.StrategyGroupId,
		ProviderCost:       totalAmount.Amount,
		GrossProfitOnline:  0.0,
	})

	booking.ProviderTotal = totalAmount.Amount
	booking.Total = marginOutput.SellRate
	booking.Commission = marginOutput.Commission
	booking.CommissionPayout = marginOutput.CommissionPayout
	booking.CommissionRr = marginOutput.CommissionCompany

	return true
}
