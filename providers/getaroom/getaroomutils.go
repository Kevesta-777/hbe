package getaroom

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"sort"
	"strings"
	"sync"
	"time"
	// "strconv"
	"roomres/utils"
)

func MakeOccupancyString(hotelSearchRequest *models.HotelSearchRequest) string {

	// result := ""
	maxCapacityRoom := models.FindMaxCapacityRoomRequest(hotelSearchRequest.RequestedRooms)
	adults := maxCapacityRoom.Adults
	childAges := maxCapacityRoom.ChildAges

	var finalResult [][]int

	for range hotelSearchRequest.RequestedRooms {

		var adultsList []int
		var childrenList []int
		for i := 0; i < adults; i++ {
			adultsList = append(adultsList, 18)
		}
		for i := 0; i < len(childAges); i++ {
			childrenList = append(childrenList, childAges[i].Age)
		}
		var finalList = append(adultsList, childrenList...)

		finalResult = append(finalResult, finalList)
	}

	out, _ := json.Marshal(finalResult)
	return "&rinfo=" + string(out)
	// return finalResult
}

func RefMake(roomStay *RoomStay) string {
	roomReference := &RoomReference{
		RoomId:       roomStay.Room.RoomId,
		RatePlanCode: roomStay.RatePlanCode,
		Fee:          roomStay.BookingPricing.Fees,
		Total:        roomStay.BookingPricing.Total,
		SubTotal:     roomStay.BookingPricing.SubTotal,
		Tax:          roomStay.BookingPricing.Taxes,
	}
	tempStr, _ := json.Marshal(roomReference)
	finalRef := fmt.Sprintf("%s", tempStr)
	return finalRef
}

func ConvertFloat32ToString(s float32) string {
	return fmt.Sprintf("%.2f", s)
}

func (m *GetaroomClient) GenerateBookingRequestString(hbeBookingRequest *models.BookingRequest, settings *GetaroomSettings) string {

	finalBookingRequest := BookingRequest{
		Version: "1.1",
	}
	itinerary := Itinerary{
		AffiliateSessionCode:      settings.AffiliateSessionCode,
		AffiliateCustomerCode:     settings.AffiliateCustomerCode,
		AffiliateAgentCode:        settings.AffiliateAgentCode,
		PointOfSale:               settings.PointOfSale,
		CustomerIpAddress:         settings.CustomerIpAddress,
		CustomerUserAgent:         settings.CustomerUserAgent,
		CustomerAcceptLanguage:    settings.CustomerAcceptLanguage,
		CustomerDeviceFingerprint: settings.CustomerDeviceFingerprint,
		CustomerTimezoneOffset:    settings.CustomerTimezoneOffset,
		Reservations:              []*Reservation{},
	}
	hotelId := ""
	if strings.Index(hbeBookingRequest.Hotel.HotelId, "_") >= 0 {
		values := strings.Split(hbeBookingRequest.Hotel.HotelId, "_")
		hotelId = values[1]
	}

	requestedRoom := hbeBookingRequest.Hotel.Rooms[0]

	roomRef := &RoomReference{}
	err := json.Unmarshal([]byte(requestedRoom.Ref), &roomRef)
	if err != nil {
		errorText, _ := json.Marshal(err)
		fmt.Printf("\nRef parsing error => %s\n", errorText)
	}

	reservations := []*Reservation{}

	reservation := &Reservation{
		AffiliateToken: m.Settings.AffiliateToken,
		Tax:            ConvertFloat32ToString(roomRef.Tax),
		Fees:           ConvertFloat32ToString(roomRef.Fee),
		SubTotal:       ConvertFloat32ToString(roomRef.SubTotal),
		Total:          ConvertFloat32ToString(roomRef.Total),
		CheckIn:        hbeBookingRequest.CheckIn,
		CheckOut:       hbeBookingRequest.CheckOut,
		PropertyUuid:   hotelId,
		RoomTypeUuid:   roomRef.RoomId,
		RatePlanCode:   roomRef.RatePlanCode,
		Email:          hbeBookingRequest.Customer.Email,
		Rooms:          []*BookingRoom{},
		Currency:       m.Settings.Currency,
	}

	reservations = append(reservations, reservation)

	for _, requestedRoom := range hbeBookingRequest.Hotel.Rooms {

		//
		guest_ages := []int{}
		for i := 0; i < requestedRoom.Adults; i++ {
			guest_ages = append(guest_ages, 18)
		}

		for _, guest := range requestedRoom.Guests {

			if !guest.IsAdult {
				guest_ages = append(guest_ages, guest.Age)
			}
		}
		/*
			for j:= 0;j<requestedRoom.Children;j++{
				guest_ages=append(guest_ages,-1)
			}*/

		firstName := hbeBookingRequest.Customer.FirstName
		lastName := hbeBookingRequest.Customer.LastName

		if len(requestedRoom.Guests) > 0 &&
			requestedRoom.Guests[0].FirstName != "" &&
			requestedRoom.Guests[0].LastName != "" {

			firstName = requestedRoom.Guests[0].FirstName
			lastName = requestedRoom.Guests[0].LastName
		}

		bookingRoom := BookingRoom{
			GivenName:  firstName,
			FamilyName: lastName,
			GuestAges:  guest_ages,
			// GuestAges:[]int{-1,18},
		}

		reservation.Rooms = append(reservation.Rooms, &bookingRoom)
	}

	itinerary.Reservations = reservations

	// expiration := Expiration {
	// 	Month:"12",
	// 	Year:"2021",
	// }
	// BillingAddress :=BillingAddress {
	// 	Region:"TX",
	// 	CountryName:"US",
	// 	PostalCode:"75234",
	// 	StreetAddress:"3010 Lyndon B Johnson Fwy",
	// 	Locality:"Dallas",
	// }
	// CardholderName := CardholderName {
	// 	GivenName:"Ashleigh",
	// 	FamilyName:"Bannington",
	// }

	// creditCard := CreditCard {
	// 	Brand:"visa",
	// 	BillingPhone:"4695551212",
	// 	CreditCardVerificationNumber:"123",
	// 	Expiration: &expiration,
	// 	CreditCardAmountNumber:"4444444444444448",
	// 	BillingAddress: &BillingAddress,
	// 	CardholderName: &CardholderName,
	// }
	// payment := Payment {
	// 	CreditCard: &creditCard,
	// }

	itinerary.Payment = &Payment{
		GuaranteeCode: "DEPOSIT",
	}

	itinerary.CustomFields = map[string]string{}
	itinerary.CustomFields["confirmation"] = hbeBookingRequest.InternalRef

	itinerary.Payment = settings.Payment
	finalBookingRequest.Itinerary = &itinerary
	portingRes, _ := json.Marshal(finalBookingRequest)
	return string(portingRes)
}

type ClosableChannelPayload func(channel chan interface{})

type ClosableChannel struct {
	Channel  chan interface{}
	IsClosed bool
	Lock     sync.Mutex
}

func NewClosableChannel() *ClosableChannel {
	return &ClosableChannel{IsClosed: false, Channel: make(chan interface{})}
}

func (m *ClosableChannel) Close() {
	m.Lock.Lock()
	m.IsClosed = true
	close(m.Channel)
	m.Lock.Unlock()
}

func (m *ClosableChannel) Execute(payload ClosableChannelPayload) {

	m.Lock.Lock()
	if !m.IsClosed {
		payload(m.Channel)
	}
	m.Lock.Unlock()
}

func (m *GetaroomClient) GenerateCancellationPolicyShort(roomStay *RoomStay, numRooms int, price float32, checkInDateStr string, hbeRoomType *models.RoomType) (bool, string, string, string) {

	layout := utils.LayoutYYYY_MM_DD_T_HH_MM_SSZ
	friendlyLayout := utils.LayoutDD_MMM_YYYY_HH_MM

	nonRefundableCancellationText := "<b>This is a non-refundable booking<b/>"

	if len(roomStay.CancellationPenalties) == 0 {
		return true, nonRefundableCancellationText, "", ""
	}

	sort.Slice(roomStay.CancellationPenalties, func(i, j int) bool {

		penaltyI := roomStay.CancellationPenalties[i]
		penaltyJ := roomStay.CancellationPenalties[j]

		deadlineI, _ := time.Parse(layout, penaltyI.Deadline)
		deadlineJ, _ := time.Parse(layout, penaltyJ.Deadline)

		return deadlineI.Before(deadlineJ)
	})

	checkinDate, _ := time.Parse(utils.LayoutYYYYMMDD, checkInDateStr)

	deadlineDate := checkinDate

	for _, cancelPenalty := range roomStay.CancellationPenalties {

		tempDate, _ := time.Parse(layout, cancelPenalty.Deadline)

		if deadlineDate.After(tempDate) && (cancelPenalty.Basis.Nights > 0 || cancelPenalty.Basis.Amount > 0) {
			deadlineDate = tempDate

			break
		}
	}

	if deadlineDate.Equal(checkinDate) || time.Now().AddDate(0, 0, -1).After(deadlineDate) {
		return true, nonRefundableCancellationText, "", ""
	}

	freeEndDate := deadlineDate.AddDate(0, 0, -2)
	cancellationDeadline := freeEndDate.Format(utils.LayoutYYYYMMDD)

	fullCancelPolicy := "If you cancel this booking from now until " + freeEndDate.Add(-time.Minute).Format(friendlyLayout) + ", cancellation charge = $0.00."
	finalFreeCancelStr := fmt.Sprintf("FREE Cancellation until %s", freeEndDate.Add(-time.Minute).Format(friendlyLayout))

	startDate := freeEndDate
	for i := 0; i < len(roomStay.CancellationPenalties); i++ {

		cancelPenalty := roomStay.CancellationPenalties[i]

		endDate := checkinDate

		if i < len(roomStay.CancellationPenalties)-1 {

			cancelPenaltyNext := roomStay.CancellationPenalties[i+1]

			endDate, _ = time.Parse(layout, cancelPenaltyNext.Deadline)
			endDate = endDate.AddDate(0, 0, -2)
		}

		var penaltyPrice float32

		if cancelPenalty.Basis.Nights > 0 {
			penaltyPrice = float32(numRooms) * m.CommissionProvider.CalculateSellRate(float32(hbeRoomType.Rate.PerNight)) * float32(cancelPenalty.Basis.Nights)
		} else if cancelPenalty.Basis.Amount > 0 {
			penaltyPrice = float32(numRooms) * m.CommissionProvider.CalculateSellRate(cancelPenalty.Basis.Amount)
		} else if cancelPenalty.Basis.Percent > 0 {
			penaltyPrice = price * cancelPenalty.Basis.Percent / 100.00
		}

		fullCancelPolicy += "<br />" +
			"If you cancel this booking from " + startDate.Format(friendlyLayout) +
			" until " + endDate.Add(-time.Minute).Format(friendlyLayout) + ", cancellation charge $" + fmt.Sprintf("%.2f", penaltyPrice) + "."

		startDate = endDate
	}

	fullCancelPolicy += "<br />" + "If you cancel this booking from " +
		checkinDate.Format(friendlyLayout) + " onwards" + ", cancellation charge $" + fmt.Sprintf("%.2f", price) + "."

	return false, fullCancelPolicy, finalFreeCancelStr, cancellationDeadline

}

func GenerateBookingUrl(confirmationToken string) string {
	return fmt.Sprintf("https://www.getaroom.com/reservations/%s", confirmationToken)
}
