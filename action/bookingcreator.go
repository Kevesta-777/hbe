package action

import (
	"fmt"
	"roomres/repository"
	"roomres/utils"
	"strconv"
	"strings"
	"time"
)

func (m *ItineraryAction) CreateBooking(bookingRequest *repository.BookingRequest) *repository.Booking {

	user := m.UserRepository.Get(bookingRequest.UserId)
	agency := m.AgencyRepository.Get(bookingRequest.AgencyId)
	hotel := m.HotelRepository.Get(bookingRequest.HotelId)

	var websiteHotelContent = m.HotelProviderContentAction.GetWebsiteContentByHotelId(bookingRequest.HotelId)

	mainGuest := bookingRequest.Rooms[0].Guests[0]

	booking := &repository.Booking{
		BookingId:     bookingRequest.BookingId,
		ItineraryId:   bookingRequest.ItineraryId,
		ProductTypeId: repository.ProductTypeIdHotel,
	}

	if bookingRequest.UseTemplate {
		booking.Status = repository.BookingStatusItineraryTemplateDraft
	} else {
		booking.Status = repository.BookingStatusItineraryDraft
	}

	if bookingRequest.TopRoomCategoryIndex >= 1 {
		booking.TopRoomCategoryIndex = bookingRequest.TopRoomCategoryIndex
	}

	booking.UserId = bookingRequest.UserId
	booking.AgencyId = bookingRequest.AgencyId
	booking.HotelId = bookingRequest.HotelId
	booking.ProviderId = bookingRequest.ProviderId

	booking.ActionId = bookingRequest.ActionId
	booking.StrategyGroupId = bookingRequest.StrategyGroupId
	booking.StrategyGroupIds = bookingRequest.StrategyGroupIds

	booking.BookingGroupCode = bookingRequest.BookingGroupCode
	booking.ProviderBookingRef = ""

	booking.Email = user.Email
	booking.CustomerName = mainGuest.FullName()

	booking.CheckIn, _ = utils.ConvertDDMMYYYYToDate(bookingRequest.DateFrom)
	booking.CheckOut, _ = utils.ConvertDDMMYYYYToDate(bookingRequest.DateTo)

	booking.Total = bookingRequest.Total
	booking.GuestTotalPrice = bookingRequest.GuestTotalPrice

	booking.HotelExternalCode = bookingRequest.HotelExternalCode

	booking.ProfileId = agency.ProfileId
	booking.AffiliateProfileId = agency.AffiliateProfileId

	booking.SpecialRequest = bookingRequest.SpecialRequest

	if websiteHotelContent != nil {
		booking.HotelPhoneNumber = websiteHotelContent.Phone
	}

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

	if booking.ProviderId == 2 {
		bookingDetails.RoomId = bookingRequest.RoomId
		bookingDetails.RoomRateCode = bookingRequest.RoomId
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
	bookingDetails.SpecialRequest = bookingRequest.SpecialRequest
	bookingDetails.BookingGroupCode = bookingRequest.BookingGroupCode
	bookingDetails.HotelExternalCode = bookingRequest.HotelExternalCode
	bookingDetails.GuestTotalPrice = bookingRequest.GuestTotalPrice
	//bookingDetails.Balance = 0.0
	//bookingDetails.PaymentSource = ""

	bookingDetails.Rooms = m.GenerateBookingRooms(bookingRequest)

	booking.BookingDetails = bookingDetails

	booking.CustomerPan = bookingRequest.CustomerPan

	m.BookingRepository.Save(booking)

	return booking
}

func (m *ItineraryAction) GenerateBookingRooms(bookingRequest *repository.BookingRequest) []*repository.BookingRoom {

	bookingRooms := []*repository.BookingRoom{}

	for _, room := range bookingRequest.Rooms {

		bookingRoom := &repository.BookingRoom{}

		bookingRoom.Phone = room.Phone

		bookingRoom.BedTypeId, _ = strconv.Atoi(room.BedTypeId)
		bookingRoom.BedTypeId2 = room.BedTypeId
		bookingRoom.BedTypeId2Description = room.BedTypeDescription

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

/*

HotelName                  string         `json:"hotelName"`
HotelAddress               string         `json:"hotelAddress"`
Title                      string         `json:"title"`
Firstname                  string         `json:"firstname"`
Lastname                   string         `json:"lastname"`
BookingEmail               string         `json:"bookingEmail"`
RoomId                     string         `json:"roomId"`
RoomRateCode               string         `json:"roomRateCode"`
RoomNRF                    string         `json:"roomNRF"`
RoomPromo                  string         `json:"roomPromo"`
Surcharges                 string         `json:"surcharges"`
HotelFees                  string         `json:"hotelFees"`
FreeCancellation           string         `json:"freeCancellation"`
CancelReason               string         `json:"cancelReason"`
PendingReason              string         `json:"pendingReason"`
FailedReason               string         `json:"failedReason"`
Notes                      string         `json:"notes"`
ProviderBooking            string         `json:"providerBooking"`
EanAffiliateConfirmationId string         `json:"eanAffiliateConfirmationId"`
SpecialRequest             string         `json:"specialRequest"`
BookingGroupCode           string         `json:"bookingGroupCode"`
HotelExternalCode          string         `json:"hotelExternalCode"`
GuestTotalPrice            float32        `json:"guestTotalPrice"`
Balance                    float32        `json:"balance"`
PaymentSource              string         `json:"paymentSource"`


$booking->title = $mainGuest->title;
$booking->firstname = $mainGuest->firstname;
$booking->lastname = $mainGuest->lastname;
$booking->hotelName = $hotel->Name;
$booking->hotelAddress = $hotel->address;
$booking->bookingEmail = $booking->email;
$booking->roomId = $request->roomId;
$booking->roomRateCode = $request->roomRateCode;
$booking->roomNRF = $roomType->NonRefundable;
$booking->roomBreakfast = $roomType->IncludesBreakfast;
$booking->roomPromo = $roomType->Promo;
$booking->surcharges = $hotel->surcharges;
$booking->hotelFees = $hotel->hotelFees;
$booking->hotelNotes = $hotel->getCurrentProviderHotelNotes();

$booking->cancelPolicies = $hotel->cancellationPolicies;
$booking->freeCancellation = $hotel->freeCancellation;
$booking->setRooms($request->getRooms());
*/
