package main

import (
	"fmt"
	"github.com/joho/godotenv"
	"log"
	"roomres/action"
	"roomres/hbemodels/models"
	"roomres/providers/agoda"
	"strings"
	"time"
)

type TestC struct {
	Qqq int
}

const (
	hb_room1 = "20210222|20210226|W|280|133762|STU.DX|FIT ALL RO1|RO||1~1~0||N@05~~2304bd~-1596639165~N~~~F7DED7BE66F84E4159771376312102PAAU000000100010001052304bd"
	hb_room2 = "20210228|20210304|W|280|133762|STU.DX|FIT ALL RO1|RO||1~1~0||N@05~A-SIC~2444ae~-307850018~N~~~717A0E819D1F4A6160073674352203NWAU000000100010002052444ae"

	agoda_room = "68eb5cee47e16697a566ce05a92214209b02a25f93e8028f3948905ebdb2996cdc00cc0d03a4829df7c3390a2997b9ad523419a84e48e803b2b5da63c96d6a83f26642e4d0a94263a2330625186fc3feb0234758a19955ee85818c708b8e5c425abee953b30ba0b8d0ac0646786af9059086777d2491d4fbf9c9e723e1bdfee68c3b957372afe8bc850b4b069953a9a8f74982a3a5cee45b297f5bb82db689c98642fa417ed45924b26297aa1d7a0e800e36417b8dba7878a4c85eb0e29f4617b5952b8d669589f1972839e3baab2cd05f33f592b1b2e60b15c5ea4f998993a3be4b6a3e361ca7fdcbba1a3dde5990ad3947b7d307b6f4272224ffe6ce65e7261087e79cb62b3e517ca9e2532bdf506abff964469158979f34802156fb0dcf6afd2be6a962b69d22f838be30bb7634bf58c231f92447882aad4ca46ef7c13f174503a8b9c3167e329cd0e38f5ede6e38633950a8712ed64397b3cce680746d140e8fb75d8ecad9e85c4f9aea4fabdffaf1d8006c00a131b3bd258a9a13836f907ad5da792c74515fb379c7840a8b9a9284cb422ba8bbdeb9c34eb351a0a5a3807275bd5aee2af91498de48eea8787b042af59b786abdc115ffbf648fb8fe9d107b82b932c769ddfab7b6620162d501110bba05ed0867e993b9008527698e449ed74122a3"

	dotw_room = `{"refs":[{"allocation":"1600839032002522B1010B0","roomtypecode":"179605985","ratebasisid":0,"ratebasisrunno":0,"validForOccupancy":null,"RequiredPaxNames":1}]}`

	webbed_room = "8d1c65b0165990dd09ebc2a1210c5919b762b7f1441284cda2117c0870c081f06d005128ad6a49efb479254c1e9da1a7d306b775a636c23e1b8c90cbe277eb291a24db21c5dfad5de1076e7f20ea742a73b4da9b93e35afa2bb14afc4553fbef5f4fd77a82280f1dd74d4287665c54aaa155682cba337fee548f9f556b5c3991f697e6eb"

	rapid_room = `{"room_id":"201656735","rate_id":"209890264","total_price":"718.80","room_name":"Deluxe Suite (Subject to 2 Double Beds or 1 KingBed)"}`

	derby_room = `{"roomId":"SPLVK","rateId":"1:H/DEU/LRANN","roomName":"","rateName":"","occupancy":{"maxAdult":4,"maxChild":3,"maxOccupancy":4},"currency":"AUD","mealPlan":"RO","amountBeforeTax":null,"amountAfterTax":[202]}`

	restel_room = `{"RoomTypeCode":"02","RoomName":"Executive Room","MealPlanType":"OB","PlanPrice":"243.46","Currency":"DA","Status":"OK","MinPrice":"","FeeRate":"0","CompressedAvailability":["02#1#IG#243.46#0#OB#OK#20211110#20211111#DA#2-0#1[ALM]4308#SA|false|AU|2#CEB5AAEC15881D7E9BA8F9FDBAE1A42C51925BE658782141CF92BE78F3F1A7DE#006693#"]}`

	hoteldo_room = `{"roomType":"BPDGV","mealplan":"BB","marketid":"MAYORIST","contract":1,"currency":"US","amount":252.63158,"status":"AV","ratekey":"BPDGVBB","roomsCount":1,"paxCount":"A2C0-"}`

	ta_room = `{"ProductCode":"MIAHRIUSN","ProductDate":"2020-11-18","MealPlan":"BB- BREAKFAST BUFFET","RoomType":"DELUXE CITY VIEW KING","ChildAge":0,"FamilyPlan":"N","NonRefundable":0,"MaxOccupancy":2,"AverageNightlyRate":113.4}`
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}


	var current = time.Now()
	fmt.Println(current.Format("2006-01-02T15:04:05"))

	rateCode := HB_ExtractComparableRateCode(hb_room1)
	fmt.Println(rateCode)

	//fmt.Println(AGODA_ExtractComparableRateCode(agoda_room))

	fmt.Println(action.DOTW_ExtractComparableRateCode(dotw_room, true, true))

	fmt.Println(action.WEBBED_ExtractComparableRateCode(webbed_room, true, true))

	fmt.Println(action.RAPID_ExtractComparableRateCode(rapid_room, true, true))

	fmt.Println(action.DERBY_ExtractComparableRateCode(derby_room, true, true))

	fmt.Println(action.RESTEL_ExtractComparableRateCode(restel_room, true, true))

	fmt.Println(action.HOTELDO_ExtractComparableRateCode(hoteldo_room, true, true))

	fmt.Println(action.TA_ExtractComparableRateCode(ta_room, true, true))

	CheckMaxCapacity()
}

func HB_ExtractComparableRateCode(originalRateCode string) string {

	parts := strings.Split(originalRateCode, "|")

	fmt.Println(parts, len(parts))

	if len(parts) != 12 {
		return originalRateCode
	}

	return strings.Join(parts[2:11], "|")
}

func AGODA_ExtractComparableRateCode(originalRateCode string) string {

	var roomRef agoda.RoomRef

	agoda.DecodeRoomTypeRefObject(originalRateCode, &roomRef)

	if roomRef.Id != "" {

		return fmt.Sprintf("6_%s", roomRef.Id)
	}

	return originalRateCode
}


func CheckMaxCapacity() {

	roomRequests := []*models.RoomRequest{
		/*&hbecommon.RoomRequest{
			Adults:             1,
			Children:           2,
			Cots:               0,
			ChildAges:          []*hbecommon.ChildAge{&hbecommon.ChildAge{Age: 13}, &hbecommon.ChildAge{Age: 16}},
			RequestedBedTypeId: "",
		},*/
		&models.RoomRequest{
			Adults:             2,
			Children:           0,
			Cots:               0,
			RequestedBedTypeId: "",
		},
		&models.RoomRequest{
			Adults:             1,
			Children:           1,
			Cots:               0,
			ChildAges:          []*models.ChildAge{&models.ChildAge{Age: 14}},
			RequestedBedTypeId: "",
		},
/*
		&hbecommon.RoomRequest{
			Adults:             1,
			Children:           3,
			Cots:               0,
			ChildAges:          []*hbecommon.ChildAge{&hbecommon.ChildAge{Age: 14}, &hbecommon.ChildAge{Age: 15}, &hbecommon.ChildAge{Age: 17}},
			RequestedBedTypeId: "",
		},*/

	}

	maxRoomRequest := models.FindMaxCapacityRoomRequest(roomRequests)

	fmt.Println("max room request", maxRoomRequest, len(maxRoomRequest.ChildAges))
}
