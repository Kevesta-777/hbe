package action

import (
	"bytes"
	"fmt"
	"roomres/hbemodels/models"
	"roomres/providers/agoda"
	"roomres/providers/derby"
	"roomres/providers/dotw"
	"roomres/providers/hoteldo"
	"roomres/providers/rapid"
	"roomres/providers/restel"
	"roomres/providers/ta"
	"roomres/providers/webbed"
	"strings"
)

func ExtractComparableRateCodeFromOriginalRateOrActual(
	providerId int,
	originalRateCode string,
	originalActualRateCode string,
	includeBreakfast bool,
	nonRefundable bool) string {

	if originalActualRateCode != "" {

		return ExtractComparableRateCode(providerId, originalActualRateCode, includeBreakfast, nonRefundable)
	}

	return ExtractComparableRateCode(providerId, originalRateCode, includeBreakfast, nonRefundable)
}

func ExtractComparableRateCode(providerId int, originalRateCode string, includeBreakfast bool, nonRefundable bool) string {

	if providerId == models.Hotelbeds {
		return HB_ExtractComparableRateCode(originalRateCode, includeBreakfast, nonRefundable)
	}

	if providerId == models.Agoda {
		return AGODA_ExtractComparableRateCode(originalRateCode, includeBreakfast, nonRefundable)
	}

	if providerId == models.DOTW || providerId == models.DOTWPromo {
		return DOTW_ExtractComparableRateCode(originalRateCode, includeBreakfast, nonRefundable)
	}

	if providerId == models.Webbeds {
		return WEBBED_ExtractComparableRateCode(originalRateCode, includeBreakfast, nonRefundable)
	}

	if providerId == models.RapidOTA || providerId == models.RapidPKG {
		return RAPID_ExtractComparableRateCode(originalRateCode, includeBreakfast, nonRefundable)
	}

	if providerId == models.DerbyFlightcentre {
		return DERBY_ExtractComparableRateCode(originalRateCode, includeBreakfast, nonRefundable)
	}

	if providerId == models.Restel {
		return RESTEL_ExtractComparableRateCode(originalRateCode, includeBreakfast, nonRefundable)
	}

	if providerId == models.Hoteldo {
		return HOTELDO_ExtractComparableRateCode(originalRateCode, includeBreakfast, nonRefundable)
	}

	if providerId == models.TeamAmerica {
		return TA_ExtractComparableRateCode(originalRateCode, includeBreakfast, nonRefundable)
	}

	return originalRateCode
}

func ExtractRoomCode(providerId int, originalRateCode string) string {

	if providerId == models.Hotelbeds {
		return HB_ExtractRoomCode(originalRateCode)
	}

	if providerId == models.Agoda {
		return AGODA_ExtractRoomCode(originalRateCode)
	}

	/*
		if providerId == hbecommon.DOTW {
			return DOTW_ExtractComparableRateCode(originalRateCode, includeBreakfast, nonRefundable)
		}

	*/

	if providerId == models.Webbeds {
		return WEBBED_ExtractRoomCode(originalRateCode)
	}

	if providerId == models.RapidOTA || providerId == models.RapidPKG {
		return RAPID_ExtractRoomCode(originalRateCode)
	}

	/*
		if providerId == hbecommon.DerbyFlightcentre {
			return DERBY_ExtractComparableRateCode(originalRateCode, includeBreakfast, nonRefundable)
		}

		if providerId == hbecommon.Restel {
			return RESTEL_ExtractComparableRateCode(originalRateCode, includeBreakfast, nonRefundable)
		}

		if providerId == hbecommon.Hoteldo {
			return HOTELDO_ExtractComparableRateCode(originalRateCode, includeBreakfast, nonRefundable)
		}

		if providerId == hbecommon.TeamAmerica {
			return TA_ExtractComparableRateCode(originalRateCode, includeBreakfast, nonRefundable)
		}

	*/

	return originalRateCode
}

func HB_ExtractComparableRateCode(originalRateCode string, includeBreakfast bool, nonRefundable bool) string {

	parts := strings.Split(originalRateCode, "|")

	//fmt.Println(parts, len(parts))

	if len(parts) != 12 {
		return originalRateCode
	}

	return fmt.Sprintf("%s_%v_%v", strings.Join(parts[2:11], "|"), includeBreakfast, nonRefundable)
}

func HB_ExtractRoomCode(originalRateCode string) string {

	parts := strings.Split(originalRateCode, "|")

	//fmt.Println(parts, len(parts))

	if len(parts) != 12 {
		return originalRateCode
	}

	return parts[5]
}

func AGODA_ExtractComparableRateCode(originalRateCode string, includeBreakfast bool, nonRefundable bool) string {

	var roomRef agoda.RoomRef

	agoda.DecodeRoomTypeRefObject(originalRateCode, &roomRef)

	if roomRef.Id != "" {

		return fmt.Sprintf("%d_%s_%v_%v", models.Agoda, roomRef.Id, includeBreakfast, nonRefundable)
	}

	return originalRateCode
}

func AGODA_ExtractRoomCode(originalRateCode string) string {

	var roomRef agoda.RoomRef

	agoda.DecodeRoomTypeRefObject(originalRateCode, &roomRef)

	if roomRef.Id != "" {

		return roomRef.Id
	}

	return originalRateCode
}

func DOTW_ExtractComparableRateCode(originalRateCode string, includeBreakfast bool, nonRefundable bool) string {

	var roomRefs *dotw.RoomTypeRefs

	roomRefs = dotw.DecodeRoomTypeRef(originalRateCode)

	if roomRefs != nil && roomRefs.Refs != nil && len(roomRefs.Refs) > 0 {

		var refCombined bytes.Buffer
		refCombined.WriteString(fmt.Sprintf("%d_%v_%v_", models.DOTW, includeBreakfast, nonRefundable))

		for _, ref := range roomRefs.Refs {

			refCombined.WriteString(fmt.Sprintf("%s_%d_", ref.RoomTypeCode, ref.RateBasisId))
		}

		return refCombined.String()
	}

	return originalRateCode
}

func WEBBED_ExtractComparableRateCode(originalRateCode string, includeBreakfast bool, nonRefundable bool) string {

	var roomRef *webbed.RoomRef

	roomRef = webbed.DecodeRoomRef(originalRateCode)

	if roomRef != nil {
		return fmt.Sprintf("%d_%s_%s_%v_%v", models.Webbeds, roomRef.Code, roomRef.MealId, includeBreakfast, nonRefundable)
	}

	return originalRateCode
}

func WEBBED_ExtractRoomCode(originalRateCode string) string {

	var roomRef *webbed.RoomRef

	roomRef = webbed.DecodeRoomRef(originalRateCode)

	if roomRef != nil {
		return roomRef.Code
	}

	return originalRateCode
}

func RAPID_ExtractComparableRateCode(originalRateCode string, includeBreakfast bool, nonRefundable bool) string {

	var roomRef *rapid.RoomRef

	roomRef = rapid.DecodeRoomRef(originalRateCode)

	if roomRef != nil {
		return fmt.Sprintf("%d_%d_%s_%s_%v_%v", models.RapidOTA, models.RapidPKG, roomRef.RoomId, roomRef.RateId, includeBreakfast, nonRefundable)
	}

	return originalRateCode
}

func RAPID_ExtractRoomCode(originalRateCode string) string {

	var roomRef *rapid.RoomRef

	roomRef = rapid.DecodeRoomRef(originalRateCode)

	if roomRef != nil {
		return roomRef.RoomId
	}

	return originalRateCode
}

func DERBY_ExtractComparableRateCode(originalRateCode string, includeBreakfast bool, nonRefundable bool) string {

	var roomRef *derby.RoomRef

	roomRef = derby.DecodeRoomRef(originalRateCode)

	if roomRef != nil {
		return fmt.Sprintf("%d_%s_%s_%v_%v", models.DerbyFlightcentre, roomRef.RoomId, roomRef.RateId, includeBreakfast, nonRefundable)
	}

	return originalRateCode
}

func RESTEL_ExtractComparableRateCode(originalRateCode string, includeBreakfast bool, nonRefundable bool) string {

	var roomRef *restel.RoomLine

	roomRef = restel.DecodeRoomRef(originalRateCode)

	if roomRef != nil {
		return fmt.Sprintf("%d_%s_%s_%s_%v_%v",
			models.Restel,
			roomRef.RoomTypeCode,
			roomRef.RoomName,
			roomRef.MealPlanType,
			includeBreakfast,
			nonRefundable)
	}

	return originalRateCode

}

func HOTELDO_ExtractComparableRateCode(originalRateCode string, includeBreakfast bool, nonRefundable bool) string {

	var roomRef *hoteldo.RoomRef

	roomRef = hoteldo.DecodeRoomRef(originalRateCode)

	if roomRef != nil {
		return fmt.Sprintf("%d_%s_%s_%s_%v_%v",
			models.Hoteldo,
			roomRef.RoomType,
			roomRef.MarketId,
			roomRef.RateKey,
			includeBreakfast,
			nonRefundable)
	}

	return originalRateCode

}

func TA_ExtractComparableRateCode(originalRateCode string, includeBreakfast bool, nonRefundable bool) string {

	var roomRef *ta.RoomRef

	roomRef = ta.DecodeRoomRef(originalRateCode)

	if roomRef != nil {
		return fmt.Sprintf("%d_%s_%s_%s_%v_%v",
			models.TeamAmerica,
			roomRef.RoomType,
			roomRef.ProductCode,
			roomRef.MealPlan,
			includeBreakfast,
			nonRefundable)
	}

	return originalRateCode

}
