package restel

import (
	"encoding/json"
	"fmt"
	"roomres/hbemodels/models"
	"time"

	"strings"

	. "github.com/ahmetb/go-linq"
)

func mapping_hbe_to_searchrequest(hotelSearchRequest *models.HotelSearchRequest) []*SearchRequest {
	var searchRequests []*SearchRequest
	idx := 0
	for idx = 0; idx < len(hotelSearchRequest.HotelIds); idx++ {
		searchRequests = append(searchRequests, &SearchRequest{
			RestelSearchParam: HbeToRestelHotelSearchRequest(hotelSearchRequest, idx),
		})
	}

	//fmt.Printf("multiple search requests count : %d\n", len(searchRequests))
	return searchRequests
}

func RestelSearchRequestToHbeSearchRequest(restelHotelSearchRequest *RestelHotelSearchRequest) *models.HotelSearchRequest {
	tempCheckIn, _ := time.Parse("01/02/2006", restelHotelSearchRequest.CheckInDate)
	tempCheckOut, _ := time.Parse("01/02/2006", restelHotelSearchRequest.CheckOutDate)

	var hotelIds []string
	hotelIds = append(hotelIds, restelHotelSearchRequest.Country)
	hotelIds = append(hotelIds, restelHotelSearchRequest.Province)
	hotelIds = append(hotelIds, restelHotelSearchRequest.Affiliation)
	hotelIds = append(hotelIds, restelHotelSearchRequest.UserCode)
	hotelIds = append(hotelIds, restelHotelSearchRequest.Hotel)

	var externalRefs []string
	externalRefs = append(externalRefs, ConvertIntToString(restelHotelSearchRequest.Category))
	externalRefs = append(externalRefs, ConvertIntToString(restelHotelSearchRequest.Radius))
	externalRefs = append(externalRefs, ConvertIntToString(restelHotelSearchRequest.Language))
	externalRefs = append(externalRefs, ConvertIntToString(restelHotelSearchRequest.CompressedXML))
	externalRefs = append(externalRefs, ConvertIntToString(restelHotelSearchRequest.Information))

	var roomRequests []*models.RoomRequest
	if restelHotelSearchRequest.Type1RoomNumber > 0 {
		tempStrs := strings.Split(restelHotelSearchRequest.Type1Guest, "-")
		childAgeStrs := strings.Split(restelHotelSearchRequest.Type1ChildAges, ",")
		var ChildAges []*models.ChildAge
		for _, ele := range childAgeStrs {
			ChildAges = append(ChildAges, &models.ChildAge{Age: ConvertStringToInt(ele)})
		}
		roomRequests = append(roomRequests, &models.RoomRequest{
			Adults:    ConvertStringToInt(tempStrs[0]),
			Children:  ConvertStringToInt(tempStrs[1]),
			ChildAges: ChildAges,
		})
	}

	if restelHotelSearchRequest.Type2RoomNumber > 0 {
		tempStrs := strings.Split(restelHotelSearchRequest.Type2Guest, "-")
		childAgeStrs := strings.Split(restelHotelSearchRequest.Type2ChildAges, ",")
		var ChildAges []*models.ChildAge
		for _, ele := range childAgeStrs {
			ChildAges = append(ChildAges, &models.ChildAge{Age: ConvertStringToInt(ele)})
		}
		roomRequests = append(roomRequests, &models.RoomRequest{
			Adults:    ConvertStringToInt(tempStrs[0]),
			Children:  ConvertStringToInt(tempStrs[1]),
			ChildAges: ChildAges,
		})
	}

	if restelHotelSearchRequest.Type3RoomNumber > 0 {
		tempStrs := strings.Split(restelHotelSearchRequest.Type3Guest, "-")
		childAgeStrs := strings.Split(restelHotelSearchRequest.Type3ChildAges, ",")
		var ChildAges []*models.ChildAge
		for _, ele := range childAgeStrs {
			ChildAges = append(ChildAges, &models.ChildAge{Age: ConvertStringToInt(ele)})
		}
		roomRequests = append(roomRequests, &models.RoomRequest{
			Adults:    ConvertStringToInt(tempStrs[0]),
			Children:  ConvertStringToInt(tempStrs[1]),
			ChildAges: ChildAges,
		})
	}

	return &models.HotelSearchRequest{
		//SessionId string `json:"SessionId"`
		//IpAddress string `json:"IpAddress"`
		//UserAgent string `json:"UserAgent"`

		//AgencyId   int `json:"AgencyId"`
		//ProviderId int `json:"ProviderId"`
		CheckIn:        tempCheckIn.Format("2006-01-02"),
		CheckOut:       tempCheckOut.Format("2006-01-02"),
		RequestedRooms: roomRequests,
		//Lat              float32        `json:"Lat"`
		//Lon              float32        `json:"Lon"`
		HotelIds:     []string{strings.Join(hotelIds, "|")},
		ExternalRefs: externalRefs,
		//ExternalRefs     []string       `json:"ExternalRefs"`
		//CurrencyCode     string         `json:"CurrencyCode"`
		//SpecificRoomRefs []string       `json:"SpecificRoomRefs"`
		//Details          bool           `json:"Details"`
		//Packaging        bool           `json:"Packaging"`

		//SortType string `json:"SortType"`

		//AutocompleteId     string `json:"AutocompleteId"`
		//HotelFilterId      string `json:"HotelFilterId"`
		//RecommendationOnly bool   `json:"RecommendationOnly"`

		SingleHotelSearch: false,
		SingleHotelFilter: false,
		//SingleHotelId     int  `json:"-"`

		//MaxPrice    float32   `json:"MaxPrice"`
		//MinPrice    float32   `json:"MinPrice"`
		//StarRatings []float32 `json:"StarRatings"`

		PageIndex: 1,
		PageSize:  10,
	}
}

func HbeToRestelHotelSearchRequest(hbeSearchRequest *models.HotelSearchRequest, idx int) *RestelHotelSearchRequest {
	tempCheckIn, _ := time.Parse("2006-01-02", hbeSearchRequest.CheckIn)
	tempCheckOut, _ := time.Parse("2006-01-02", hbeSearchRequest.CheckOut)

	hotelIds := hbeSearchRequest.HotelIds
	hotelIdIndexes := strings.Split(GetRawHotelId(hotelIds[idx]), "|")

	ret := &RestelHotelSearchRequest{
		Hotel:        hotelIdIndexes[0] + "#",
		Country:      hotelIdIndexes[1],
		Province:     hotelIdIndexes[2],
		Poblacion:    "",
		Category:     0, //ConvertStringToInt(hotelIdIndexes[5]),
		Radius:       9, //ConvertStringToInt(hotelIdIndexes[6]),
		CheckInDate:  tempCheckIn.Format("01/02/2006"),
		CheckOutDate: tempCheckOut.Format("01/02/2006"),
		//Group           string `xml:"marca"`
		Type1RoomNumber: 0,
		Type1Guest:      "0",
		//Type1ChildAges  string `xml:"edades1"`
		Type2RoomNumber: 0,
		Type2Guest:      "0",
		//Type2ChildAges  string `xml:"edades2"`
		Type3RoomNumber: 0,
		Type3Guest:      "0",
		//Type3ChildAges  string `xml:"edades3"`
		Language:        2,
		Duplicated:      1, // int    `xml:"duplicidad"`
		CompressedXML:   2,
		Information:     0,
		Refundable:      0, //1, //0, //ConvertStringToInt(hotelIdIndexes[7]),
		CompoundHotelId: GetRawHotelId(hotelIds[idx]),
	}

	roomRequests := hbeSearchRequest.RequestedRooms

	//fmt.Printf("Count of room request : %d\n", len(roomRequests))

	if len(roomRequests) >= 1 {

		maxCapacityRoom := models.FindMaxCapacityRoomRequest(roomRequests)

		//roomRequest := roomRequests[0]
		roomRequest := maxCapacityRoom

		ret.Type1RoomNumber = len(roomRequests) //1
		ret.Type1Guest = ConvertIntToString(roomRequest.Adults) + "-" + ConvertIntToString(roomRequest.Children)
		var childAges []string

		for _, room := range hbeSearchRequest.RequestedRooms {
			if room.ChildAges != nil {
				for _, chlidAge := range room.ChildAges {
					childAges = append(childAges, ConvertIntToString(chlidAge.Age))
				}
			}

			if len(room.ChildAges) < len(roomRequest.ChildAges) {
				for i := 0; i < (len(roomRequest.ChildAges) - len(room.ChildAges)); i++ {
					childAges = append(childAges, ConvertIntToString(room.ChildAges[i].Age))
				}
			}
		}
		ret.Type1ChildAges = strings.Join(childAges, ",")
	}

	/*
		if len(roomRequests) >= 2 {
			roomRequest := roomRequests[1]
			ret.Type2RoomNumber = 1
			ret.Type2Guest = ConvertIntToString(roomRequest.Adults) + "-" + ConvertIntToString(roomRequest.Children)
			if roomRequest.ChildAges != nil {
				var childAges []string

				for _, chlidAge := range roomRequest.ChildAges {
					childAges = append(childAges, ConvertIntToString(chlidAge.Age))
				}

				ret.Type2ChildAges = strings.Join(childAges, ",")
			}
		}

		if len(roomRequests) >= 3 {
			roomRequest := roomRequests[2]
			ret.Type3RoomNumber = 1
			ret.Type3Guest = ConvertIntToString(roomRequest.Adults) + "-" + ConvertIntToString(roomRequest.Children)
			if roomRequest.ChildAges != nil {
				var childAges []string

				for _, chlidAge := range roomRequest.ChildAges {
					childAges = append(childAges, ConvertIntToString(chlidAge.Age))
				}

				ret.Type3ChildAges = strings.Join(childAges, ",")
			}
		}*/

	return ret
}

const (
	MinChildAge              int = 2
	MaxNumberOfPaxPerBooking int = 9
)

func CheckMaxNumberOfPax(hotelSearchRequest *models.HotelSearchRequest) bool {

	totalPax := 0

	for _, hbeRequestedRoom := range hotelSearchRequest.RequestedRooms {

		totalPax += hbeRequestedRoom.Adults + len(hbeRequestedRoom.ChildAges)
	}

	//fmt.Printf("CheckMaxNumberOfPax - %d, %d\n", totalPax, MaxNumberOfPaxPerBooking)
	return totalPax <= MaxNumberOfPaxPerBooking
}

func CheckMaxNumberOfRooms(hotelSearchRequest *models.HotelSearchRequest) bool {

	//fmt.Printf("CheckMaxNumberOfRooms - %d\n", len(hotelSearchRequest.RequestedRooms))
	return len(hotelSearchRequest.RequestedRooms) >= 1
}

func (m *RestelClient) mapping_searchresponse_to_hbe(
	searchResponse *SearchResponse,
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hbeHotelSearchResponse *models.HotelSearchResponse,
	cancelFeeResponses []*CancelFeeDetailResponse,
	//logScope roomresutils.ILog
) {
	roomTypes := 0

	for _, hotel := range searchResponse.ParamResult.HotelResults.Hotels {

		hbeHotel := &models.Hotel{}

		m.mapping_hotel_to_hbe(
			hbeHotelSearchRequest,
			hotel,
			hbeHotel,
			cancelFeeResponses,
			//logScope,
		)

		if hbeHotel.CheapestRoom != nil {
			hbeHotelSearchResponse.Hotels = append(hbeHotelSearchResponse.Hotels, hbeHotel)
			roomTypes += len(hbeHotel.RoomTypes)
		}
	}

	fmt.Printf("Result : %d Hotel(s), %d Room Type(s)\n", len(hbeHotelSearchResponse.Hotels), roomTypes)
}

func (m *RestelClient) mapping_hotel_to_hbe(
	hbeHotelSearchRequest *models.HotelSearchRequest,
	hotelResult *HotelResult,
	hbeHotel *models.Hotel,
	roomCxlResponses []*CancelFeeDetailResponse,
	//logScope roomresutils.ILog
) {
	hbeHotel.HotelId = hotelResult.HotelCode
	hbeHotel.CustomTag = hotelResult.HotelAffiliation

	hbeRoomTypes := []*models.RoomType{}
	//checkOut, _ := time.Parse("2006-01-02", hbeHotelSearchRequest.CheckOut)
	//checkIn, _ := time.Parse("2006-01-02", hbeHotelSearchRequest.CheckIn)

	//deltaDays := float32(math.Floor(checkOut.Sub(checkIn).Hours() / 24))
	deltaDays := hbeHotelSearchRequest.GetLos()

	var searchRoomRefs []*RoomLine

	if hbeHotelSearchRequest.Details && len(hbeHotelSearchRequest.SpecificRoomRefs) > 0 {
		for _, roomRefStr := range hbeHotelSearchRequest.SpecificRoomRefs {
			var shortRoomRef RoomLine
			err := json.Unmarshal([]byte(roomRefStr), &shortRoomRef)
			if err != nil {
				fmt.Printf("Cannot parse specialRoomRef = %s\n", roomRefStr)
			} else {
				searchRoomRefs = append(searchRoomRefs, &shortRoomRef)
			}
		}
		hbeHotel.Notes = hotelResult.CityTax
	}

	for _, roomPlan := range hotelResult.HotelRestrict.RoomPlans {
		roomLines := roomPlan.RoomLine
		for _, roomLine := range roomLines {
			roomLine.RoomTypeCode = roomPlan.RoomType
			roomLine.RoomName = roomPlan.RoomDesc
			Ref, _ := json.Marshal(roomLine)

			total := ConvertStringToFloat32(roomLine.PlanPrice)
			perNight := (total / float32(deltaDays)) / float32(len(hbeHotelSearchRequest.RequestedRooms))
			roomType := &models.RoomType{
				Rate: &models.Rate{
					PerNight:     perNight,
					PerNightBase: perNight,
					Total:        total,
					CurrecyCode:  roomLine.Currency,
				},

				Breakfast:     IsMealIncluded(roomLine.MealPlanType),
				BoardTypeText: MealTypeName(roomLine.MealPlanType),

				Description: roomPlan.RoomDesc,
				Nights:      int(deltaDays),
				Ref:         string(Ref),
			}

			if len(searchRoomRefs) > 0 {

				found := false

				for _, v := range searchRoomRefs {

					if v.IsEqual(roomLine) {
						found = true
						break
					}
				}

				if !found {
					continue
				}
			}

			if hbeHotelSearchRequest.Details && len(hbeHotelSearchRequest.SpecificRoomRefs) > 0 {
				//set cancellation policy here
				roomCxlResponse := From(roomCxlResponses).
					SingleWith(
						func(f interface{}) bool {
							hashText := GetStringArrayHash(roomLine.CompressedAvailability)
							return f.(*CancelFeeDetailResponse).CancelFeeDetailResponseParam.RequestKey == hashText
						},
					).(*CancelFeeDetailResponse)

				if roomCxlResponse != nil && len(roomCxlResponse.CancelFeeDetailResponseParam.CancelPolicies) > 0 {
					roomType.FreeCancellationPolicy, roomType.CancellationDeadline = GetFreeCancelDate(
						roomCxlResponse.CancelFeeDetailResponseParam.CancelPolicies,
						hbeHotelSearchRequest.CheckIn,
					)

					finalTotal := m.CommissionProvider.CalculateSellRate(total)

					roomType.CancellationPolicy = GenerateCancellationPolicyShort(
						roomCxlResponse.CancelFeeDetailResponseParam.CancelPolicies,
						hbeHotelSearchRequest.CheckIn, perNight, finalTotal)

					if roomType.CancellationDeadline == "" || time.Now().After(models.ConvertToDate(roomType.CancellationDeadline)) {
						roomType.NonRefundable = true
						roomType.FreeCancellationPolicy = ""
					}

				} else {
					roomType.NonRefundable = true
				}

				roomType.Notes = hotelResult.CityTax
			}

			if roomType.CancellationDeadline == "" {
				roomType.NonRefundable = true
			}

			hbeRoomTypes = append(hbeRoomTypes, roomType)
		}
	}

	if len(hbeRoomTypes) == 0 {
		return
	}

	From(hbeRoomTypes).OrderBy(func(roomType interface{}) interface{} {
		return roomType.(*models.RoomType).Rate.PerNight
	}).ToSlice(&hbeHotel.RoomTypes)

	//ShortRefs set as incremental number
	for idx, roomType := range hbeHotel.RoomTypes {
		roomType.ShortRef = ConvertIntToString(idx + 1)
		roomType.OriginalRoomCode = ConvertIntToString(idx + 1)
	}

	if len(hbeHotel.RoomTypes) > 0 {
		//fmt.Println(len(hbeHotel.RoomTypes))
		hbeHotel.CheapestRoom = hbeHotel.RoomTypes[0]
	}

	if !hbeHotelSearchRequest.Details {
		hbeHotel.RoomTypes = []*models.RoomType{}

		if hbeHotel.CheapestRoom != nil {
			hbeHotel.CheapestRoom.Ref = ""
			hbeHotel.CheapestRoom.ShortRef = ""
		}
	}
}

func GroupSearchRequestsByCity(searchRequests []*SearchRequest) []*SearchRequest {

	searchRequestsByCity := map[string]*SearchRequest{}

	for _, searchRequest := range searchRequests {

		key := searchRequest.RestelSearchParam.Province
		if _, ok := searchRequestsByCity[key]; !ok {

			searchRequstByCity := searchRequest.Clone()
			searchRequstByCity.RestelSearchParam.Hotel = ""

			searchRequestsByCity[key] = searchRequstByCity
		}

		searchRequestsByCity[key].RestelSearchParam.Hotel += searchRequest.RestelSearchParam.Hotel
	}

	results := []*SearchRequest{}

	for _, searchRequestByCity := range searchRequestsByCity {
		results = append(results, searchRequestByCity)
	}

	return results
}

func SplitBatchSearchRequests(searchRequests []*SearchRequest, maxBatchSize int) []*SearchRequest {

	batches := []*SearchRequest{}

	for _, searchRequest := range searchRequests {

		batches = append(batches, SplitBatchSearchRequest(searchRequest, maxBatchSize)...)
	}

	return batches
}

func SplitBatchSearchRequest(searchRequest *SearchRequest, maxBatchSize int) []*SearchRequest {

	batches := []*SearchRequest{}

	var counter int = 0
	var hotels = delete_empty(strings.Split(searchRequest.RestelSearchParam.Hotel, "#"))
	for counter < len(hotels) {

		batch := searchRequest.Clone()

		var batchSize int = maxBatchSize
		if counter+batchSize > len(hotels) {

			batchSize = len(hotels) - counter
		}

		batchHotels := hotels[counter : counter+batchSize]
		batch.RestelSearchParam.Hotel = strings.Join(batchHotels, "#") + "#"

		batches = append(batches, batch)

		counter += batchSize
	}

	return batches
}
