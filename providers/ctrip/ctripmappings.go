package ctrip

import (
	"bytes"
	"fmt"
	"log"
	"roomres/hbemodels/models"
	repository "roomres/repository"
	roomresutils "roomres/utils"
	"strconv"
	"strings"
	"time"

	. "github.com/ahmetb/go-linq"
)

func mapping_reservationsave_reservationsubmit(reservationSaveResponse *ReservationSaveResponse, reservationSubmitRequest *ReservationSubmitRequest) {

	reservationId := reservationSaveResponse.HotelReservations.HotelReservation.ResGlobalInfo.ReservationIds[0]

	reservationSubmitRequest.ReservationPayment = &ReservationPayment{

		ReservationId: &UniqueId{Type: reservationId.Type, Id: reservationId.Value},
		PaymentDetail: []*PaymentDetail{
			&PaymentDetail{
				ChannelAccount: &ChannelAccount{ChannelAccountIndicator: true},
				PaymentAmount: &PaymentAmount{
					Amount: func() float32 {
						inclusive, _ := reservationSaveResponse.HotelReservations.HotelReservation.ResGlobalInfo.Total.GetTotal("CNY")
						return inclusive
					}(),
					CurrencyCode: "CNY",
				},
				GuaranteeIndicator: true,
				GuaranteeTypeCode:  "4",
				PaymentType:        "9",
			},
		},
	}
}

func mapping_hbe_prereservationcheckrequest(bookingRequest *models.BookingRequest, preReservationCheckRequest *PreReservationCheckRequest) {

	if len(bookingRequest.Hotel.Rooms) == 0 {
		log.Fatal("Rooms are not selected")
	}

	hotelCode, _, _ := ExtractCtripHotelId(bookingRequest.Hotel.HotelId)

	room := bookingRequest.Hotel.Rooms[0]

	roomId, _, ratePlanCategory := decodeRoomKey(room.Ref)

	preReservationCheckRequest.AvailRequestSegments = &AvailRequestSegments{
		AvailRequestSegment: &AvailRequestSegment{
			HotelSearchCriteria: &HotelSearchCriteria{
				Criterion: &Criterion{
					HotelRef: &HotelRef{
						HotelCode: hotelCode,
					},
					StayDateRange: &StayDateRange{
						Start: bookingRequest.CheckIn,
						End:   bookingRequest.CheckOut,
					},
					RoomStayCandidates: &RoomStayCandidates{
						RoomStayCandidate: &RoomStayCandidate{
							GuestCounts: &GuestCounts{
								GuestCount: &GuestCount{Count: room.Adults + room.Children},
							},
							Quantity: room.Count,
						},
					},
					RatePlanCandidates: &RatePlanCandidates{
						RatePlanCandidate: &RatePlanCandidate{
							RatePlanCategory: ratePlanCategory,
							RoomId:           fmt.Sprintf("%d", roomId),
							PrepaidIndicator: true,
						},
					},
					Extension: &CriterionExtension{
						DisplayCurrency: "CNY",
						LateArrivalTime: bookingRequest.CheckIn,
						SpecialRequests: func() []*SpecialRequest {

							specialRequests := []*SpecialRequest{}

							if room.SpecialRequest != "" {
								specialRequests = append(specialRequests, &SpecialRequest{Text: room.SpecialRequest})
							}

							return specialRequests
						}(),
					},
				},
			},
		},
	}
}

func mapping_hbe_reservationsaverequest(ctripMethods *CtripMethods, bookingRequest *models.BookingRequest, reservationSaveRequest *ReservationSaveRequest) {

	if len(bookingRequest.Hotel.Rooms) == 0 {
		log.Fatal("Rooms are not selected")
	}

	hotelCode, _, _ := ExtractCtripHotelId(bookingRequest.Hotel.HotelId)

	room := bookingRequest.Hotel.Rooms[0]
	roomId, _, ratePlanCategory := decodeRoomKey(room.Ref)

	reservationSaveRequest.UniqueIds = []*UniqueId{
		&UniqueId{Type: "1", Id: ctripMethods.Uuid},
		&UniqueId{Type: "504", Id: bookingRequest.InternalRef},
	}

	reservationSaveRequest.HotelReservations = &HotelReservations{

		HotelReservation: &HotelReservation{
			RoomStays: &RoomStays{
				RoomStay: &RoomStay{
					RoomTypes: &RoomTypes{
						RoomType: &RoomType{
							NumberOfUnits: room.Count,
						},
					},
					RatePlans: &RatePlans{
						RatePlan: &RatePlan{
							RoomId:           fmt.Sprintf("%d", roomId),
							RatePlanCategory: ratePlanCategory,
							PrepaidIndicator: "true",
						},
					},
					BasicPropertyInfo: &BasicPropertyInfo{
						HotelCode: hotelCode,
					},
				},
			},
			ResGuests: &ResGuests{
				ResGuest: &ResGuest{
					Profiles: &Profiles{
						ProfileInfo: &ProfileInfo{
							Profile: &Profile{
								Customer: &Customer{
									Names: func() []*PersonName {

										guestNames := []*PersonName{}

										for _, room := range bookingRequest.Hotel.Rooms {
											for _, guest := range room.Guests {
												guestNames = append(guestNames, &PersonName{Name: fmt.Sprintf("%s/%s", guest.FirstName, guest.LastName)})
											}
										}

										return guestNames
									}(),
									ContactPerson: &ContactPerson{
										PersonName: &PersonName{
											Name: "test/test",
										},
										Telephone:   []*Telephone{&Telephone{PhoneTechType: "1", PhoneNumber: "+86-13162898958"}},
										Email:       "support@room-res.com",
										ContactType: "tel",
									},
								},
							},
						},
					},
					Extension: &ResGuestExtension{
						LateArrivalTime: bookingRequest.CheckIn,
					},
					ArrivalTime: "00:00:00",
				},
			},
			ResGlobalInfo: &ResGlobalInfo{
				GuestCounts: &GuestCounts{
					GuestCount: &GuestCount{Count: room.Adults + room.Children},
				},
				TimeSpan: &TimeSpan{
					Start: bookingRequest.CheckIn,
					End:   bookingRequest.CheckOut,
				},
				SpecialRequests: []*SpecialRequest{},
				Total:           &Total{ExclusiveAmount: 0.0, InclusiveAmount: bookingRequest.Total, CurrencyCode: "CNY"},
				Extension: &ResGlobalInfoExtension{
					Invoice: &Invoice{
						ContactInfo: &ContactInfo{
							PersonName:       "RoomRes",
							Telephone:        []*Telephone{&Telephone{PhoneTechType: "1", PhoneNumber: "+86-13162898958"}},
							Email:            "support@room-res.com",
							PostAddress:      &PostAddress{AddressLine: "123 RoomRes street", PostalCode: "2259"},
							Body:             "Accommondation Fee",
							FullDescription:  "hotel",
							ShortDescription: "hotel",
							Title:            "RoomRes",
						},
					},
					Deposit: &Deposit{IsUseAnticipation: false},
				},
			},
		},
	}
}

func mapping_authresponse_securitytoken(authResponse *AuthResponse, securityToken *repository.SecurityToken) {

	now := time.Now().UTC()

	securityToken.ProviderId = CtripProviderId
	securityToken.AccessToken = authResponse.AccessToken
	securityToken.RefreshToken = authResponse.RefreshToken
	securityToken.ExpiredAt = now.Add(time.Duration(int64(time.Second) * int64(authResponse.ExpiresIn)))
}

func mapping_hbe_hotelavailabilityrequest(
	hotelSearchRequest *models.HotelSearchRequest,
	availabilityHotelRequest *AvailabilityHotelRequest,
) {

	fullHotelId := hotelSearchRequest.HotelIds[0]
	hotelId, _, _ := ExtractCtripHotelId(fullHotelId)

	availabilityHotelRequest.SearchCandidate.HotelId, _ = strconv.ParseInt(hotelId, 10, 64)

	availabilityHotelRequest.SearchCandidate.Rooms = len(hotelSearchRequest.RequestedRooms)
	availabilityHotelRequest.SearchCandidate.Occupancy.Adults = hotelSearchRequest.RequestedRooms[0].Adults
	availabilityHotelRequest.SearchCandidate.Occupancy.Children = hotelSearchRequest.RequestedRooms[0].Children

	availabilityHotelRequest.SearchCandidate.DateRange.CheckIn = hotelSearchRequest.CheckIn
	availabilityHotelRequest.SearchCandidate.DateRange.CheckOut = hotelSearchRequest.CheckOut
}

func mapping_hbe_cityavailabilityrequest(
	hotelSearchRequest *models.HotelSearchRequest,
	availabilityCityRequest *AvalabilityCityRequest) {

	//availabilityCityRequest.SearchTypeEntity.HotelCount = 100
	//availabilityCityRequest.SearchTypeEntity.PageIndex = 0
	availabilityCityRequest.SearchTypeEntity.SearchType = "" //populate based on mapping "OnlineIntlGTASearch"  // store mapping between search type and city code

	availabilityCityRequest.PublicSearchParameter.CheckIn = hotelSearchRequest.CheckIn
	availabilityCityRequest.PublicSearchParameter.CheckOut = hotelSearchRequest.CheckOut
	availabilityCityRequest.PublicSearchParameter.CityCode = 0

	From(hotelSearchRequest.HotelIds).Select(func(item interface{}) interface{} {
		return strings.Trim(item.(string), " ")
	}).Where(func(item interface{}) bool {
		return item.(string) != ""
	}).ToSlice(&availabilityCityRequest.SupplierHotelIds)
}

func mapping_searchresponse_to_hbe(
	searchResponse *AvailabilityCityResponse,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse,
	logScope roomresutils.ILog) {

	for _, hotelItem := range searchResponse.Items {

		hbeHotel := &models.Hotel{}

		mapping_searchresponsehotel_to_hbe(
			hbeHotelSearchRequest,
			searchResponse,
			hotelItem,
			hbeHotel,
			hbeHotelSearchRequest.GetLos(),
			logScope,
		)

		if hbeHotel.CheapestRoom != nil {
			hbeHotelSearchResponse.Hotels = append(hbeHotelSearchResponse.Hotels, hbeHotel)
		}
	}
}

func mapping_searchresponsehotel_to_hbe(
	hbeHotelSearchRequest *models.HotelSearchRequest,
	searchResponse *AvailabilityCityResponse,
	hotelItem *HotelSearchItem,
	hbeHotel *models.Hotel,
	los int, logScope roomresutils.ILog) {

	hbeHotel.HotelId = hotelItem.Details.SupplierHotelId

	hbeHotel.RoomTypes = []*models.RoomType{}
	hbeHotel.CheapestRoom = &models.RoomType{}

	hbeHotel.CheapestRoom.Rate = &models.Rate{}

	hbeHotel.CheapestRoom.Rate.PerNight = hotelItem.Details.MinPrice / float32(los)
	hbeHotel.CheapestRoom.Rate.PerNightBase = hotelItem.Details.MinPrice / float32(los)

	hbeHotel.CheapestRoom.ShortRef = fmt.Sprintf("%d", hotelItem.Details.MinPriceRoomRef)
	hbeHotel.CheapestRoom.Ref = hbeHotel.CheapestRoom.ShortRef

	hbeHotel.CheapestRoom.Surcharges = []*models.Surcharge{}
	hbeHotel.CheapestRoom.Taxes = []*models.Tax{}
}

func CheckRoomPriceItem(roomPriceItem *RoomPriceItem) bool {
	return len(roomPriceItem.RoomPriceInfos) > 0 &&
		len(roomPriceItem.RoomPriceInfos[0].PriceInfos) > 0 &&
		roomPriceItem.RoomPriceInfos[0].PriceInfos[0].PayType == "PP"
}

func mapping_hotelavailabilityresponse_to_hbe(
	commissionProvider models.ICommissionProvider,
	searchResponse *AvailabilityHotelResponse,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse,
	logScope roomresutils.ILog) {

	hbeHotel := &models.Hotel{}

	hbeHotel.HotelId = hbeHotelSearchRequest.HotelIds[0]

	hbeRoomTypes := []*models.RoomType{}

	for _, roomPriceItem := range searchResponse.RoomPriceItems {

		if !CheckRoomPriceItem(roomPriceItem) {
			continue
		}

		hbeRoomType := &models.RoomType{}

		mapping_roompriceitem_to_hbe(commissionProvider, roomPriceItem, hbeRoomType, hbeHotelSearchRequest.GetLos(), len(hbeHotelSearchRequest.SpecificRoomRefs) > 0)

		if len(hbeHotelSearchRequest.SpecificRoomRefs) > 0 {

			if hbeHotelSearchRequest.SpecificRoomRefs[0] != hbeRoomType.Ref {
				continue
			}
		}

		hbeRoomTypes = append(hbeRoomTypes, hbeRoomType)
	}

	From(hbeRoomTypes).OrderBy(func(item interface{}) interface{} {
		return item.(*models.RoomType).Rate.PerNight
	}).ToSlice(&hbeHotel.RoomTypes)

	if len(hbeHotel.RoomTypes) > 0 {
		hbeHotel.CheapestRoom = hbeHotel.RoomTypes[0]
	}

	if hbeHotel.CheapestRoom != nil {
		hbeHotelSearchResponse.Hotels = append(hbeHotelSearchResponse.Hotels, hbeHotel)
	}
}

func encodeRoomKey(roomId, roomTypeId int64, ratePlanCategory string) string {
	return fmt.Sprintf("%d|%d|%s", roomId, roomTypeId, ratePlanCategory)
}

func decodeRoomKey(roomKey string) (roomId, roomTypeId int64, ratePlanCategory string) {

	parts := strings.Split(roomKey, "|")

	roomId, _ = strconv.ParseInt(parts[0], 10, 64)
	roomTypeId, _ = strconv.ParseInt(parts[1], 10, 64)
	ratePlanCategory = parts[2]

	return
}

func mapping_roompriceitem_to_hbe(commissionProvider models.ICommissionProvider, roomPriceItem *RoomPriceItem, hbeRoomType *models.RoomType, los int, specificRoom bool) {

	room := roomPriceItem.RoomPriceInfos[0]
	priceInfo := room.PriceInfos[0]

	roomPrice := From(priceInfo.Prices).Where(func(item interface{}) bool {
		return strings.ToUpper(item.(*Price).Type) == "DISPLAYCURRENCY"
	}).First().(*Price)

	roomRef := encodeRoomKey(room.RoomId, roomPriceItem.RoomTypeId, priceInfo.RatePlanCategory)

	hbeRoomType.Ref = roomRef
	hbeRoomType.ShortRef = roomRef
	hbeRoomType.OriginalRoomCode = roomRef

	hbeRoomType.Description = room.RoomName
	hbeRoomType.Promo = false

	daysWithMeal := From(room.DailyPrices).AggregateWithSeed(0, func(result interface{}, item interface{}) interface{} {
		dailyPrice := item.(*DailyPrice)

		if dailyPrice.MealInfo.NumberOfBreakfast > 0 {
			return result.(int) + 1
		} else {
			return result
		}

	}).(int)

	hbeRoomType.Breakfast = (los == daysWithMeal)

	hbeRoomType.RemainingRooms = 5

	cxlPolicy, shortCxlPolicy, nonRefundable := GenerateCancellationPolicy(commissionProvider, room)

	hbeRoomType.NonRefundable = nonRefundable

	if specificRoom {
		hbeRoomType.CancellationPolicy = cxlPolicy
		//hbeRoomType.FreeCancellationPolicy = cxlPolicy
	} else {
		hbeRoomType.CancellationPolicy = shortCxlPolicy
		hbeRoomType.FreeCancellationPolicy = shortCxlPolicy
	}

	hbeRoomType.Notes = ""

	hbeRoomType.Rate = &models.Rate{}

	hbeRoomType.Rate.PerNight = roomPrice.InclusiveAmount / float32(los)
	hbeRoomType.Rate.PerNightBase = roomPrice.InclusiveAmount / float32(los)

	hbeRoomType.Surcharges = []*models.Surcharge{}
	hbeRoomType.Taxes = []*models.Tax{}

	hbeRoomType.NormalBeddingOccupancy = 2
	hbeRoomType.ExtraBeddingOccupancy = 0
}

func GenerateCancellationPolicyText(commissionProvider models.ICommissionProvider, cxlPolicies []*CancelPolicyInfo) (cxlPolicy, shortCxlPolicy string) {

	var cxlPolicyText, shortCxlPolicyText bytes.Buffer

	cxlPolicyText.WriteString("If you cancel this booking ")

	for i, item := range cxlPolicies {

		if i == 0 {
			shortCxlPolicyText.WriteString(fmt.Sprintf("FREE cancellation till %s", item.StartDate.AddDate(0, 0, -1).Format(DDMMYYYYLayout)))
		}

		penaltyAmount := From(item.PenaltyAmount).Where(func(arg0 interface{}) bool {
			return strings.ToUpper(arg0.(*PenaltyAmount).Type) == "DISPLAYCURRENCY"
		}).First().(*PenaltyAmount)

		cxlPolicyText.WriteString(fmt.Sprintf("from %[1]s until %[2]s, cancellation charge=$%.2f.",
			item.StartDate.Format(DDMMYYYYLayout),
			item.EndDate.Format(DDMMYYYYLayout),
			CalculateCancellationAmount(commissionProvider, penaltyAmount.Amount, 0.0)))
	}

	return cxlPolicyText.String(), shortCxlPolicyText.String()
}

func CalculateCancellationAmount(commissionProvider models.ICommissionProvider, amount, mandatoryFee float32) float32 {

	if amount > 0 {
		return commissionProvider.CalculateSellRate(amount + mandatoryFee)
	} else {
		return 0
	}
}

func GenerateCancellationPolicy(commissionProvider models.ICommissionProvider, room *RoomPriceInfo) (cxlPolicyText, shortCxlPolicyText string, nonRefundable bool) {

	for _, item := range room.CancelPolicyInfos {

		start, errStart := ConvertToDate(item.Start)
		end, errEnd := ConvertToDate(item.End)

		if errStart != nil || errEnd != nil {
			return "", "", true
		}

		item.StartDate = start.AddDate(0, 0, -1)
		item.EndDate = end.AddDate(0, 0, -1)
	}

	cxlPolicies := []*CancelPolicyInfo{}

	From(room.CancelPolicyInfos).Sort(func(i interface{}, j interface{}) bool {
		return i.(*CancelPolicyInfo).StartDate.Before(j.(*CancelPolicyInfo).StartDate)
	}).ToSlice(&cxlPolicies)

	now := time.Now().UTC()

	if cxlPolicies[0].StartDate.Before(now) {
		return "", "", true
	}

	cxlPolicyText, shortCxlPolicyText = GenerateCancellationPolicyText(commissionProvider, cxlPolicies)

	return cxlPolicyText, shortCxlPolicyText, false
}

var IsoLayout string = "2006-01-02"
var DDMMYYYYLayout string = "02/01/2006"
var CxlEndDate string = "2099-12-31T00:00:00"

func ConvertToDate(value string) (time.Time, error) {

	items := strings.Split(value, "T")

	return time.Parse(IsoLayout, items[0])
}
