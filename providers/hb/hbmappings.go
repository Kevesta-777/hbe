package hb

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	repository "roomres/repository"
	"roomres/utils"
	"strconv"
	"strings"
	"time"
)

func ProduceRawHotelId(combinedHotelId string) string {

	if strings.Index(combinedHotelId, "-") >= 0 {

		values := strings.Split(combinedHotelId, "-")

		return values[1]
	}

	return combinedHotelId
}

func mapping_hbe_to_bookingreportrequest(request *models.BookingReportRequest, reportRequest *BookingReportRequest) {

	reportRequest.DateFrom = request.BookingDateFrom
	reportRequest.DateTo = request.BookingDateTo

	//  it is supposed to work  from 1 to 1000
	reportRequest.From = request.BookingIndexFrom
	reportRequest.To = request.BookingIndexFrom + 999 //+ 10

	if reportRequest.From == 0 {
		reportRequest.From = 1
		reportRequest.To = 1000
	}
}

func mapping_bookingdetailresponse_to_hbe(bookingDetail *BookingDetailResponse, response *models.BookingInfoResponse) {
	if bookingDetail.Booking == nil {
		return
	}
	booking := bookingDetail.Booking

	response.CheckIn = booking.Hotel.CheckIn
	response.CheckOut = booking.Hotel.CheckOut

	response.Hotel = booking.Hotel.Name

	response.TotalAmount = booking.TotalNet
	response.RoomsNo = len(booking.Hotel.Rooms)
	//response.Status = booking.Status
	response.Currency = booking.Currency

	response.HotelSupplierId = booking.ClientReference
	response.BookingId = booking.Reference
	response.City = booking.Hotel.DestinationName
	response.HotelId = utils.ConvertInt64ToString(booking.Hotel.Code)
	response.RoomType = booking.Hotel.Rooms[0].Name
	response.RatePlan = booking.Hotel.Rooms[0].Rates[0].BoardName
	// response.RateType = booking.Hotel.Rooms[0].Rates[0].PaymentType
	response.NetAmount = booking.TotalNet
	// response.Tax            float32  `json:"Tax"`
	// response.Fee            float32  `json:"Fee"`
	response.PaidAmount = booking.TotalNet - booking.PendingAmount
	response.PaidCurrency = booking.Currency
	// response.Guests         []*Guest `json:"Guests"`
	// response.Contact        *Guest   `json:"Contact"`
	// response.PaxInfo        *PaxInfo `json:"PaxInfo"`

	for _, room := range booking.Hotel.Rooms {
		response.Status += room.Status
	}

	detail, _ := json.Marshal(booking)
	response.Detail = string(detail)
}

func (m *HBClient) mapping_bookingreportresponse_to_hbe(bookingDetails []*BookingDetailResponse, response *models.BookingReportResponse, destinations map[string]*Destination) {

	if len(bookingDetails) == 0 {
		return
	}

	response.Bookings = []*models.BookingReport{}
	response.MoreBookings = (len(bookingDetails) > 0)

	for _, bookingDetail := range bookingDetails {
		if bookingDetail.Booking == nil {
			continue
		}
		booking := bookingDetail.Booking

		hbeBooking := &models.BookingReport{}

		hbeBooking.Ref = booking.Reference
		hbeBooking.InternalRef = booking.ClientReference

		hbeBooking.CheckIn, _ = time.Parse(utils.LayoutYYYYMMDD, booking.Hotel.CheckIn)
		hbeBooking.CheckOut, _ = time.Parse(utils.LayoutYYYYMMDD, booking.Hotel.CheckOut)
		hbeBooking.BookingDate, _ = time.Parse(utils.LayoutYYYYMMDD, booking.CreationDate)

		hbeBooking.HotelSupplierRef = fmt.Sprintf("%s-%d", booking.Hotel.DestinationCode, booking.Hotel.Code)
		hbeBooking.HotelName = booking.Hotel.Name

		if destName, ok := destinations[strings.ToUpper(booking.Hotel.DestinationCode)]; ok {
			hbeBooking.CityName = destName.Name.Content
		} else {
			hbeBooking.CityName = booking.Hotel.DestinationCode
		}

		hbeBooking.Total = booking.TotalNet
		hbeBooking.NoRooms = len(booking.Hotel.Rooms)
		hbeBooking.StatusRaw = booking.Status
		hbeBooking.Currency = booking.Currency
		if booking.Hotel.IsConfirmed() {
			hbeBooking.Status = models.BookingReportStatusConfirmed
		} else {
			hbeBooking.Status = models.BookingReportStatusNotConfirmed
		}

		room := booking.Hotel.Rooms[0]
		if room.Rates != nil && len(room.Rates) > 0 {
			hbeBooking.CancellationPolicy = m.GenerateCancellationPolicyShort(room.Rates[0].CancellationPolicies)
			hbeBooking.FreeCancellation = GetFreeCancelDate(room.Rates[0].CancellationPolicies)
		}

		detail, _ := json.Marshal(booking)
		hbeBooking.Detail = string(detail)

		response.Bookings = append(response.Bookings, hbeBooking)
	}

}

func mapping_hbe_to_hotelcontentrequest(request *models.BookingInfoRequest, hotelMappings []*repository.HotelMapping, hotelContentRequest *HotelContentRequest) {

	hotelMapping := hotelMappings[0]

	hotelContentRequest.HotelId = ProduceRawHotelId(hotelMapping.SupplierId)
}

func mapping_hotelcontentresponse_to_hbe(hotelContentResponse *HotelContentResponse, response *models.BookingInfoResponse) {

	if hotelContentResponse.HotelContent == nil {
		return
	}

	for _, phone := range hotelContentResponse.HotelContent.Phones {

		if strings.ToUpper(phone.PhoneType) == "PHONEHOTEL" {

			response.HotelPhoneNumber = phone.PhoneNumber

			break
		}
	}

}

func mapping_hbe_search_checkratesrequest(
	hotelSearchRequest *models.HotelSearchRequest,
	checkRateRequest *CheckRateRequest) {

	checkRateRequest.Language = "ENG"
	checkRateRequest.Upselling = "False"
	checkRateRequest.Rooms = []*SimpleRate{}

	for _, roomRef := range hotelSearchRequest.SpecificRoomRefs {
		roomRefs := strings.Split(roomRef, "^SEP^")
		for _, _roomRef := range roomRefs {
			checkRateRequest.Rooms = append(checkRateRequest.Rooms, &SimpleRate{
				RateKey: _roomRef,
			})
		}

		break
	}
}

func mapping_hbe_to_searchrequest(
	hotelSearchRequest *models.HotelSearchRequest,
	availabilityRequest *AvailabilityRequest) {

	availabilityRequest.Hotels = &Hotels{}
	for _, hotelId := range hotelSearchRequest.HotelIds {

		value := hotelId

		value = ProduceRawHotelId(value)

		/*
			if strings.Index(value, "-") >= 0 {

				values := strings.Split(value, "-")
				value = values[1]
			}
		*/

		id, err := strconv.Atoi(value)
		if err != nil {
			panic(err)
		}

		availabilityRequest.Hotels.HotelIds = append(availabilityRequest.Hotels.HotelIds, id)
	}

	availabilityRequest.Stay = &Stay{
		CheckIn:  hotelSearchRequest.CheckIn,
		CheckOut: hotelSearchRequest.CheckOut,
	}

	availabilityRequest.Occupancies = []*Occupancy{}
	maxCapacityRoom := models.FindMaxCapacityRoomRequest(hotelSearchRequest.RequestedRooms)

	for _, requestedRoom := range hotelSearchRequest.RequestedRooms {

		occupancy := &Occupancy{}

		mapping_hbe_to_occupacy(requestedRoom, maxCapacityRoom, occupancy)

		availabilityRequest.Occupancies = append(availabilityRequest.Occupancies, occupancy)
	}

	availabilityRequest.Filter = &Filter{}

	if len(availabilityRequest.Hotels.HotelIds) != 1 && len(availabilityRequest.Occupancies) == 1 {

		availabilityRequest.Filter.MaxRooms = 1
		availabilityRequest.Filter.MaxRatesPerRoom = 1
	}

	availabilityRequest.Filter.PaymentType = "AT_WEB"
	availabilityRequest.Filter.HotelPackage = "NO"
	availabilityRequest.Filter.Packaging = hotelSearchRequest.Packaging
}

func mapping_hbe_to_occupacy(roomRequested *models.RoomRequest, maxCapacityRoom *models.RoomRequest, occupancy *Occupancy) {

	occupancy.Adults = maxCapacityRoom.Adults
	occupancy.Children = maxCapacityRoom.Children
	if roomRequested.Children > maxCapacityRoom.Children {
		occupancy.Children = roomRequested.Children
	}
	occupancy.Rooms = 1
	occupancy.Paxes = []*Pax{}

	for i := 0; i < occupancy.Adults; i++ {

		occupancy.Paxes = append(occupancy.Paxes, &Pax{Type: "AD"})
	}

	for _, childAge := range roomRequested.ChildAges {
		pax := &Pax{}
		mapping_hbe_to_pax(childAge, pax)

		occupancy.Paxes = append(occupancy.Paxes, pax)
	}

	if len(roomRequested.ChildAges) < len(maxCapacityRoom.ChildAges) {
		for i := 0; i < len(maxCapacityRoom.ChildAges)-len(roomRequested.ChildAges); i++ {
			pax := &Pax{}
			mapping_hbe_to_pax(maxCapacityRoom.ChildAges[i+len(roomRequested.ChildAges)], pax)

			occupancy.Paxes = append(occupancy.Paxes, pax)
		}
	}
}

func mapping_hbe_to_pax(child *models.ChildAge, pax *Pax) {

	pax.Type = "CH"
	pax.Age = child.Age
}

func mapping_searchresponse_to_hbe(
	availabilityResponse *AvailabilityResponse,
	hotelSearchRequest *models.HotelSearchRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse) {

	if availabilityResponse.Hotels == nil {
		return
	}

	hbeHotelSearchResponse.Hotels = []*models.Hotel{}
	for _, hotel := range availabilityResponse.Hotels.Hotels {

		hbeHotel := &models.Hotel{HotelId: fmt.Sprintf("%s-%d", hotel.DestinationCode, hotel.HotelId)}

		mapping_hotel_to_hbe(hotelSearchRequest, hotel, hbeHotel)

		if hbeHotel.CheapestRoom != nil {
			hbeHotelSearchResponse.Hotels = append(hbeHotelSearchResponse.Hotels, hbeHotel)
		}
	}
}

func mapping_hotel_to_hbe(hotelSearchRequest *models.HotelSearchRequest, hotel *Hotel, hbeHotel *models.Hotel) {

	bestRoomRate := FindBestRoomRate(FindBestRoomRateCombinations(hotelSearchRequest.RequestedRooms, hotel.Rooms))

	hbeRoomTypes := []*models.RoomType{}

	hbeRoomType := &models.RoomType{}

	if bestRoomRate != nil {

		mapping_roomtype_to_hbe(
			hotelSearchRequest.GetLos(),
			bestRoomRate.Room,
			bestRoomRate.Rate,
			hbeRoomType,
		)

		hbeRoomTypes = append(hbeRoomTypes, hbeRoomType)
	}

	if len(hbeRoomTypes) > 0 {
		cheapestRoomType := hbeRoomTypes[0]

		hbeHotel.RoomTypes = []*models.RoomType{cheapestRoomType}
		hbeHotel.CheapestRoom = cheapestRoomType
	}
}

func mapping_roomtype_to_hbe(los int, room *Room, rate *Rate, hbeRoomType *models.RoomType) {

	hbeRoomType.ShortRef = room.Code
	hbeRoomType.OriginalRoomCode = room.Code
	hbeRoomType.Ref = room.Code

	hbeRoomType.Description = room.Name

	hbeRoomType.Taxes = []*models.Tax{}
	hbeRoomType.Surcharges = []*models.Surcharge{}

	hbeRoomType.Rate = &models.Rate{
		PerNight:     rate.NetValue / float32(los),
		PerNightBase: rate.NetValue / float32(los),
		Total:        rate.NetValue,
	}

}
