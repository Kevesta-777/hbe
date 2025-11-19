package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"
)

func (m *ItineraryAction) CreateHotelPayBooking(bookingRequest *model.HotelPayBookingRequest) (*model.HotelPayBookingResponse, error) {

	//create Itinerary
	itineraryAgency := m.AgencyRepository.Get(bookingRequest.AgencyId)
	itinerary := &repository.Itinerary{
		UserId:    bookingRequest.UserId,
		AgencyId:  bookingRequest.AgencyId,
		ProfileId: itineraryAgency.ProfileId,
		// Name: bookingRequest.UserId,
		// Code: bookingRequest.UserId,
		Status:          repository.ItineraryStatusCreated,
		ProfileCurrency: m.Context.Profile.CurrencyCode,
		DetailsJson:     "{}",
		HotelNames:      "[]",
	}

	m.BookingItineraryRepository.Save(itinerary)

	//create first booking
	repoBooking, _ := m.AddFirstBookingForHotelPayBooking(itinerary, bookingRequest)

	return &model.HotelPayBookingResponse{
		BookingId: repoBooking.BookingId,
	}, nil
}

func (m *ItineraryAction) AddFirstBookingForHotelPayBooking(itinerary *repository.Itinerary, hotelPayBookingRequest *model.HotelPayBookingRequest) (*repository.Booking, error) {
	bookingRequest := &repository.BookingRequest{
		ItineraryId: itinerary.Id,
		UserId:      hotelPayBookingRequest.UserId,
		AgencyId:    hotelPayBookingRequest.AgencyId,
		ProviderId:  17,

		DateFrom:     hotelPayBookingRequest.CheckIn,
		DateTo:       hotelPayBookingRequest.CheckOut,
		HotelId:      hotelPayBookingRequest.HotelId,
		RoomId:       hotelPayBookingRequest.RoomId,
		RoomRateCode: hotelPayBookingRequest.RoomRateCode,
	}

	booking := m.CreatePayBooking(bookingRequest)

	m.RefreshItineraryByItineraryId(itinerary.Id)

	itinerary = m.RecalculateItinerary(itinerary)

	m.SaveItinerary(itinerary)

	return booking, nil
}

func (m *ItineraryAction) CreatePayBooking(bookingRequest *repository.BookingRequest) *repository.Booking {

	user := m.UserRepository.Get(bookingRequest.UserId)
	agency := m.AgencyRepository.Get(bookingRequest.AgencyId)
	hotel := m.HotelRepository.Get(bookingRequest.HotelId)

	booking := &repository.Booking{
		BookingId:   bookingRequest.BookingId,
		ItineraryId: bookingRequest.ItineraryId,
		Status:      repository.BookingStatusItineraryDraft,
		//ItineraryStatus: repository.BookingItineraryStatusActive,

		ProductTypeId: repository.ProductTypeIdHotel,
	}

	booking.UserId = bookingRequest.UserId
	booking.AgencyId = bookingRequest.AgencyId
	booking.HotelId = bookingRequest.HotelId
	booking.ProviderId = bookingRequest.ProviderId

	booking.BookingGroupCode = bookingRequest.BookingGroupCode
	booking.ProviderBookingRef = ""

	booking.Email = user.Email

	booking.CheckIn, _ = utils.ConvertDDMMYYYYToDate(bookingRequest.DateFrom)
	booking.CheckOut, _ = utils.ConvertDDMMYYYYToDate(bookingRequest.DateTo)

	// booking.Total = bookingRequest.Total
	// booking.GuestTotalPrice = bookingRequest.GuestTotalPrice

	booking.HotelExternalCode = bookingRequest.HotelExternalCode

	booking.ProfileId = agency.ProfileId
	booking.AffiliateProfileId = agency.AffiliateProfileId

	booking.SpecialRequest = bookingRequest.SpecialRequest

	currentUtcTime := time.Now().UTC()
	booking.CreatedAt = currentUtcTime
	booking.UpdatedAt = currentUtcTime

	bookingDetails := &repository.BookingDetails{}

	bookingDetails.HotelName = hotel.Name
	bookingDetails.HotelAddress = hotel.FullAddress() //fmt.Sprintf("%s %s", hotel.Address1, hotel.Address2)
	// bookingDetails.Title = mainGuest.Title
	// bookingDetails.Firstname = strings.Trim(mainGuest.FirstName, " ")
	// bookingDetails.Lastname = strings.Trim(mainGuest.LastName, " ")
	bookingDetails.RoomId = bookingRequest.RoomId
	bookingDetails.RoomRateCode = bookingRequest.RoomRateCode
	bookingDetails.BookingEmail = user.Email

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
	bookingDetails.SpecialRequest = bookingRequest.SpecialRequest
	bookingDetails.BookingGroupCode = bookingRequest.BookingGroupCode
	bookingDetails.HotelExternalCode = bookingRequest.HotelExternalCode
	bookingDetails.GuestTotalPrice = bookingRequest.GuestTotalPrice
	//bookingDetails.Balance = 0.0
	//bookingDetails.PaymentSource = ""

	// bookingDetails.Rooms = m.GenerateBookingRooms(bookingRequest)

	booking.BookingDetails = bookingDetails

	m.BookingRepository.Save(booking)

	return booking
}
