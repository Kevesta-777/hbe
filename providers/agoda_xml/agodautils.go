package agoda_xml

import (
	"bytes"
	"fmt"
	"roomres/hbemodels/models"
	repository "roomres/repository"
	"strings"
	"time"
)

const (
	AgodaHotelPrefix string = "agoda_"
)

func ExtractAgodaHotelId(hotelId string) string {

	if strings.Index(strings.ToLower(hotelId), strings.ToLower(AgodaHotelPrefix)) == 0 {

		return hotelId[len(AgodaHotelPrefix):]
	} else {
		return hotelId
	}
}

func GenerateAgodaHotelId(supplierHotelId string) string {

	return fmt.Sprintf("%s%s", AgodaHotelPrefix, supplierHotelId)
}

func GetAgodaMarkup() float32 {
	return 1.09
}

func ProcessAvailabilityResponse(availabilityResponse *AvailabilityResponse) {

	for _, hotel := range availabilityResponse.Hotels {

		for _, roomType := range hotel.RoomTypes {

			roomType.SearchId = availabilityResponse.SearchId
		}
	}
}

func GenerateSurchargesByIds(ids []int) []*Surcharge {
	surcharges := []*Surcharge{}
	for _, id := range ids {
		surcharges = append(surcharges, &Surcharge{Id: id})
	}
	return surcharges
}

func GenerateBookingSurchargesByIds(ids []int) []*BookingSurcharge {
	surcharges := []*BookingSurcharge{}
	for _, id := range ids {
		surcharges = append(surcharges, &BookingSurcharge{Id: id})
	}
	return surcharges
}

func GetCheapestRoomType(roomTypes []*RoomType) *RoomType {

	var cheapestRoomType *RoomType // roomTypes[0]

	for _, roomType := range roomTypes {

		if !roomType.CheckB2BRate() {
			continue
		}

		if cheapestRoomType == nil || roomType.RateInfo.Rate.Inclusive < cheapestRoomType.RateInfo.Rate.Inclusive {
			cheapestRoomType = roomType
		}
	}

	return cheapestRoomType
}

func IsNonRefundable(roomType *RoomType) bool {

	if roomType.Cancellation != nil {
		if roomType.Cancellation.Parameters != nil &&
			len(roomType.Cancellation.Parameters) > 0 {

			for _, parameter := range roomType.Cancellation.Parameters {

				if parameter.Days == 365 {
					return true
				}
			}

			return false
		}
	}

	return true
}

func GetSurchargeMethodDescription(surchargeMethod string) string {

	switch strings.ToUpper(surchargeMethod) {

	case "PAPB":
		return "Per Adult Per Booking"
	case "PAPD":
		return "Per Adult Per Day"
	case "PAPN":
		return "Per Adult Per Night"
	case "PB":
		return "Per Booking"
	case "PCPB":
		return "Per Child Per Booking"
	case "PCPD":
		return "Per Child Per Day"
	case "PCPN":
		return "Per Child Per Night"
	case "PGPB":
		return "Per Guest Per Booking"
	case "PGPD":
		return "Per Guest Per Day"
	case "PGPN":
		return "Per Guest Per Night"
	case "PN":
		return "Per Night"
	case "PRPB":
		return "Per Room Per Booking"
	case "PRPN":
		return "Per Room Per Night"
	default:
		return ""
	}

	return ""
}

func GetSurchargeTypeDescription(surchargeType string) string {

	switch strings.ToUpper(surchargeType) {

	case "OPTIONAL":
	case "MANDATORY":
		return "extra charge on Booking Creation"
	case "INCLUDED":
		return "already included"
	case "EXCLUDED":
		return "payable at Hotel"

	default:
		return ""
	}

	return ""
}

func GenerateSurchargeInfo(surcharges []*Surcharge) string {

	surchargeInfo := ""

	for _, surcharge := range surcharges {

		surchargeInfo += fmt.Sprintf("%[1]s: %.2f$ %[4]s (%[3]s)",
			surcharge.Name,
			surcharge.Rate.Inclusive,
			GetSurchargeTypeDescription(surcharge.Charge),
			GetSurchargeMethodDescription(surcharge.Method))
	}

	return surchargeInfo
}

func CalculateCancellationAmount(commissionProvider models.ICommissionProvider, amount, mandatoryFee float32) float32 {

	if amount > 0 {
		//return (amount + mandatoryFee) * GetAgodaMarkup()
		return commissionProvider.CalculateSellRate(amount + mandatoryFee)
	} else {
		return 0
	}
}

func GenerateUniqueCxlDateRanges(dateRanges []*CancellationPolicyDate) []*CancellationDateRange {

	processedRanges := []*CancellationDateRange{}

	var processedDateLast, processedDateCurrent *CancellationDateRange

	for _, dateRange := range dateRanges {

		processedDateCurrent = &CancellationDateRange{}

		if dateRange.Before != "" {

			dateTo, _ := GetDateFromISOString(dateRange.Before)
			dateTo = dateTo.AddDate(0, 0, -1)

			if processedDateLast == nil {

				processedDateCurrent.RangeDateTo = dateTo
				processedDateCurrent.Charge = dateRange.Rate.Inclusive

			} else {

				if !processedDateLast.RangeDateTo.IsZero() {

					processedDateCurrent.RangeDateFrom = processedDateLast.RangeDateTo.AddDate(0, 0, 1)
					processedDateCurrent.RangeDateTo = dateTo
					processedDateCurrent.Charge = dateRange.Rate.Inclusive

				} else {
					// error
				}
			}

		} else {

			dateFrom, _ := GetDateFromISOString(dateRange.After)
			dateFrom = dateFrom.AddDate(0, 0, 1)

			if processedDateLast == nil {

				processedDateCurrent.RangeDateFrom = dateFrom
				processedDateCurrent.Charge = dateRange.Rate.Inclusive
			} else {

				if processedDateLast.RangeDateTo.IsZero() {

					processedDateCurrent.RangeDateFrom = dateFrom
					processedDateCurrent.Charge = dateRange.Rate.Inclusive

					processedDateLast.RangeDateTo = dateFrom.AddDate(0, 0, -1)
				} else {

					if processedDateLast.RangeDateTo.Before(dateFrom.AddDate(0, 0, -1)) {

						processedDateCurrent.RangeDateFrom = processedDateLast.RangeDateTo.AddDate(0, 0, 1)
					} else {
						processedDateCurrent.RangeDateFrom = dateFrom
					}

					processedDateCurrent.Charge = dateRange.Rate.Inclusive
				}
			}
		}

		processedRanges = append(processedRanges, processedDateCurrent)
		processedDateLast = processedDateCurrent
	}

	deduppedDateRanges := []*CancellationDateRange{}

	for i, processedRange := range processedRanges {

		if i > 0 {

			if CompareDateRanges(processedRanges[i-1], processedRange) {

				processedRanges[i-1].RangeDateTo = processedRange.RangeDateTo

				continue
			}
		}

		deduppedDateRanges = append(deduppedDateRanges, processedRange)
	}

	return deduppedDateRanges
}

func CompareDateRanges(dateRangeA, dateRangeB *CancellationDateRange) bool {

	return dateRangeA.Charge == dateRangeB.Charge
}

func GenerateCancellationPolicyDateRangesInfo(commissionProvider models.ICommissionProvider, dateRanges []*CancellationDateRange, mandatoryFee float32) string {

	var dateRangeInfo bytes.Buffer

	for i, dateRange := range dateRanges {

		if dateRangeInfo.Len() != 0 {
			dateRangeInfo.WriteString("<br />")
		}

		dateRangeInfo.WriteString("If you cancel this booking ")

		if dateRange.RangeDateFrom.IsZero() {

			dateRangeInfo.WriteString("from now ")
			dateRangeInfo.WriteString(fmt.Sprintf(" until %s, cancellation charge=$%.2f.",
				dateRange.RangeDateTo.Format(DDMMYYYYLayout),
				CalculateCancellationAmount(commissionProvider, dateRange.Charge, mandatoryFee)))

		} else if dateRange.RangeDateTo.IsZero() {

			dateRangeInfo.WriteString(fmt.Sprintf("from %s onwards, cancellation charge $%.2f.",
				dateRange.RangeDateFrom.Format(DDMMYYYYLayout),
				CalculateCancellationAmount(commissionProvider, dateRange.Charge, mandatoryFee)))

		} else {

			dateRangeInfo.WriteString(fmt.Sprintf("from %[1]s until %[2]s, cancellation charge=$%.2f.",
				dateRange.RangeDateFrom.Format(DDMMYYYYLayout),
				dateRange.RangeDateTo.Format(DDMMYYYYLayout),
				CalculateCancellationAmount(commissionProvider, dateRange.Charge, mandatoryFee)))
		}

		if i == len(dateRanges)-1 {

			dateRangeInfo.WriteString(fmt.Sprintf("<br />No show charge=$%.2f.",
				CalculateCancellationAmount(commissionProvider, dateRange.Charge, mandatoryFee)))
		}
	}

	return dateRangeInfo.String()
}

var IsoLayout string = "2006-01-02"
var DDMMYYYYLayout string = "02/01/2006"

func GetDateFromISOString(isoValue string) (time.Time, error) {

	return time.Parse(IsoLayout, isoValue)
}

func ConvertToDDMMYYYYDateString(isoValue string, postProcess func(value time.Time) time.Time) string {

	dateTime, err := GetDateFromISOString(isoValue)

	if err != nil {
		return isoValue
	}

	if postProcess != nil {
		dateTime = postProcess(dateTime)
	}

	return dateTime.Format(DDMMYYYYLayout)
}

func GenerateCancellationDeadline(dateRanges []*CancellationPolicyDate) string {

	cancellationDeadline := ""

	for _, dateRange := range dateRanges {

		if dateRange.Rate.Inclusive == 0 && dateRange.Before != "" {
			cancellationDeadline = dateRange.Before
			continue
		}

		if dateRange.Rate.Inclusive > 0 && cancellationDeadline != "" {

			if dateRange.Before != "" {
				break
			}

			if dateRange.After != "" {

				cancellationDeadline = dateRange.After
			}
		}
	}

	if cancellationDeadline != "" {

		value, _ := time.Parse(IsoLayout, cancellationDeadline)
		value = value.AddDate(0, 0, -1)

		cancellationDeadline = value.Format(IsoLayout)
	}

	return cancellationDeadline
}

func GenerateFreeCancellationPolicyDateRateInfo(dateRanges []*CancellationPolicyDate) string {

	var freeClxInfo bytes.Buffer
	lastFreeDate := ""

	for _, dateRange := range dateRanges {

		if dateRange.Rate.Inclusive == 0 && dateRange.Before != "" {
			lastFreeDate = dateRange.Before
			continue
		}

		if dateRange.Rate.Inclusive > 0 && lastFreeDate != "" {

			if dateRange.Before != "" {

				freeClxInfo.WriteString("FREE Cancellation until ")
				freeClxInfo.WriteString(ConvertToDDMMYYYYDateString(lastFreeDate, func(value time.Time) time.Time {
					return value.AddDate(0, 0, -1)
				}))

				break
			}

			if dateRange.After != "" {

				freeClxInfo.WriteString("FREE Cancellation until ")
				freeClxInfo.WriteString(ConvertToDDMMYYYYDateString(dateRange.After, func(value time.Time) time.Time {
					return value.AddDate(0, 0, -1)
				}))
			}
		}
	}

	return freeClxInfo.String()
}

func GenerateCancellationPolicyText(commissionProvider models.ICommissionProvider, cancellation *Cancellation, mandatoryFee float32) string {

	var cancellationText bytes.Buffer

	if cancellation.PolicyTextTranslated != nil {
		cancellationText.WriteString(cancellation.PolicyTextTranslated.PolicyTextValue)
	}

	if cancellationText.Len() == 0 {
		cancellationText.WriteString(cancellation.PolicyText.PolicyTextValue)
	}

	if cancellationText.Len() != 0 {
		cancellationText.WriteString("<br />")
	}

	cancellationText.WriteString(
		GenerateCancellationPolicyDateRangesInfo(
			commissionProvider,
			GenerateUniqueCxlDateRanges(cancellation.DateRanges),
			mandatoryFee))

	return cancellationText.String()
}

func CheckBreakfastKeyword(keyword string) bool {
	return strings.Index(strings.ToUpper(keyword), "BREAKFAST") != -1
}

func CheckBreakfast(roomType *RoomType) bool {

	var includingBreakfast bool = false

	includingBreakfast = CheckBreakfastKeyword(roomType.RateInfo.Included)

	if !includingBreakfast {

		for _, benefit := range roomType.Benefits {

			if CheckBreakfastKeyword(benefit.Name) {

				includingBreakfast = true
			}
		}
	}

	return includingBreakfast
}

func GenerateRoomTypeNotes(surcharges []*models.Surcharge, mandatorySurcharges []*Surcharge, benefits []*Benefit) string {

	var notes bytes.Buffer

	notes.WriteString(GenerateHbeSurchargeInfo(surcharges))

	surchargeInfo := GenerateMandatorySurchargeInfo(mandatorySurcharges)

	if notes.Len() > 0 && len(surchargeInfo) > 0 {
		notes.WriteString("<br />")
	}

	notes.WriteString(surchargeInfo)

	benefitsNote := GenerateRoomTypeBenefits(benefits)

	if notes.Len() > 0 && len(benefitsNote) > 0 {
		notes.WriteString("<br />")
	}

	notes.WriteString(benefitsNote)

	return notes.String()
}

func GenerateRoomTypeBenefits(benefits []*Benefit) string {

	if len(benefits) == 0 {
		return ""
	}

	var benefitInfo bytes.Buffer

	benefitInfo.WriteString("<b>Benefits</b><br />")

	for i, benefit := range benefits {

		if i > 0 {
			benefitInfo.WriteString(", ")
		}

		benefitInfo.WriteString(benefit.Translation)
	}

	return benefitInfo.String()
}

func GenerateHbeSurchargeInfo(surcharges []*models.Surcharge) string {

	if len(surcharges) == 0 {
		return ""
	}

	var surchargeInfo bytes.Buffer

	surchargeInfo.WriteString("<b>Resort Fees and Surcharges (collected by the hotel)</b>")

	for _, surcharge := range surcharges {

		if surchargeInfo.Len() > 0 {
			surchargeInfo.WriteString("<br />")
		}

		surchargeInfo.WriteString(fmt.Sprintf("%s : $%.2f", surcharge.Name, surcharge.Amount))
	}

	return surchargeInfo.String()
}

func GenerateMandatorySurchargeInfo(surcharges []*Surcharge) string {

	if len(surcharges) == 0 {
		return ""
	}

	var surchargeInfo bytes.Buffer

	surchargeInfo.WriteString("<b>Mandatory Surcharges (paid at booking time)</b>")

	for _, surcharge := range surcharges {

		if surchargeInfo.Len() > 0 {
			surchargeInfo.WriteString("<br />")
		}

		surchargeInfo.WriteString(fmt.Sprintf("%s : PAID", surcharge.Name))
	}

	return surchargeInfo.String()
}

func GenerateChildAndExtraBeddingPolicy(hotelContent *repository.HotelContent) string {

	var policyText bytes.Buffer

	if hotelContent.ChildAndExtraBeddingPolicy != nil {

		policyText.WriteString("<b>Child and extra bed policy</b><br />")

		policyText.WriteString(fmt.Sprintf("Infants %s year(s): Stay for free if using existing bedding. Note, if you need a cot there may be an extra charge.<br />",
			hotelContent.ChildAndExtraBeddingPolicy.InfantAge,
		))

		if strings.ToLower(hotelContent.ChildAndExtraBeddingPolicy.ChildrenStayFree) == "true" {
			policyText.WriteString(fmt.Sprintf("Children %[1]s-%[2]s year(s): Stay for free if using existing bedding.",
				hotelContent.ChildAndExtraBeddingPolicy.ChildrenAgeFrom,
				hotelContent.ChildAndExtraBeddingPolicy.ChildrenAgeTo,
			))
		} else {
			policyText.WriteString(fmt.Sprintf("Children %[1]s-%[2]s year(s): Must use an extra bed.",
				hotelContent.ChildAndExtraBeddingPolicy.ChildrenAgeFrom,
				hotelContent.ChildAndExtraBeddingPolicy.ChildrenAgeTo,
			))
		}
	}

	return policyText.String()
}
