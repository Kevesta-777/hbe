package dotw

import (
	"bytes"
	"encoding/json"
	"roomres/hbemodels/models"
	roomresutils "roomres/utils"
	"strconv"
	"strings"
	"time"

	//"strconv"
	"fmt"
)

func RefineBoardTypeText(rawBoardTypeText string) string {

	if strings.Contains(strings.ToLower(rawBoardTypeText), "habitaci") &&
		strings.Contains(strings.ToLower(rawBoardTypeText), "desayuno") {

		return "Bed and Breakfast"
	}

	return rawBoardTypeText
}

func ExtractDotwHotelId(fullHotelId string) (hotelId string, cityCode string) {

	hotelCity := roomresutils.ExtractSupplierHotelId(DotwHotelPrefix, fullHotelId)

	items := strings.Split(hotelCity, "|")

	hotelId = items[0]
	//cityCode, _ = strconv.Atoi(items[1])
	cityCode = items[1]

	return
}

func GroupByRateBasis(hotelRooms []*HotelRoom) map[string][]*RateBasis {

	groups := map[string][]*RateBasis{}

	for _, hotelRoom := range hotelRooms {

		for _, roomType := range hotelRoom.RoomTypes {

			for _, rateBasis := range roomType.RateBases {

				key := fmt.Sprintf("%s-%d-%d-%d", roomType.RoomTypeCode, rateBasis.Id, rateBasis.RunNo, rateBasis.RateType.Code)

				if _, ok := groups[key]; !ok {
					groups[key] = []*RateBasis{}
				}

				rateBasis.RoomType = roomType
				groups[key] = append(groups[key], rateBasis)
			}
		}
	}

	return groups
}

func GenerateDotwHotelId(hotelId string, cityCode string) string {

	return fmt.Sprintf("%s|%s", roomresutils.GenerateSupplierHotelId(DotwHotelPrefix, hotelId), cityCode)
}

func EncodeRoomTypeRef(refs *RoomTypeRefs) string {

	data, _ := json.Marshal(refs)

	return string(data)
}

func DecodeRoomTypeRef(refStr string) *RoomTypeRefs {

	var refs RoomTypeRefs

	json.Unmarshal([]byte(refStr), &refs)

	return &refs
}

func IsNonRefundable(now time.Time, items []*CxlPolicyItem) bool {

	for _, item := range items {

		if item.Charge == 0.0 {

			if !item.FromDefined || item.From.Before(now) {
				return false
			}
		}
	}

	return true
}

func GenerateCancellationPolicy(commissionProvider models.ICommissionProvider, rateBasis *RateBasis, numRooms int, defaultCurrency int) (cxlPolicyText, shortCxlPolicyText string, nonRefundable bool, cancellationDeadline string) {

	now := time.Now().UTC()

	for _, item := range rateBasis.CancellationRules {

		dateFrom, errDateFrom := ConvertToDateTime(item.DateFromRaw)
		if errDateFrom == nil {
			item.DateFrom = dateFrom.AddDate(0, 0, -1)
		}

		dateTo, errDateTo := ConvertToDateTime(item.DateToRaw)
		if errDateTo == nil {
			item.DateTo = dateTo.AddDate(0, 0, -1)
		}
	}

	policyItems := GenerateCxlPolicyItems(now, commissionProvider, rateBasis.CancellationRules)

	fmt.Printf("%d - %v \n", len(policyItems), policyItems[0])

	if IsNonRefundable(now, policyItems) {

		return "", "", true, ""
	}

	cxlPolicyText, shortCxlPolicyText, cancellationDeadline = GenerateCancellationPolicyText(now, policyItems, numRooms, defaultCurrency)

	return cxlPolicyText, shortCxlPolicyText, len(shortCxlPolicyText) == 0, cancellationDeadline
}

func GenerateBookingRequestDetails(settings *DotwSettings, foundRateBasises []*RateBasis, bookingRequest *models.BookingRequest) *BookingRequestDetails {

	hotelId, cityCode := ExtractDotwHotelId(bookingRequest.Hotel.HotelId)

	return &BookingRequestDetails{

		FromDate:           bookingRequest.CheckIn,
		ToDate:             bookingRequest.CheckOut,
		Currency:           settings.DefaultCurrency,
		ProductId:          hotelId,
		CityCode:           cityCode,
		InternalBookingRef: bookingRequest.InternalRef,

		Rooms: &BookingRooms{
			No: strconv.Itoa(len(bookingRequest.Hotel.Rooms)),
			RoomItems: func() []*BookingRoom {

				rooms := []*BookingRoom{}

				for i, hbeRoom := range bookingRequest.Hotel.Rooms {

					roomRefs := DecodeRoomTypeRef(hbeRoom.Ref)

					rooms = append(rooms, &BookingRoom{

						RunNo:             strconv.Itoa(i),
						RoomTypeCode:      roomRefs.Refs[i].RoomTypeCode,
						SelectedRateBasis: roomRefs.Refs[i].RateBasisId,
						AllocationDetails: foundRateBasises[i].AllocationDetails,
						SpecialRequests:   &SpecialRequests{Count: 0},

						ExtraBed: func() int {

							if roomRefs.Refs[i].ValidForOccupancy != nil {
								return roomRefs.Refs[i].ValidForOccupancy.ExtraBed
							} else {
								return 0
							}

						}(),

						Adults: func() int {

							if roomRefs.Refs[i].ValidForOccupancy != nil {
								return roomRefs.Refs[i].ValidForOccupancy.Adults
							} else {
								return hbeRoom.Adults
							}

						}(),
						ActualAdults: hbeRoom.Adults,
						Children: &Children{
							No: strconv.Itoa(func() int {

								if roomRefs.Refs[i].ValidForOccupancy != nil &&
									roomRefs.Refs[i].ValidForOccupancy.ExtraBed > 0 &&
									!roomRefs.Refs[i].ValidForOccupancy.IsAdultExtraBed() {
									return hbeRoom.Children - roomRefs.Refs[i].ValidForOccupancy.ExtraBed
								} else {
									return hbeRoom.Children
								}

							}()),
							Items: func() []*Child {

								items := []*Child{}

								j := 0
								for _, guest := range hbeRoom.Guests {

									if guest.IsAdult {
										continue
									}

									items = append(items, &Child{
										RunNo: strconv.Itoa(j),
										Age:   guest.Age,
									})

									j++
								}

								return items

							}()},
						ActualChildren: &ActualChildren{
							No: strconv.Itoa(hbeRoom.Children),
							Items: func() []*Child {

								items := []*Child{}

								j := 0
								for _, guest := range hbeRoom.Guests {
									if guest.IsAdult {
										continue
									}

									items = append(items, &Child{
										RunNo: strconv.Itoa(j),
										Age:   guest.Age})

									j++
								}

								return items

							}()},

						Passengers: func() []*Passenger {

							var requredNames int = roomRefs.Refs[i].RequiredPaxNames
							if requredNames == 0 {
								requredNames = 1
							}

							passengers := []*Passenger{}

							for k, guest := range hbeRoom.Guests {

								/*
									if !guest.IsAdult {
										continue
									}
								*/

								passengers = append(passengers, &Passenger{

									Leading: func() string {
										if k == 0 {
											return "yes"
										}
										return "no"
									}(),
									Salutation: func() int {

										salutation, err := strconv.Atoi(guest.Title)

										if err != nil {
											salutation = 147
										}

										return salutation
									}(),
									FirstName: PrepareArgument(guest.FirstName),
									LastName:  PrepareArgument(guest.LastName),
								})

								/*
									send all pax names always
									if k == requredNames-1 {
										break
									}
								*/
							}

							return passengers
						}(),

						BeddingPreference: 0,
					})

				}

				return rooms
			}(),
		},
	}
}

func PrepareArgument(value string) string {
	return strings.Trim(value, " ")
}

func GenerateCxlPolicyItems(now time.Time, commissionProvider models.ICommissionProvider, rules []*CancellationRule) []*CxlPolicyItem {

	policyItems := []*CxlPolicyItem{}

	for _, rule := range rules {

		policyItems = append(policyItems, &CxlPolicyItem{
			FromDefined: len(rule.DateFromRaw) > 0,
			From:        rule.DateFrom, //.AddDate(0, 0, -1),
			ToDefined:   len(rule.DateToRaw) > 0,
			To:          rule.DateTo, //.AddDate(0, 0, -1),

			Charge:           CalculateCancellationAmount(commissionProvider, rule.GetChargeAmount(), 0),
			CancelRestricted: rule.CancelRestricted,
		})
	}

	return policyItems
}

func GenerateCancellationPolicyText(now time.Time, items []*CxlPolicyItem, numRooms int, defaultCurrency int) (cxlPolicy, shortCxlPolicy, cancellationDeadline string) {

	var cxlPolicyText, shortCxlPolicyText bytes.Buffer

	cxlPolicyText.WriteString("If you cancel this booking ")

	for i, item := range items {

		if i == 0 && item.ToDefined && now.Before(item.To) {
			shortCxlPolicyText.WriteString(fmt.Sprintf("FREE Cancellation till %s", item.To.Format(roomresutils.LayoutDD_Month_YYYY)))
			cancellationDeadline = item.To.Format(roomresutils.LayoutYYYYMMDD)
		}

		itemText := ""

		if item.ToDefined {
			itemText = fmt.Sprintf(" till %s", item.To.Format(roomresutils.LayoutDD_Month_YYYY))
		} else if item.FromDefined {
			itemText = fmt.Sprintf(" from %s", item.From.Format(roomresutils.LayoutDD_Month_YYYY))
		}

		itemChargeText := ""

		if item.CancelRestricted {
			itemChargeText = "cancellation is not refundable"
		} else {
			itemChargeText = fmt.Sprintf("cancellation charge is %s%.2f", getCurrencySign(defaultCurrency), item.Charge*float32(numRooms))
		}

		cxlPolicyText.WriteString(fmt.Sprintf("%s, %s <br />", itemText, itemChargeText))
	}

	return cxlPolicyText.String(), shortCxlPolicyText.String(), cancellationDeadline
}

func GenerateCancellationPolicyText2(items []*CancellationRule) (shortCxlPolicy, cancellationDeadline string) {
	now := time.Now().UTC()
	for _, item := range items {

		dateFrom, errDateFrom := ConvertToDateTime(item.DateFromRaw)
		if errDateFrom == nil {
			item.DateFrom = dateFrom.AddDate(0, 0, -1)
		}

		dateTo, errDateTo := ConvertToDateTime(item.DateToRaw)
		if errDateTo == nil {
			item.DateTo = dateTo.AddDate(0, 0, -1)
		}
	}

	policyItems := []*CxlPolicyItem{}

	for _, rule := range items {

		policyItems = append(policyItems, &CxlPolicyItem{
			FromDefined: len(rule.DateFromRaw) > 0,
			From:        rule.DateFrom, //.AddDate(0, 0, -1),
			ToDefined:   len(rule.DateToRaw) > 0,
			To:          rule.DateTo, //.AddDate(0, 0, -1),

			Charge:           rule.GetChargeAmount(),
			CancelRestricted: rule.CancelRestricted,
		})
	}

	if IsNonRefundable(now, policyItems) {

		return "", ""
	}

	var shortCxlPolicyText bytes.Buffer

	for i, item := range policyItems {

		if i == 0 && item.ToDefined && now.Before(item.To) {
			shortCxlPolicyText.WriteString(fmt.Sprintf("FREE Cancellation till %s", item.To.Format(roomresutils.LayoutDD_Month_YYYY)))
			cancellationDeadline = item.To.Format(roomresutils.LayoutYYYYMMDD)
		}
	}

	return shortCxlPolicyText.String(), cancellationDeadline
}
func ConvertToDate(value string) (time.Time, error) {

	items := strings.Split(value, " ")

	return time.Parse(IsoLayout, items[0])
}

func ConvertToDate2(value string) time.Time {

	ret, _ := time.Parse(IsoLayout, value)

	return ret
}

func ConvertToDateTime(value string) (time.Time, error) {

	return time.Parse(DateTimeLayout, value)
}

func CalculateCancellationAmount(commissionProvider models.ICommissionProvider, amount, mandatoryFee float32) float32 {

	if amount > 0 {
		return commissionProvider.CalculateSellRate(amount + mandatoryFee)
	} else {
		return 0
	}
}

func GenerateBookingDetailsByBookingRequest(settings *DotwSettings, bookingRequest *models.BookingRequest) *BookingDetails {

	bookingDetails := &BookingDetails{
		FromDate: bookingRequest.CheckIn,
		ToDate:   bookingRequest.CheckOut,
		Currency: settings.DefaultCurrency,
	}

	bookingDetails.Rooms = &Rooms{RoomItems: []*Room{}}

	var rooms int = 0

	for i, hbeRoom := range bookingRequest.Hotel.Rooms {

		roomRefs := DecodeRoomTypeRef(hbeRoom.Ref)

		guest := hbeRoom.Guests[0]

		room := &Room{
			PassengerCountryOfResidence: func() int {
				code, _ := strconv.Atoi(guest.CountryOfResidencyInternalCode)
				return code
			}(),
			PassengerNationality: func() int {
				code, _ := strconv.Atoi(guest.CountryOfNationalityInternalCode)
				return code
			}(),
			RunNo:  strconv.Itoa(i),
			Adults: hbeRoom.Adults,
			Children: &Children{
				No: strconv.Itoa(hbeRoom.Children),
				Items: func() []*Child {

					items := []*Child{}

					j := 0
					for _, child := range hbeRoom.Guests {

						if child.IsAdult {
							continue
						}

						items = append(items, &Child{
							RunNo: strconv.Itoa(j),
							Age:   child.Age,
						})

						j++
					}

					return items
				}(),
			},
			RateBasis: -1,
		}

		if roomRefs != nil {

			room.RoomTypeSelected = &RoomTypeSelected{
				RateTypeCode:      roomRefs.Refs[i].RoomTypeCode,
				AllocationDetails: roomRefs.Refs[i].Allocation,
				SelectedRateBasis: roomRefs.Refs[i].RateBasisId,
			}
		}

		rooms++

		bookingDetails.Rooms.RoomItems =
			append(bookingDetails.Rooms.RoomItems, room)
	}

	bookingDetails.Rooms.No = strconv.Itoa(rooms)

	return bookingDetails
}

func GenerateBookingDetails(settings *DotwSettings, hotelSearchRequest *models.HotelSearchRequest) *BookingDetails {

	bookingDetails := &BookingDetails{
		FromDate: hotelSearchRequest.CheckIn,
		ToDate:   hotelSearchRequest.CheckOut,
		Currency: settings.DefaultCurrency,
	}

	//Rooms blocking logic
	/*	var roomRefs *RoomTypeRefs

		if len(hotelSearchRequest.SpecificRoomRefs) > 0 {
			roomRefs = DecodeRoomTypeRef(hotelSearchRequest.SpecificRoomRefs[0])
		}
	*/
	bookingDetails.Rooms = &Rooms{RoomItems: []*Room{}}

	maxCapacityRoom := models.FindMaxCapacityRoomRequest(hotelSearchRequest.RequestedRooms)

	var rooms int = 0

	for i, _ := range hotelSearchRequest.RequestedRooms {

		room := &Room{
			PassengerCountryOfResidence: settings.DefaultResidency,
			PassengerNationality:        settings.DefaultNationality,
			RunNo:                       strconv.Itoa(i),
			Adults:                      maxCapacityRoom.Adults,
			Children: &Children{
				No: strconv.Itoa(maxCapacityRoom.Children),
				Items: func() []*Child {

					items := []*Child{}

					for j, childAge := range maxCapacityRoom.ChildAges {

						items = append(items, &Child{
							RunNo: strconv.Itoa(j),
							Age:   childAge.Age,
						})
					}

					return items
				}(),
			},
			RateBasis: -1,
		}

		/*		if roomRefs != nil {

					if lock {
						room.RoomTypeSelected = &RoomTypeSelected{
							RateTypeCode:      roomRefs.Refs[0].RoomTypeCode,
							AllocationDetails: roomRefs.Refs[0].Allocation,
							SelectedRateBasis: roomRefs.Refs[0].RateBasisId,
						}
					}
				}
		*/
		rooms += 1

		bookingDetails.Rooms.RoomItems =
			append(bookingDetails.Rooms.RoomItems, room)
	}

	bookingDetails.Rooms.No = strconv.Itoa(rooms)

	return bookingDetails
}

func CheckRoomLocks(roomIndex int, hotelSearchResponse *HotelSearchResponse, roomTypeCode string, rateBasisId int) *RateBasis {

	for i, room := range hotelSearchResponse.Hotel.Rooms {

		if i != roomIndex {
			continue
		}

		for _, roomType := range room.RoomTypes {

			if roomType.RoomTypeCode == roomTypeCode {

				for _, rateBasis := range roomType.RateBases {

					if rateBasis.Id == rateBasisId && rateBasis.IsChecked() {

						return rateBasis
					}
				}
			}
		}
	}

	return nil
}

func CheckBookingLocks(hbeBookingRequest *models.BookingRequest, hotelSearchResponse *HotelSearchResponse) []*RateBasis {

	foundRateBasises := []*RateBasis{}

	// check to avoid a failure
	if hotelSearchResponse == nil || hotelSearchResponse.Hotel == nil || hotelSearchResponse.Hotel.Rooms == nil {
		return foundRateBasises
	}

	for i, hbeRoom := range hbeBookingRequest.Hotel.Rooms {

		roomRefs := DecodeRoomTypeRef(hbeRoom.Ref)

		if rateBasis := CheckRoomLocks(i, hotelSearchResponse, roomRefs.Refs[0].RoomTypeCode, roomRefs.Refs[0].RateBasisId); rateBasis != nil {
			foundRateBasises = append(foundRateBasises, rateBasis)
		}
	}

	return foundRateBasises
}

func getCurrencySign(currencyCode int) string {
	if currencyCode == 373 || currencyCode == 520 {
		return "$"
	}

	// INR currency
	if currencyCode == 433 {
		return "₹"
	}

	return "$"
}
