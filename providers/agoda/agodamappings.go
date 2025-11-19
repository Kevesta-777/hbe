package agoda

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
	layout     string = "2006-01-02"
	layoutTime string = "2006-01-02T15:04:05"
)

func mapping_hbe_bookinglistrequest(hbeBookingReportRequest *models.BookingReportRequest, bookingListRequest *BookingListRequest) {

	bookingListRequest.DateRange.FromDate = hbeBookingReportRequest.BookingDateFrom.Format(layoutTime)
	bookingListRequest.DateRange.ToDate = hbeBookingReportRequest.BookingDateTo.Format(layoutTime)
}

func mapping_bookinglistresponse_hbe(bookingListResponse *BookingListResponse, bookingDetailsResponse *BookingDetailsResponseMulti, hbeResponse *models.BookingReportResponse) {

	bookingDetailsMap := map[int]*BookingDetailsItem{}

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

	bookingReport.Ref = fmt.Sprintf("%d", bookingListItem.Id)
	bookingReport.InternalRef = bookingListItem.Tag

	bookingReport.CheckIn, _ = time.Parse(utils.LayoutYYYYMMDD, bookingListItem.CheckIn)
	bookingReport.CheckOut, _ = time.Parse(utils.LayoutYYYYMMDD, bookingListItem.CheckOut)

	bookingReport.BookingDate, _ = time.Parse(layoutTime, bookingListItem.BookingDate)

	bookingReport.HotelName = bookingListItem.HotelName
	bookingReport.CityName = bookingListItem.CityName

	if bookingDetailsItem != nil {
		if bookingDetailsItem.Payment.Rates != nil {
			if len(bookingDetailsItem.Payment.Rates) > 0 {
				bookingReport.Total = bookingDetailsItem.Payment.Rates[0].Inclusive
				bookingReport.Currency = bookingDetailsItem.Payment.Rates[0].Currency

			}
		} else {
			if len(bookingDetailsItem.TotalRates) > 0 {
				bookingReport.Total = bookingDetailsItem.TotalRates[0].Inclusive
				bookingReport.Currency = "USD"
			}
		}

		if bookingDetailsItem.Room != nil {
			bookingReport.NoRooms = bookingDetailsItem.Room.RoomsBooked
		}

		bookingReport.SupplierBookingUrl = bookingDetailsItem.SelfServiceUrl

		/*
			if bookingDetailsItem.BookNowPayLaterDate != "" {

				bookingReport.BookNowPayLaterDate.Time, _ = time.Parse(layout, bookingDetailsItem.BookNowPayLaterDate)
				bookingReport.BookNowPayLaterDate.Valid = true
			}

		*/
	} else {
		bookingReport.Total = 0.0 //utils.ConvertStringToFloat32(bookingListItem.)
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

	hbeCancelResponse.InternalRef = bookingCancelRequest.InternalRef

	if cancelResponse.ErrorMessage == nil {

		hbeCancelResponse.Status = "200"
		hbeCancelResponse.Ref = fmt.Sprintf("%d", cancelResponse.CancellationSummary.Ref)
		hbeCancelResponse.CancelRef = fmt.Sprintf("%d", cancelResponse.CancellationSummary.CancelRef)
		hbeCancelResponse.PolicyText = cancelResponse.CancellationSummary.Cancellation[0].PolicyText

		hbeCancelResponse.Payment = &models.Payment{}
		if cancelResponse.CancellationSummary.PaymentRateInclusive != nil && len(cancelResponse.CancellationSummary.PaymentRateInclusive) > 0 {
			mapping_payment_to_hbe(cancelResponse.CancellationSummary.PaymentRateInclusive[0], hbeCancelResponse.Payment)
		}

		hbeCancelResponse.Refund = &models.Payment{}
		if cancelResponse.CancellationSummary.RefundRateInclusive != nil && len(cancelResponse.CancellationSummary.RefundRateInclusive) > 0 {
			mapping_payment_to_hbe(cancelResponse.CancellationSummary.RefundRateInclusive[0], hbeCancelResponse.Refund)
		}
	}

	if cancelResponse.ErrorMessage != nil {

		hbeCancelResponse.ErrorMessages = []*models.ErrorMessage{}

		hbeErrorMessage := &models.ErrorMessage{}
		mapping_errormessage_to_hbe(cancelResponse.ErrorMessage, hbeErrorMessage)

		hbeCancelResponse.ErrorMessages = append(hbeCancelResponse.ErrorMessages, hbeErrorMessage)
	}
}

func mapping_payment_to_hbe(payment *Payment, hbePayment *models.Payment) {

	hbePayment.Currency = payment.Currency
	hbePayment.AmountInclusive = payment.Amount
}

func mapping_hbe_to_cancelconfirmationrequest(hbeBookingCancelConfirmationRequest *models.BookingCancelConfirmationRequest, cancelConfirmationRequest *CancelConfirmationRequest) {

	cancelConfirmationRequest.BookingId, _ = strconv.Atoi(hbeBookingCancelConfirmationRequest.Ref)
	cancelConfirmationRequest.CancelRef, _ = strconv.Atoi(hbeBookingCancelConfirmationRequest.CancelRef)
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

	hbeCancelConfirmationResponse.Status = "200"

	if cancelConfirmationResponse.ErrorMessage != nil {
		hbeCancelConfirmationResponse.Status = "500"

		hbeCancelConfirmationResponse.ErrorMessages = []*models.ErrorMessage{}

		hbeErrorMessage := &models.ErrorMessage{}
		mapping_errormessage_to_hbe(cancelConfirmationResponse.ErrorMessage, hbeErrorMessage)

		hbeCancelConfirmationResponse.ErrorMessages = append(hbeCancelConfirmationResponse.ErrorMessages, hbeErrorMessage)
	}
}

func mapping_specialrequestresponse_to_hbe(specialRequestResponse *SpecialRequestResponse, bookingSpecialRequestResponse *models.BookingSpecialRequestResponse) {

	if specialRequestResponse == nil {
		return
	}

	bookingSpecialRequestResponse.Status = "200"

	if specialRequestResponse.ErrorMessage != nil {
		bookingSpecialRequestResponse.Status = "500"

		bookingSpecialRequestResponse.ErrorMessages = []*models.ErrorMessage{}

		hbeErrorMessage := &models.ErrorMessage{}
		mapping_errormessage_to_hbe(specialRequestResponse.ErrorMessage, hbeErrorMessage)

		bookingSpecialRequestResponse.ErrorMessages = append(bookingSpecialRequestResponse.ErrorMessages, hbeErrorMessage)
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

		mapping_booking_to_hbe(bookingResponse.Booking[0], hbeBookingResponse.Booking)
	}

	if bookingResponse.ErrorMessage != nil {

		hbeBookingResponse.ErrorMessages = []*models.ErrorMessage{}

		hbeErrorMessage := &models.ErrorMessage{}
		mapping_errormessage_to_hbe(bookingResponse.ErrorMessage, hbeErrorMessage)

		hbeBookingResponse.ErrorMessages = append(hbeBookingResponse.ErrorMessages, hbeErrorMessage)
	}
}

func mapping_errormessage_to_hbe(errorMessage *ErrorMessage, hbeErrorMessage *models.ErrorMessage) {

	hbeErrorMessage.Code = fmt.Sprintf("%s|%s", errorMessage.Id, errorMessage.SubId)
	hbeErrorMessage.Message = errorMessage.MessageText
}

func mapping_booking_to_hbe(booking *Booking, hbeBooking *models.Booking) {

	hbeBooking.Ref = fmt.Sprintf("%d", booking.Id)
	hbeBooking.ItineraryId = fmt.Sprintf("%d", booking.ItineraryID)
	hbeBooking.SelfServiceUrl = booking.SelfService
}

func mapping_hbe_to_bookingrequest(hbeBookingRequest *models.BookingRequest, bookingRequest *BookingRequest) {

	// bookingRequest.PaymentDetails = &PaymentDetails{}
	// mapping_hbe_to_paymentdetails(hbeBookingRequest, bookingRequest.PaymentDetails)

	bookingRequest.CustomerDetails = &CustomerDetails{}
	mapping_hbe_to_customerdetails(hbeBookingRequest, bookingRequest.CustomerDetails)
	mapping_hbe_to_bookingdetails(hbeBookingRequest, bookingRequest.BookingDetails)

	if bookingRequest.BookingDetails.Hotel != nil && bookingRequest.BookingDetails.Hotel.Rooms != nil && len(bookingRequest.BookingDetails.Hotel.Rooms) > 0 {
		room := bookingRequest.BookingDetails.Hotel.Rooms[0]
		bookingRequest.BookingDetails.SearchId = room.SearchId
	}
}

func mapping_hbe_to_bookingdetails(hbeBookingRequest *models.BookingRequest, bookingDetails *BookingDetails) {

	bookingDetails.Tag = hbeBookingRequest.InternalRef
	bookingDetails.AllowDuplication = true
	bookingDetails.CheckIn = hbeBookingRequest.CheckIn
	bookingDetails.CheckOut = hbeBookingRequest.CheckOut

	bookingDetails.Hotel = &BookingHotel{}
	mapping_hbe_to_bookinghotel(hbeBookingRequest, bookingDetails.Hotel)

	// if len(bookingDetails.Hotel.Rooms) > 0 {
	// 	bookingDetails.SearchId = bookingDetails.Hotel.Rooms[0].SearchId
	// }
}

func mapping_hbe_to_bookinghotel(hbeBookingRequest *models.BookingRequest, bookingHotel *BookingHotel) {

	bookingHotel.Id, _ = strconv.Atoi(ExtractAgodaHotelId(hbeBookingRequest.Hotel.HotelId))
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

	childrenAges := []int{}
	for _, guest := range hbeBookingRoom.Guests {
		if !guest.IsAdult {
			age := guest.Age
			if age < 1 {
				age = 1
			}
			childrenAges = append(childrenAges, age)
		}
	}

	if len(childrenAges) < bookingRoom.Children {
		for i := 0; i < bookingRoom.Children-len(childrenAges); i++ {
			childrenAges = append(childrenAges, childrenAges[0])
		}
	}

	if len(childrenAges) > 0 && bookingRoom.Children > 0 {
		bookingRoom.ChildrenAges = childrenAges
	}

	bookingRoom.Guests = []*Guest{}

	for _, hbeGuest := range hbeBookingRoom.Guests {

		if hbeGuest.FirstName == "" && hbeGuest.LastName == "" {
			continue
		}

		guest := &Guest{}

		mapping_hbe_to_guest(hbeBookingRequest, hbeGuest, guest)

		// user country from the first guest ,  it is a problem with dup bookings to mitigate
		if len(bookingRoom.Guests) > 0 && guest.CountryOfPassport == "" {
			guest.CountryOfPassport = bookingRoom.Guests[0].CountryOfPassport
		}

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
		return "Male"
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

	mapping_hbe_to_creditcardinfo(hbeBookingRequest.CreditCardInfo, paymentDetails)
}

func mapping_hbe_to_creditcardinfo(hbeCreditCardInfo *models.CreditCardInfo, paymentDetails *PaymentDetails) {
	paymentDetails.CreditCardInfo = &CreditCardInfo{
		CardType:       hbeCreditCardInfo.CardType,
		Number:         hbeCreditCardInfo.Number,
		ExpiryDate:     hbeCreditCardInfo.ExpiryDate,
		Cvc:            hbeCreditCardInfo.Cvc,
		HolderName:     hbeCreditCardInfo.HolderName,
		CountryOfIssue: hbeCreditCardInfo.CountryOfIssue,
		IssuingBank:    hbeCreditCardInfo.IssuingBank,
	}
}

func mapping_hbe_bookingrequest_to_searchrequest(bookingRequest *models.BookingRequest, availabilityRequest *AvailabilityRequest) {

	availabilityRequest.Criteria.PropertyIds = []int{}

	id, err := strconv.Atoi(ExtractAgodaHotelId(bookingRequest.Hotel.HotelId))
	if err == nil {
		availabilityRequest.Criteria.PropertyIds = append(availabilityRequest.Criteria.PropertyIds, id)
	}

	availabilityRequest.Criteria.CheckIn = bookingRequest.CheckIn
	availabilityRequest.Criteria.CheckOut = bookingRequest.CheckOut

	var rooms, adults, children int = 0, 0, 0

	for _, room := range bookingRequest.Hotel.Rooms {

		rooms += 1
		adults += room.Adults
		children += room.Children
	}

	availabilityRequest.Criteria.Rooms = rooms
	availabilityRequest.Criteria.Adults = adults
	availabilityRequest.Criteria.Children = children
}

func mapping_hbe_to_searchrequest(hotelSearchRequest *models.HotelSearchRequest, availabilityRequest *AvailabilityRequest) {

	availabilityRequest.Criteria.PropertyIds = []int{}

	for _, hotelId := range hotelSearchRequest.HotelIds {

		id, err := strconv.Atoi(ExtractAgodaHotelId(hotelId))
		if err == nil {
			availabilityRequest.Criteria.PropertyIds = append(availabilityRequest.Criteria.PropertyIds, id)
		}
	}

	availabilityRequest.Criteria.CheckIn = hotelSearchRequest.CheckIn
	availabilityRequest.Criteria.CheckOut = hotelSearchRequest.CheckOut
	//availabilityRequest.Currency = hotelSearchRequest.CurrencyCode

	maxCapacityRoom := models.FindMaxCapacityRoomRequest(hotelSearchRequest.RequestedRooms)

	var rooms, adults, children int = 0, 0, 0

	childrenAges := []int{}

	for _, room := range hotelSearchRequest.RequestedRooms {
		rooms += 1
		adults += maxCapacityRoom.Adults
		children += maxCapacityRoom.Children

		if room.ChildAges != nil && maxCapacityRoom.Children > 0 {
			for _, childAge := range room.ChildAges {
				childrenAges = append(childrenAges, childAge.Age)
			}
		}
	}

	if len(childrenAges) < children {
		for i := 0; i < children-len(childrenAges); i++ {
			childrenAges = append(childrenAges, childrenAges[0])
		}
	}

	availabilityRequest.Criteria.Rooms = rooms
	availabilityRequest.Criteria.Adults = adults
	availabilityRequest.Criteria.Children = children

	if children > 0 {
		availabilityRequest.Criteria.ChildrenAges = childrenAges
	}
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

// func mapping_roomtypeoccupancy_to_hbe(roomType *RoomType, hbeRoomType *models.RoomType) {

// 	if roomType.RoomTypeContent != nil {

// 		if maxPax, err := strconv.Atoi(roomType.RoomTypeContent.MaxPax); err == nil {
// 			hbeRoomType.NormalBeddingOccupancy = maxPax
// 		} else {
// 			hbeRoomType.NormalBeddingOccupancy = roomType.NormalBedding
// 		}

// 		if extraBeds, err := strconv.Atoi(roomType.RoomTypeContent.ExtraBeds); err == nil {
// 			hbeRoomType.ExtraBeddingOccupancy = extraBeds
// 		} else {
// 			hbeRoomType.ExtraBeddingOccupancy = roomType.ExtraBeds
// 		}
// 	}
// }

func mapping_roomtype_to_hbe(commissionProvider models.ICommissionProvider, roomType *RoomType, hbeRoomType *models.RoomType, los int, numOfRooms int, availabilityRequest *AvailabilityRequest) {

	roomType.RequestedAdults = int(availabilityRequest.Criteria.Adults / availabilityRequest.Criteria.Rooms)
	roomType.RequestedChildren = int(availabilityRequest.Criteria.Children / availabilityRequest.Criteria.Rooms)

	hbeRoomType.Promo = roomType.Promotion != nil

	hbeRoomType.ShortRef = fmt.Sprintf("%d", roomType.Id)
	hbeRoomType.OriginalRoomCode = fmt.Sprintf("%d", roomType.Id)
	hbeRoomType.Ref = roomType.GetCombinedId()
	hbeRoomType.Description = roomType.RoomName

	hbeRoomType.RoomInfo = &models.RoomInfo{
		BeddingInfo: fmt.Sprintf("Normal: %d<br/>Extra: %d", roomType.NormalBedding, roomType.ExtraBeds),
		Beds:        []*models.Bed{},
	}

	if roomType.ExtraBeds == 0 {
		hbeRoomType.RoomInfo.Beds = append(hbeRoomType.RoomInfo.Beds, &models.Bed{
			Description: fmt.Sprintf("Normal Bedding %d Pax, No extra beds", roomType.NormalBedding),
		})
	} else {
		hbeRoomType.RoomInfo.Beds = append(hbeRoomType.RoomInfo.Beds, &models.Bed{
			Description: fmt.Sprintf("Normal Bedding %d Pax, %d extra bed(s)", roomType.NormalBedding, roomType.ExtraBeds),
		})
	}

	if hbeRoomType.Promo {

		hbeRoomType.ShortRef = fmt.Sprintf("%s-promo", hbeRoomType.ShortRef)
		hbeRoomType.Description = fmt.Sprintf("%s - Promotion", hbeRoomType.Description)

		hbeRoomType.RoomInfo.Promotions = []*models.Promotion{{
			Code:   "",
			Name:   roomType.Promotion.Description,
			Remark: roomType.Promotion.Description,
		}}
	}

	hbeRoomType.Breakfast = CheckBreakfast(roomType)
	hbeRoomType.NonRefundable = IsNonRefundable(roomType)

	hbeRoomType.NormalBeddingOccupancy = roomType.NormalBedding
	hbeRoomType.ExtraBeddingOccupancy = roomType.ExtraBeds

	//mapping_roomtypeoccupancy_to_hbe(roomType, hbeRoomType)

	hbeRoomType.SurchargeInfo = GenerateSurchargeInfo(roomType.Surcharges)
	// hbeRoomType.Inclusions = roomType.RateInfo.Included
	// hbeRoomType.Exclusions = roomType.RateInfo.Excluded

	hbeRoomType.RemainingRooms = roomType.RemainingRooms

	if !hbeRoomType.NonRefundable {
		hbeRoomType.FreeCancellationPolicy = GenerateFreeCancellationPolicyDateRateInfo(roomType.Cancellation.Dates)
		hbeRoomType.CancellationDeadline = GenerateCancellationDeadline(roomType.Cancellation.Dates)
	}
	mandatorySurcharges := []*Surcharge{}
	hbeRoomType.Surcharges = []*models.Surcharge{}
	for _, surcharge := range roomType.Surcharges {

		if strings.ToUpper(surcharge.Charge) == "MANDATORY" {
			mandatorySurcharges = append(mandatorySurcharges, surcharge)
			continue
		}

		hbeSurcharge := &models.Surcharge{}
		mapping_surcharge_to_hbe(surcharge, hbeSurcharge)

		hbeRoomType.Surcharges = append(hbeRoomType.Surcharges, hbeSurcharge)
	}

	hbeRoomType.Taxes = []*models.Tax{}
	if roomType.Rate.Tax > 0 {

		hbeTax := &models.Tax{
			Type:   "TaxAndServiceFee",
			Name:   "Tax Recovery Charges",
			Amount: roomType.Rate.Tax * float32(los*numOfRooms) * GetAgodaMarkup(),
		}

		hbeRoomType.Taxes = append(hbeRoomType.Taxes, hbeTax)
	}
	if roomType.Rate.Fees > 0 {

		hbeTax := &models.Tax{
			Type:   "TaxAndServiceFee",
			Name:   "Service Fees",
			Amount: roomType.Rate.Fees * float32(los*numOfRooms) * GetAgodaMarkup(),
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
	mapping_rate_to_hbe(roomType.Rate, hbeRoomType.Rate)

	hbeRoomType.Rate.PerNight += mandatoryFee / float32(los*numOfRooms)

	hbeRoomType.CancellationPolicy = GenerateCancellationPolicyText(commissionProvider, roomType.Cancellation, mandatoryFee)

	if hbeRoomType.FreeCancellationPolicy == "" || hbeRoomType.CancellationDeadline == "" {
		hbeRoomType.CancellationPolicy = "This is a non-refundable booking."
		hbeRoomType.NonRefundable = true
	}

	hbeRoomType.Notes = GenerateRoomTypeNotes(hbeRoomType.Surcharges, mandatorySurcharges, roomType.Benefits, roomType.NormalBedding)

	hbeRoomType.BoardTypeText = GenerateBoardTypeText(roomType)

	hbeRoomType.ProviderPayByDate = roomType.BookNowPayLaterDate

	cancellationPolicy := GenerateCancellationPolicyItem(roomType, hbeRoomType, availabilityRequest, mandatoryFee)
	hbeRoomType.DetailedCancellationPolicy = &cancellationPolicy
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

	// if boardTypeText.Len() == 0 && CheckBreakfast(roomType) {

	// 	boardTypeText.WriteString(roomType.RateInfo.Included)
	// }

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
	// hbeHotel.AllPaxNamesRequired = strings.ToUpper(hotel.PaxSettings.Submit) == "ALL"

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
}
