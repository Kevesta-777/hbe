package agoda_xml

import (
	"bytes"
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"roomres/utils"
	"strconv"
	"strings"
	"time"

	. "github.com/ahmetb/go-linq"
)

const (
	layout string = "2006-01-02"
)

func mapping_hbe_bookinglistrequest(hbeBookingReportRequest *models.BookingReportRequest, bookingListRequest *BookingListRequest) {

	bookingListRequest.DateRange.FromDate = hbeBookingReportRequest.BookingDateFrom.Format(layout)
	bookingListRequest.DateRange.ToDate = hbeBookingReportRequest.BookingDateTo.Format(layout)
}

func mapping_bookinglistresponse_hbe(bookingListResponse *BookingListResponse, bookingDetailsResponse *BookingDetailsResponseMulti, hbeResponse *models.BookingReportResponse) {

	bookingDetailsMap := map[string]*BookingDetailsItem{}

	for _, item := range bookingDetailsResponse.Bookings {
		bookingDetailsMap[item.BookingId] = item
	}

	hbeResponse.Bookings = []*models.BookingReport{}

	for _, bookingListItem := range bookingListResponse.Bookings {

		bookingReport := &models.BookingReport{}

		bookingDetails, _ := bookingDetailsMap[bookingListItem.Id]

		mapping_bookinglistitem_hbe(bookingListItem, bookingDetails, bookingReport)

		hbeResponse.Bookings = append(hbeResponse.Bookings, bookingReport)
	}

	//hbeResponse.MoreBookings = len(hbeResponse.Bookings) > 0
}

func mapping_bookinglistitem_hbe(bookingListItem *BookingListItem, bookingDetailsItem *BookingDetailsItem, bookingReport *models.BookingReport) {

	bookingReport.Ref = bookingListItem.Id
	bookingReport.InternalRef = bookingListItem.Tag

	bookingReport.CheckIn, _ = time.Parse(layout, bookingListItem.CheckIn)
	bookingReport.CheckOut, _ = time.Parse(layout, bookingListItem.CheckOut)

	bookingReport.BookingDate, _ = time.Parse(layout, bookingListItem.BookingDate)

	bookingReport.HotelName = bookingListItem.HotelName
	bookingReport.CityName = bookingListItem.CityName

	if bookingDetailsItem != nil {
		if bookingDetailsItem.PaymentRateInclusive != nil {
			bookingReport.Total = bookingDetailsItem.PaymentRateInclusive.Amount
			bookingReport.Currency = bookingDetailsItem.PaymentRateInclusive.Currency
		} else {
			bookingReport.Total = utils.ConvertStringToFloat32(bookingDetailsItem.TotalRateUSD.Inclusive)
			bookingReport.Currency = "USD"
		}
		bookingReport.NoRooms = bookingDetailsItem.RoomsBooked
		bookingReport.SupplierBookingUrl = bookingDetailsItem.SelfServiceURL

		if bookingDetailsItem.BookNowPayLaterDate != "" {

			bookingReport.BookNowPayLaterDate.Time, _ = time.Parse(layout, bookingDetailsItem.BookNowPayLaterDate)
			bookingReport.BookNowPayLaterDate.Valid = true
		}
	} else {
		bookingReport.Total = utils.ConvertStringToFloat32(bookingListItem.Amount)
		bookingReport.NoRooms = 0
		bookingReport.Currency = "USD"
	}

	bookingReport.StatusRaw = bookingListItem.Status
	bookingReport.Status = func(status string) models.BookingReportStatus {

		if strings.ToUpper(status) == "BOOKINGCHARGED" || strings.ToUpper(status) == "DEPARTED" {
			return models.BookingReportStatusConfirmed
		} else {
			return models.BookingReportStatusNotConfirmed
		}
	}(bookingListItem.Status)
	if bookingDetailsItem != nil {
		detail, _ := json.Marshal(bookingDetailsItem)
		bookingReport.Detail = string(detail)
	}
}

func mapping_cancelresponse_to_hbe(cancelResponse *CancelResponse, hbeCancelResponse *models.BookingCancelResponse, bookingCancelRequest *models.BookingCancelRequest) {

	if cancelResponse == nil {
		return
	}

	hbeCancelResponse.Status = cancelResponse.Status
	hbeCancelResponse.InternalRef = bookingCancelRequest.InternalRef

	if hbeCancelResponse.Status == "200" {

		hbeCancelResponse.Ref = cancelResponse.Ref
		hbeCancelResponse.CancelRef = cancelResponse.CancelRef
		hbeCancelResponse.PolicyText = cancelResponse.Cancellation.PolicyText

		hbeCancelResponse.Payment = &models.Payment{}
		mapping_payment_to_hbe(cancelResponse.PaymentRateInclusive, hbeCancelResponse.Payment)

		hbeCancelResponse.Refund = &models.Payment{}
		mapping_payment_to_hbe(cancelResponse.RefundRateInclusive, hbeCancelResponse.Refund)
	}

	if cancelResponse.ErrorMessages != nil {

		hbeCancelResponse.ErrorMessages = []*models.ErrorMessage{}

		for _, errorMessage := range cancelResponse.ErrorMessages {

			hbeErrorMessage := &models.ErrorMessage{}
			mapping_errormessage_to_hbe(errorMessage, hbeErrorMessage)

			hbeCancelResponse.ErrorMessages = append(hbeCancelResponse.ErrorMessages, hbeErrorMessage)
		}
	}
}

func mapping_payment_to_hbe(payment *Payment, hbePayment *models.Payment) {

	hbePayment.Currency = payment.Currency
	hbePayment.AmountInclusive = payment.Amount
}

func mapping_hbe_to_cancelconfirmationrequest(hbeBookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest, cancelConfirmationRequest *CancelConfirmationRequest) {

	cancelConfirmationRequest.BookingId = hbeBookingCancelConfirmationRequest.Ref
	cancelConfirmationRequest.CancelRef = hbeBookingCancelConfirmationRequest.CancelRef
	cancelConfirmationRequest.CancelReason = hbeBookingCancelConfirmationRequest.CancelReason
	cancelConfirmationRequest.Refund = &Payment{}

	mapping_hbe_to_payment(hbeBookingCancelConfirmationRequest.Refund, cancelConfirmationRequest.Refund)
}

func mapping_hbe_to_payment(hbePayment *models.Payment, payment *Payment) {

	payment.Currency = hbePayment.Currency
	payment.Amount = hbePayment.AmountInclusive
}

func mapping_cancelconfirmationresponse_to_hbe(cancelConfirmationResponse *CancelConfirmationResponse, hbeCancelConfirmationResponse *models.BookingCancelConfirmationResponse) {

	if cancelConfirmationResponse == nil {
		return
	}

	hbeCancelConfirmationResponse.Status = cancelConfirmationResponse.Status

	if cancelConfirmationResponse.ErrorMessages != nil {

		hbeCancelConfirmationResponse.ErrorMessages = []*models.ErrorMessage{}

		for _, errorMessage := range cancelConfirmationResponse.ErrorMessages {

			hbeErrorMessage := &models.ErrorMessage{}
			mapping_errormessage_to_hbe(errorMessage, hbeErrorMessage)

			hbeCancelConfirmationResponse.ErrorMessages = append(hbeCancelConfirmationResponse.ErrorMessages, hbeErrorMessage)
		}
	}
}

func mapping_specialrequestresponse_to_hbe(specialRequestResponse *SpecialRequestResponse, bookingSpecialRequestResponse *models.BookingSpecialRequestResponse) {

	if specialRequestResponse == nil {
		return
	}

	bookingSpecialRequestResponse.Status = specialRequestResponse.Status

	if specialRequestResponse.ErrorMessages != nil {

		bookingSpecialRequestResponse.ErrorMessages = []*models.ErrorMessage{}

		for _, errorMessage := range specialRequestResponse.ErrorMessages {

			hbeErrorMessage := &models.ErrorMessage{}
			mapping_errormessage_to_hbe(errorMessage, hbeErrorMessage)

			bookingSpecialRequestResponse.ErrorMessages = append(bookingSpecialRequestResponse.ErrorMessages, hbeErrorMessage)
		}
	}
}

func mapping_bookingresponse_to_hbe( /*bookingItem *BookingItem,*/ bookingResponse *BookingResponse, hbeBookingResponse *models.BookingResponse) {

	if bookingResponse == nil {
		return
	}

	if bookingResponse.Status == "200" /*&& bookingItem.IsConfirmed()*/ {

		hbeBookingResponse.BookingStatus = models.BookingStatusConfirmedEnum
	} else if bookingResponse.Status == "202" || bookingResponse.Status == "204" || bookingResponse.Status == "206" {
		hbeBookingResponse.BookingStatus = models.BookingStatusPendingEnum
	} else {
		hbeBookingResponse.BookingStatus = models.BookingStatusFailedEnum
	}

	if bookingResponse.Booking != nil {
		hbeBookingResponse.Booking = &models.Booking{}

		mapping_booking_to_hbe(bookingResponse.Booking, hbeBookingResponse.Booking)
	}

	if bookingResponse.ErrorMessages != nil {

		hbeBookingResponse.ErrorMessages = []*models.ErrorMessage{}

		for _, errorMessage := range bookingResponse.ErrorMessages {

			hbeErrorMessage := &models.ErrorMessage{}
			mapping_errormessage_to_hbe(errorMessage, hbeErrorMessage)

			hbeBookingResponse.ErrorMessages = append(hbeBookingResponse.ErrorMessages, hbeErrorMessage)
		}
	}
}

func mapping_errormessage_to_hbe(errorMessage *ErrorMessage, hbeErrorMessage *models.ErrorMessage) {

	hbeErrorMessage.Code = fmt.Sprintf("%s|%s", errorMessage.Id, errorMessage.SubId)
	hbeErrorMessage.Message = errorMessage.MessageText
}

func mapping_booking_to_hbe(booking *Booking, hbeBooking *models.Booking) {

	hbeBooking.Ref = booking.Id
	hbeBooking.ItineraryId = booking.ItineraryID
	hbeBooking.SelfServiceUrl = booking.SelfService
}

func mapping_hbe_to_bookingrequest(hbeBookingRequest *models.BookingRequest, bookingRequest *BookingRequest) {

	//bookingRequest.PaymentDetails = &PaymentDetails{}
	//mapping_hbe_to_paymentdetails(hbeBookingRequest, bookingRequest.PaymentDetails)

	bookingRequest.CustomerDetails = &CustomerDetails{}
	mapping_hbe_to_customerdetails(hbeBookingRequest, bookingRequest.CustomerDetails)

	bookingRequest.BookingDetails = &BookingDetails{}
	mapping_hbe_to_bookingdetails(hbeBookingRequest, bookingRequest.BookingDetails)
}

func mapping_hbe_to_bookingdetails(hbeBookingRequest *models.BookingRequest, bookingDetails *BookingDetails) {

	bookingDetails.Tag = hbeBookingRequest.InternalRef
	bookingDetails.AllowDuplication = true
	bookingDetails.CheckIn = hbeBookingRequest.CheckIn
	bookingDetails.CheckOut = hbeBookingRequest.CheckOut

	bookingDetails.Hotel = &BookingHotel{}
	mapping_hbe_to_bookinghotel(hbeBookingRequest, bookingDetails.Hotel)

	if len(bookingDetails.Hotel.Rooms) > 0 {
		bookingDetails.Searchid = bookingDetails.Hotel.Rooms[0].SearchId
	}
}

func mapping_hbe_to_bookinghotel(hbeBookingRequest *models.BookingRequest, bookingHotel *BookingHotel) {

	bookingHotel.Id = ExtractAgodaHotelId(hbeBookingRequest.Hotel.HotelId)
	bookingHotel.Rooms = []*BookingRoom{}

	for _, hbeBookingRoom := range hbeBookingRequest.Hotel.Rooms {

		bookingRoom := &BookingRoom{}

		mapping_hbe_to_bookingroom(hbeBookingRequest, hbeBookingRoom, bookingRoom)

		bookingHotel.Rooms = append(bookingHotel.Rooms, bookingRoom)
	}
}

func mapping_hbe_to_bookingroom(
	hbeBookingRequest *models.BookingRequest,
	hbeBookingRoom *models.BookingRoom,
	bookingRoom *BookingRoom) {

	bookingRoom.Count = hbeBookingRoom.Count
	/*
		bookingRoom.Adults = hbeBookingRoom.Adults
		bookingRoom.Children = hbeBookingRoom.Children
	*/
	bookingRoom.SpecialRequest = hbeBookingRoom.SpecialRequest

	bookingRoom.SetRoomRef(hbeBookingRoom.Ref)

	bookingRoom.Adults = bookingRoom.RequestedAdults * hbeBookingRoom.Count
	bookingRoom.Children = bookingRoom.RequestedChildren * hbeBookingRoom.Count

	bookingRoom.Guests = []*Guest{}

	for _, hbeGuest := range hbeBookingRoom.Guests {

		if hbeGuest.FirstName == "" && hbeGuest.LastName == "" {
			continue
		}

		guest := &Guest{}

		mapping_hbe_to_guest(hbeBookingRequest, hbeGuest, guest)

		bookingRoom.Guests = append(bookingRoom.Guests, guest)
	}
}

func mapping_hbe_to_guest(
	hbeBookingRequest *models.BookingRequest,
	hbeGuest *models.Guest,
	guest *Guest) {

	guest.Primary = hbeGuest.Primary
	guest.Title = hbeGuest.Title
	guest.FirstName = hbeGuest.FirstName
	guest.LastName = hbeGuest.LastName
	guest.Gender = get_agoda_gender(hbeGuest.Gender)
	guest.CountryOfPassport = hbeGuest.CountryOfPassport
	guest.Age = hbeGuest.Age
}

func get_agoda_gender(gender int) string {

	if gender == models.GenderMaleEnum {
		return "Male"
	} else if gender == models.GenderFemaleEnum {
		return "Female"
	} else {
		return ""
	}

}

func mapping_hbe_to_customerdetails(hbeBookingRequest *models.BookingRequest, customerDetails *CustomerDetails) {

	customerDetails.Language = AgodaStandardLanguage
	customerDetails.Title = hbeBookingRequest.Customer.Title
	customerDetails.Email = hbeBookingRequest.Customer.Email
	customerDetails.FirstName = hbeBookingRequest.Customer.FirstName
	customerDetails.LastName = hbeBookingRequest.Customer.LastName
	customerDetails.Newsletter = false
	customerDetails.IpAddress = hbeBookingRequest.IdAddress
	customerDetails.Phone = &Phone{}
	customerDetails.Phone.AreaCode = hbeBookingRequest.Customer.PhoneCountryCode
	customerDetails.Phone.CountryCode = hbeBookingRequest.Customer.PhoneCountryCode
	customerDetails.Phone.Number = hbeBookingRequest.Customer.PhoneNumber
}

func mapping_hbe_to_paymentdetails(hbeBookingRequest *models.BookingRequest, paymentDetails *PaymentDetails) {

	paymentDetails.CreditCardInfo = &CreditCardInfo{}

	mapping_hbe_to_creditcardinfo(hbeBookingRequest.CreditCardInfo, paymentDetails.CreditCardInfo)
}

func mapping_hbe_to_creditcardinfo(hbeCreditCardInfo *models.CreditCardInfo, creditCardInfo *CreditCardInfo) {

	creditCardInfo.CardType = hbeCreditCardInfo.CardType
	creditCardInfo.Number = hbeCreditCardInfo.Number
	creditCardInfo.ExpiryDate = hbeCreditCardInfo.ExpiryDate
	creditCardInfo.Cvc = hbeCreditCardInfo.Cvc
	creditCardInfo.HolderName = hbeCreditCardInfo.HolderName
	creditCardInfo.CountryOfIssue = hbeCreditCardInfo.CountryOfIssue
	creditCardInfo.IssuingBank = hbeCreditCardInfo.IssuingBank
}

func mapping_hbe_bookingrequest_to_searchrequest(bookingRequest *models.BookingRequest, availabilityRequest *AvailabilityRequest) {

	availabilityRequest.Ids = []int{}

	id, err := strconv.Atoi(ExtractAgodaHotelId(bookingRequest.Hotel.HotelId))
	if err == nil {
		availabilityRequest.Ids = append(availabilityRequest.Ids, id)
	}

	availabilityRequest.CheckIn = bookingRequest.CheckIn
	availabilityRequest.CheckOut = bookingRequest.CheckOut

	var rooms, adults, children int = 0, 0, 0

	for _, room := range bookingRequest.Hotel.Rooms {

		rooms += 1
		adults += room.Adults
		children += room.Children
	}

	availabilityRequest.Rooms = rooms
	availabilityRequest.Adults = adults
	availabilityRequest.Children = children

	availabilityRequest.Details = true
}

func mapping_hbe_to_searchrequest(hotelSearchRequest *models.HotelSearchRequest, availabilityRequest *AvailabilityRequest) {

	availabilityRequest.Ids = []int{}

	for _, hotelId := range hotelSearchRequest.HotelIds {

		id, err := strconv.Atoi(ExtractAgodaHotelId(hotelId))
		if err == nil {
			availabilityRequest.Ids = append(availabilityRequest.Ids, id)
		}
	}

	availabilityRequest.CheckIn = hotelSearchRequest.CheckIn
	availabilityRequest.CheckOut = hotelSearchRequest.CheckOut
	availabilityRequest.Latitude = hotelSearchRequest.Lat
	availabilityRequest.Longitude = hotelSearchRequest.Lon
	//availabilityRequest.Currency = hotelSearchRequest.CurrencyCode

	maxCapacityRoom := models.FindMaxCapacityRoomRequest(hotelSearchRequest.RequestedRooms)

	var rooms, adults, children int = 0, 0, 0

	for _, _ = range hotelSearchRequest.RequestedRooms {

		rooms += 1
		adults += maxCapacityRoom.Adults
		children += maxCapacityRoom.Children
	}

	availabilityRequest.Rooms = rooms
	availabilityRequest.Adults = adults
	availabilityRequest.Children = children

	availabilityRequest.Details = hotelSearchRequest.Details
}

func mapping_rate_to_hbe(rate *Rate, hbeRate *models.Rate) {
	hbeRate.PerNight = rate.Inclusive
	hbeRate.PerNightBase = rate.Exclusive
}

func mapping_surcharge_to_hbe(surcharge *Surcharge, hbeSurcharge *models.Surcharge) {

	hbeSurcharge.Type = surcharge.Charge
	hbeSurcharge.Amount = surcharge.Rate.Inclusive
	hbeSurcharge.Name = surcharge.Name
}

func mapping_roomtypeoccupancy_to_hbe(roomType *RoomType, hbeRoomType *models.RoomType) {

	if roomType.RoomTypeContent != nil {

		if maxPax, err := strconv.Atoi(roomType.RoomTypeContent.MaxPax); err == nil {
			hbeRoomType.NormalBeddingOccupancy = maxPax
		} else {
			hbeRoomType.NormalBeddingOccupancy = roomType.RoomTypeOccupancy.NormalBedding
		}

		if extraBeds, err := strconv.Atoi(roomType.RoomTypeContent.ExtraBeds); err == nil {
			hbeRoomType.ExtraBeddingOccupancy = extraBeds
		} else {
			hbeRoomType.ExtraBeddingOccupancy = roomType.RoomTypeOccupancy.ExtraBeds
		}
	}
}

func mapping_roomtype_to_hbe(commissionProvider models.ICommissionProvider, roomType *RoomType, hbeRoomType *models.RoomType, los int, numOfRooms int, availabilityRequest *AvailabilityRequest) {

	roomType.RequestedAdults = int(availabilityRequest.Adults / availabilityRequest.Rooms)
	roomType.RequestedChildren = int(availabilityRequest.Children / availabilityRequest.Rooms)

	hbeRoomType.Promo = roomType.RateInfo.Promotion != nil

	hbeRoomType.ShortRef = roomType.Id
	hbeRoomType.OriginalRoomCode = roomType.Id
	hbeRoomType.Ref = roomType.GetCombinedId()
	hbeRoomType.Description = roomType.Description

	if hbeRoomType.Promo {

		hbeRoomType.ShortRef = fmt.Sprintf("%s-promo", hbeRoomType.ShortRef)
		hbeRoomType.Description = fmt.Sprintf("%s - Promotion", hbeRoomType.Description)

		hbeRoomType.RoomInfo = &models.RoomInfo{
			Promotions: []*models.Promotion{{
				Code:   "",
				Name:   roomType.RateInfo.Promotion.PromotionText,
				Remark: roomType.RateInfo.Promotion.PromotionText,
			}},
		}
	}

	hbeRoomType.Breakfast = CheckBreakfast(roomType)
	hbeRoomType.NonRefundable = IsNonRefundable(roomType)

	mapping_roomtypeoccupancy_to_hbe(roomType, hbeRoomType)

	hbeRoomType.SurchargeInfo = GenerateSurchargeInfo(roomType.RateInfo.Surcharges)
	hbeRoomType.Inclusions = roomType.RateInfo.Included
	hbeRoomType.Exclusions = roomType.RateInfo.Excluded

	hbeRoomType.RemainingRooms = roomType.RemainingRooms

	if !hbeRoomType.NonRefundable {
		hbeRoomType.FreeCancellationPolicy = GenerateFreeCancellationPolicyDateRateInfo(roomType.Cancellation.DateRanges)
		hbeRoomType.CancellationDeadline = GenerateCancellationDeadline(roomType.Cancellation.DateRanges)
	}

	mandatorySurcharges := []*Surcharge{}
	hbeRoomType.Surcharges = []*models.Surcharge{}
	for _, surcharge := range roomType.RateInfo.Surcharges {

		if strings.ToUpper(surcharge.Charge) == "MANDATORY" {
			mandatorySurcharges = append(mandatorySurcharges, surcharge)
			continue
		}

		hbeSurcharge := &models.Surcharge{}
		mapping_surcharge_to_hbe(surcharge, hbeSurcharge)

		hbeRoomType.Surcharges = append(hbeRoomType.Surcharges, hbeSurcharge)
	}

	hbeRoomType.Taxes = []*models.Tax{}
	if roomType.RateInfo.Rate.Tax > 0 {

		hbeTax := &models.Tax{
			Type:   "TaxAndServiceFee",
			Name:   "Tax Recovery Charges",
			Amount: roomType.RateInfo.Rate.Tax * float32(los*numOfRooms) * GetAgodaMarkup(),
		}

		hbeRoomType.Taxes = append(hbeRoomType.Taxes, hbeTax)
	}
	if roomType.RateInfo.Rate.Fees > 0 {

		hbeTax := &models.Tax{
			Type:   "TaxAndServiceFee",
			Name:   "Service Fees",
			Amount: roomType.RateInfo.Rate.Fees * float32(los*numOfRooms) * GetAgodaMarkup(),
		}

		hbeRoomType.Taxes = append(hbeRoomType.Taxes, hbeTax)
	}

	for _, mandatorySurcharge := range mandatorySurcharges {

		hbeTax := &models.Tax{
			Type:   "TaxAndServiceFee",
			Name:   mandatorySurcharge.Name, //"Service Fees",
			Amount: mandatorySurcharge.Rate.Inclusive * GetAgodaMarkup(),
		}

		hbeRoomType.Taxes = append(hbeRoomType.Taxes, hbeTax)
	}

	// calculate mandatory fee pricing adjustment
	mandatoryFee := float32(From(mandatorySurcharges).Select(func(item interface{}) interface{} {
		return item.(*Surcharge).Rate.Inclusive
	}).SumFloats())

	hbeRoomType.Rate = &models.Rate{}
	mapping_rate_to_hbe(roomType.RateInfo.Rate, hbeRoomType.Rate)

	hbeRoomType.Rate.PerNight += mandatoryFee / float32(los*numOfRooms)

	hbeRoomType.CancellationPolicy = GenerateCancellationPolicyText(commissionProvider, roomType.Cancellation, mandatoryFee)

	hbeRoomType.Notes = GenerateRoomTypeNotes(hbeRoomType.Surcharges, mandatorySurcharges, roomType.Benefits)

	hbeRoomType.BoardTypeText = GenerateBoardTypeText(roomType)
}

func GenerateBoardTypeText(roomType *RoomType) string {

	var boardTypeText bytes.Buffer

	/*fmt.Printf("%s  %v \n", roomType.Description, string(func() string {
		q, _ := json.Marshal(roomType.Benefits)
		return string(q)
	}()))*/

	for _, benefit := range roomType.Benefits {

		if benefit.Id == 1 || benefit.Id == 2 || benefit.Id == 3 || benefit.Id == 10 {

			if boardTypeText.Len() > 0 {
				boardTypeText.WriteString(", ")
			}

			boardTypeText.WriteString(benefit.Translation)
		}
	}

	if boardTypeText.Len() == 0 && CheckBreakfast(roomType) {

		boardTypeText.WriteString(roomType.RateInfo.Included)
	}

	if boardTypeText.Len() == 0 && CheckBreakfast(roomType) {

		for _, benefit := range roomType.Benefits {

			if !(benefit.Id == 1 || benefit.Id == 2 || benefit.Id == 3 || benefit.Id == 10) && CheckBreakfastKeyword(benefit.Translation) {

				if boardTypeText.Len() > 0 {
					boardTypeText.WriteString(", ")
				}

				boardTypeText.WriteString(benefit.Translation)
			}
		}

	}

	if boardTypeText.Len() == 0 {
		boardTypeText.WriteString("Room Only")
	}

	return boardTypeText.String()
}

func mapping_hotelnotes_to_hbe(hotel *Hotel, hbeHotel *models.Hotel) {

	if hotel.HotelContent != nil {

		hbeHotel.Notes = hotel.HotelContent.Remark

		if hbeHotel.Notes != "" {
			hbeHotel.Notes += "<br />"
		}

		hbeHotel.Notes += GenerateChildAndExtraBeddingPolicy(hotel.HotelContent)
	}
}

func mapping_hotel_to_hbe(commissionProvider models.ICommissionProvider, hotel *Hotel, hbeHotel *models.Hotel, hbeHotelSearchRequest *models.HotelSearchRequest, availabilityRequest *AvailabilityRequest) {
	hbeHotel.HotelId = GenerateAgodaHotelId(strconv.Itoa(hotel.Id))

	hbeHotel.AllPaxNamesRequired = strings.ToUpper(hotel.PaxSettings.Submit) == "ALL"

	cheapestRoomType := GetCheapestRoomType(hotel.RoomTypes)

	if cheapestRoomType == nil {
		hbeHotel.CheapestRoom = nil
		return
	}

	hbeHotel.CheapestRoom = &models.RoomType{}

	mapping_roomtype_to_hbe(commissionProvider, cheapestRoomType, hbeHotel.CheapestRoom, hbeHotelSearchRequest.GetLos(), len(hbeHotelSearchRequest.RequestedRooms), availabilityRequest)

	mapping_hotelnotes_to_hbe(hotel, hbeHotel)

	if !hbeHotelSearchRequest.Details {
		return
	}

	hbeRoomTypes := []*models.RoomType{}
	for _, roomType := range hotel.RoomTypes {

		if !roomType.CheckB2BRate() {
			continue
		}

		hbeRoomType := &models.RoomType{}

		mapping_roomtype_to_hbe(commissionProvider, roomType, hbeRoomType, hbeHotelSearchRequest.GetLos(), len(hbeHotelSearchRequest.RequestedRooms), availabilityRequest)

		var includeRoomType bool = true
		if len(hbeHotelSearchRequest.SpecificRoomRefs) > 0 {

			includeRoomType = false
			for _, roomTypeRef := range hbeHotelSearchRequest.SpecificRoomRefs {
				if CompareRoomRefsAsText(roomTypeRef, hbeRoomType.Ref) {
					includeRoomType = true
					break
				}
			}
		}

		if includeRoomType {
			hbeRoomTypes = append(hbeRoomTypes, hbeRoomType)

			if hbeRoomType.Notes != "" && len(hbeHotelSearchRequest.SpecificRoomRefs) > 0 {

				if hbeHotel.Notes != "" {
					hbeHotel.Notes += "<br />"
				}
			}
		}
	}

	if hbeHotelSearchRequest.Details && len(hbeRoomTypes) > 1 {
		hbeRoomTypes = models.CompressRoomTypesListForHotelPage(hbeRoomTypes)
	}

	From(hbeRoomTypes).OrderBy(func(roomType interface{}) interface{} {
		return roomType.(*models.RoomType).Rate.PerNight
	}).ToSlice(&hbeHotel.RoomTypes)
}

func mapping_searchresponse_to_hbe(
	commissionProvider models.ICommissionProvider,
	availabilityResponse *AvailabilityResponse,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	availabilityRequest *AvailabilityRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse) {

	if availabilityResponse == nil {
		return
	}

	hbeHotelSearchResponse.Hotels = []*models.Hotel{}

	if availabilityResponse.Hotels != nil {
		for _, hotel := range availabilityResponse.Hotels {
			hbeHotel := &models.Hotel{}

			mapping_hotel_to_hbe(commissionProvider, hotel, hbeHotel, hbeHotelSearchRequest, availabilityRequest)

			if hbeHotel.CheapestRoom == nil {
				continue
			}

			hbeHotelSearchResponse.Hotels = append(hbeHotelSearchResponse.Hotels, hbeHotel)
		}
	}

	if availabilityResponse.ErrorMessages != nil {

		hbeHotelSearchResponse.ErrorMessages = []*models.ErrorMessage{}

		for _, errorMessage := range availabilityResponse.ErrorMessages {

			hbeErrorMessage := &models.ErrorMessage{}
			mapping_errormessage_to_hbe(errorMessage, hbeErrorMessage)

			hbeHotelSearchResponse.ErrorMessages = append(hbeHotelSearchResponse.ErrorMessages, hbeErrorMessage)
		}
	}
}
