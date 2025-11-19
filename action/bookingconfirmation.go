package action

import (
	"fmt"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-errors/errors"
)

func (m *ItineraryAction) ExecuteBookingConfirm(bookingRequest *model.BookingConfirmationRequest) *model.BookingConfirmationResponse {

	user := m.UserRepository.Get(bookingRequest.UserId)
	agency := m.AgencyRepository.Get(bookingRequest.AgencyId)
	hotel := m.HotelRepository.Get(bookingRequest.HotelId)

	booking := &repository.Booking{
		Status:        repository.BookingStatusItineraryDraft,
		ProductTypeId: repository.ProductTypeIdHotel,
	}

	booking.UserId = bookingRequest.UserId
	booking.AgencyId = bookingRequest.AgencyId
	booking.HotelId = bookingRequest.HotelId
	booking.ProviderId = bookingRequest.ProviderId

	booking.ProviderBookingRef = ""
	booking.Email = user.Email
	mainGuest := bookingRequest.Rooms[0].Guests[0]
	booking.CustomerName = fmt.Sprintf("%s %s", mainGuest.FirstName, mainGuest.LastName)

	booking.CheckIn, _ = utils.ConvertDDMMYYYYToDate(bookingRequest.DateFrom)
	booking.CheckOut, _ = utils.ConvertDDMMYYYYToDate(bookingRequest.DateTo)

	booking.Total = bookingRequest.Total
	booking.GuestTotalPrice = bookingRequest.Total

	booking.ProfileId = agency.ProfileId
	booking.AffiliateProfileId = agency.AffiliateProfileId

	booking.SpecialRequest = bookingRequest.SpecialRequest

	currentUtcTime := time.Now().UTC()
	booking.CreatedAt = currentUtcTime
	booking.UpdatedAt = currentUtcTime

	bookingDetails := &repository.BookingDetails{}

	bookingDetails.HotelName = hotel.Name
	bookingDetails.HotelAddress = hotel.FullAddress() //fmt.Sprintf("%s %s", hotel.Address1, hotel.Address2)
	bookingDetails.Title = mainGuest.Title
	bookingDetails.Firstname = strings.Trim(mainGuest.FirstName, " ")
	bookingDetails.Lastname = strings.Trim(mainGuest.LastName, " ")
	bookingDetails.RoomId = bookingRequest.RoomId
	bookingDetails.RoomRateCode = bookingRequest.RoomRateCode
	bookingDetails.BookingEmail = user.Email

	if booking.ProviderId == 1 || booking.ProviderId == 5 {
		bookingDetails.RoomRateCode = fmt.Sprintf("%s|%s", bookingRequest.RoomId, bookingRequest.RoomRateCode)
		bookingDetails.BookingEmail = "bookings@room-res.com" //user.Email
	}

	if booking.ProviderId == 18 || booking.ProviderId == 19 {
		bookingDetails.BookingEmail = "bookings@room-res.com" //user.Email
	}

	bookingDetails.RoomNRF = false
	bookingDetails.RoomPromo = false
	//bookingDetails.Surcharges =
	//bookingDetails.HotelFees =
	bookingDetails.FreeCancellation = ""
	bookingDetails.CancelReason = ""
	bookingDetails.PendingReason = ""
	bookingDetails.FailedReason = ""
	bookingDetails.HotelNotes = ""
	bookingDetails.ProviderBooking = nil
	bookingDetails.EanAffiliateConfirmationId = ""
	//bookingDetails.Balance = 0.0
	//bookingDetails.PaymentSource = ""

	bookingDetails.Rooms = m.GetBookingRooms(bookingRequest.Rooms)

	booking.BookingDetails = bookingDetails

	booking = m.BookingRepository.Save(booking)

	//strip payment
	//Charge payment
	var paymentMethod *repository.PaymentMethod

	var err error
	paymentMethod, err = m.PaymentAction.CreatePaymentMethodWithStripe(bookingRequest.AgencyId, bookingRequest.Token)

	if err != nil {

		m.Context.Log.LogEvent(utils.EventTypeError,
			fmt.Sprintf("Stripe Payment Method Creation Error Itinerary %d token:%s", booking.BookingId, bookingRequest.Token),
			fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
		)

		return nil
	}

	if m.Context.Agency.AgencySettingsParams.SaveCC {
		m.PaymentAction.RegisterPaymentMethod(m.Context.User, paymentMethod)
	}

	preparedBookingCode := utils.ConvertIntToString(booking.BookingId)
	//statementDescription := m.GenerateStatementDescription("Room-Res.com", "ID", preparedBookingCode)
	statementDescription, statementSuffix := utils.GenerateStatementDescriptionAndSuffix("Room-Res.com", "ID", preparedBookingCode)
	userTransaction := m.UserTransactionAction.Charge(&model.UserTransactionRequest{
		AgencyId: bookingRequest.AgencyId,
		UserId:   bookingRequest.UserId,

		TotalAmount: bookingRequest.Total,
		PointsToUse: bookingRequest.PointsToUse,

		Items: func() []*model.UserTransactionItem {

			items := []*model.UserTransactionItem{}

			items = append(items, &model.UserTransactionItem{

				ObjectType: repository.UserTransactionObjectTypeBooking,
				ObjectId:   booking.BookingId,

				Amount: booking.Total,
			})

			return items
		}(),
	})

	chargeToken, err := m.PaymentAction.CreateCharge(
		bookingRequest.AgencyId,
		paymentMethod.ReferenceId,
		userTransaction.ChargeAmount, //itinerary.TotalChargeAmount
		m.Context.Profile.GetVariableValueOrEmpty(repository.ProfileCurrencyEnum),
		false,
		statementDescription,
		statementSuffix,
		preparedBookingCode)

	if err != nil {

		m.Context.Log.LogEvent(utils.EventTypeError,
			fmt.Sprintf("Stripe Payment Error Itinerary %d", booking.BookingId),
			fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
		)

		return nil
	}

	indexedBookings := userTransaction.GetIndexedItems()

	booking.PaymentRef = chargeToken
	booking.PaymentType = bookingRequest.CCType
	booking.CcProvider = "stripe"

	if item, ok := indexedBookings[booking.BookingId]; ok {

		booking.PaidByPoints = item.PointsAmount
	}

	m.BookingRepository.Save(booking)

	//confirm booking
	var hbeResponse *models.BookingResponse
	if !booking.IsNonRefundable() {
		var wg sync.WaitGroup
		wg.Add(1)

		hbeBookingRequest := m.GenerateHbeBookingRequest(booking)

		if hbeBookingRequest == nil {
			return nil
		}

		go func() {

			bookingLocal := booking

			defer func() {

				wg.Done()

				if err := recover(); err != nil {

					m.Context.Log.LogEvent(utils.EventTypeError,
						fmt.Sprintf("Booking HBE Request Error %d", bookingLocal.BookingId),
						fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
					)

					return
				}
			}()

			hbeResponse = m.HbeClient.SendBookingRequest(hbeBookingRequest)
		}()

		wg.Wait()

		if hbeResponse != nil && hbeResponse.BookingStatus == models.BookingStatusConfirmedEnum {
			m.ProcessConfirmedBooking(repository.BookingStatusConfirmed, booking, hbeResponse)
		} else {
			m.ProcessNotConfirmedBooking(repository.BookingStatusNew, booking, bookingRequest.UserId)
		}
	} else {
		hbeBookingRequest := m.GenerateHbeBookingRequest(booking)

		if hbeBookingRequest != nil {

			func() {

				defer func() {

					if err := recover(); err != nil {

						m.Context.Log.LogEvent(utils.EventTypeError,
							fmt.Sprintf("Booking HBE Request Error %d", booking.BookingId),
							fmt.Sprintf("%s", errors.Wrap(err, 2).ErrorStack()),
						)

						return
					}

				}()

				hbeResponse = m.HbeClient.SendBookingRequest(hbeBookingRequest)
			}()
		}

		if hbeResponse == nil || hbeResponse.BookingStatus != models.BookingStatusConfirmedEnum {
			m.ProcessNotConfirmedBooking(repository.BookingStatusNew, booking, bookingRequest.UserId)
		} else {
			m.ProcessConfirmedBooking(repository.BookingStatusConfirmed, booking, hbeResponse)
		}
	}

	m.RefreshBooking(booking)
	booking = m.BookingRepository.Get(booking.BookingId)

	return m.MappingBookingDetailToBookingConfirmResponse(booking, bookingRequest)
}

func GetBookingStatusDisplay(status int) string {
	switch status {
	case BookingReportStatusPendingEnum:
		return BookingReportStatusPendingText
	case BookingReportStatusCancelledEnum:
		return BookingReportStatusCancelledText
	case BookingReportStatusConfirmedEnum, BookingReportStatusDeferredPaymentEnum:
		return BookingReportStatusConfirmedText
	}

	return ""
}

func GetHotelSimpleInfo(booking *repository.Booking) *model.HotelSimpleInfo {
	return &model.HotelSimpleInfo{
		Name:    booking.BookingDetails.HotelName,
		Address: booking.BookingDetails.HotelAddress,
		// StarRating: booking.BookingDetails.HotelName,
	}
}
func GetBookingCustomerInfo(booking *repository.Booking) *model.BookingCustomer {
	return &model.BookingCustomer{
		Fullname:  booking.BookingDetails.Firstname + " " + booking.BookingDetails.Lastname,
		Firstname: booking.BookingDetails.Firstname,
		Lastname:  booking.BookingDetails.Lastname,
	}
}
func GetBookingRoomInfo(booking *repository.Booking) *model.BookingConfirmationRoom {
	return &model.BookingConfirmationRoom{
		Name:              booking.RoomType,
		NonRefundable:     booking.BookingDetails.RoomNRF,
		IncludesBreakfast: booking.BookingDetails.Breakfast,
		Promo:             booking.BookingDetails.RoomPromo,
	}
}

func (m *ItineraryAction) MappingBookingDetailToBookingConfirmResponse(booking *repository.Booking, bookingRequest *model.BookingConfirmationRequest) *model.BookingConfirmationResponse {
	//mapping booking to response

	ret := &model.BookingConfirmationResponse{
		BookingId:        booking.BookingId,
		ProviderId:       booking.ProviderId,
		BookingRef:       booking.ProviderBookingRef,
		BookingGroupCode: booking.BookingGroupCode,
		AgentBookingFee:  booking.AgentBookingFee,
		PaymentRef:       booking.PaymentRef,
		StatusDisplay:    GetBookingStatusDisplay(booking.Status),

		CheckIn:  booking.CheckIn.Format("02/01/2006"),
		CheckOut: booking.CheckOut.Format("02/01/2006"),
		Nights:   booking.Nights,
		Email:    booking.Email,

		Total: booking.Total,
		// SurchargeTotal:        booking.SurchargeTotal,
		PricePerNight: booking.RatePerNight,
		// PricePerNightAllRooms: booking.PricePerNightAllRooms,
		CommissionPayout: booking.CommissionPayout,

		HotelNotes:     booking.BookingDetails.HotelNotes,
		CancelPolicies: booking.BookingDetails.CancelPolicies,
		// ProviderInfo: booking.BookingDetails.HotelNotes,

		// IsAU       bool `json:"is_au"`
		// IsAUNonGst bool `json:"is_au_non_gst"`

		PaymentType:    booking.PaymentType,
		SpecialRequest: booking.SpecialRequest,
		PaidByPoints:   booking.PaidByPoints,
		PointsEarned:   booking.PointsEarned,
		CreatedAt:      booking.CreatedAt.Format("02/01/2006 15:04:05"),

		// CompanyInfo      string           `json:"company_info"`
		FreeCancellation: booking.BookingDetails.FreeCancellation,
		Hotel:            GetHotelSimpleInfo(booking),
		Customer:         GetBookingCustomerInfo(booking),
		Room:             GetBookingRoomInfo(booking),

		Rooms: bookingRequest.Rooms,

		ProfileCurrency: booking.ProfileCurrency,
		GstInfo: m.GstAction.GenerateGstMessageByProviderAndHotel(&model.GstRequest{
			HotelId:    booking.HotelId,
			ProviderId: booking.ProviderId,
		}),
		Surcharges: booking.BookingDetails.Surcharges,
		HotelFees:  booking.BookingDetails.HotelFees,
	}
	return ret
}

func (m *ItineraryAction) GetBookingRooms(rooms []*model.RoomRequest) []*repository.BookingRoom {

	bookingRooms := []*repository.BookingRoom{}

	for _, room := range rooms {

		bookingRoom := &repository.BookingRoom{}

		bookingRoom.Phone = room.Phone

		bookingRoom.BedTypeId, _ = strconv.Atoi(room.BedTypeId)
		bookingRoom.BedTypeId2 = room.BedTypeId

		for _, guest := range room.Guests {

			bookingGuest := &repository.BookingRoomGuest{
				FirstName:              strings.Trim(guest.FirstName, " "),
				LastName:               strings.Trim(guest.LastName, " "),
				Type:                   guest.Type,
				Title:                  guest.Title,
				Age:                    guest.Age,
				CountryResidenceCode:   guest.ResidencyCountry,
				CountryNationalityCode: guest.NationalityCountry,
			}

			if guest.Type == "AD" {
				bookingRoom.Adults++
			} else {
				bookingRoom.Children++
			}

			bookingRoom.Guests = append(bookingRoom.Guests, bookingGuest)
		}

		bookingRooms = append(bookingRooms, bookingRoom)
	}

	return bookingRooms
}
