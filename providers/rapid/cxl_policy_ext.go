package rapid

import (
	"fmt"
	"roomres/utils"
	"strconv"
	"strings"
	"time"
)

type Penalty struct {
	Currency string
}

func (m *RapidClient) GetNonRefundableNights(checkIn string, los int, nonRefundableDateRanges []*NonRefundableDateRange) int {

	if nonRefundableDateRanges == nil || len(nonRefundableDateRanges) == 0 {
		return 0
	}

	checkInDate, _ := time.Parse(utils.LayoutYYYYMMDD, checkIn)

	nonRefundableNights := 0

	for _, nonRefundableDateRange := range nonRefundableDateRanges {

		start, _ := time.Parse(utils.LayoutYYYYMMDD, nonRefundableDateRange.Start)
		end, _ := time.Parse(utils.LayoutYYYYMMDD, nonRefundableDateRange.End)

		for i := 0; i < los; i++ {

			rangeDate := checkInDate.AddDate(0, 0, i)

			if utils.TimeBetween(rangeDate, start, end) {

				nonRefundableNights++
			}
		}
	}

	return nonRefundableNights
}
func (m *RapidClient) GenerateCancellationPolicyShortExtended(
	selectedRate Rate,
	checkIn string,
	los int,
	indexStr string,
	numberOfRooms int) (bool, string, string, string) {

	nonRefundable := true
	layout := "2006-01-02"
	if len(selectedRate.CancelPenalty) == 0 {
		return nonRefundable, "", "", ""
	}

	nonRefundableNights := m.GetNonRefundableNights(checkIn, los, selectedRate.NonRefundableDateRanges)

	if nonRefundableNights > 0 {
		nonRefundable = true

		//fmt.Println("RAPID NON-REFUNDABLE DATES ACTIVATED", checkIn, los, nonRefundableNights)

		return nonRefundable, "", "", ""
	}

	startStr := strings.Split(selectedRate.CancelPenalty[0].Start, "T")[0]
	startDate, _ := time.Parse(layout, startStr)
	//endStr := strings.Split(selectedRate.CancelPenalty[0].End, "T")[0]
	//endDate, _ := time.Parse(layout, endStr)

	for _, cancelPenalty := range selectedRate.CancelPenalty {
		tempStr := strings.Split(cancelPenalty.Start, "T")[0]
		tempDate, _ := time.Parse(layout, tempStr)
		if !startDate.Before(tempDate) {
			startDate = tempDate
		}
	}

	freeEndDate := startDate.AddDate(0, 0, -2)

	// taxServiceFee, _ := strconv.ParseFloat(selectedRate.OccupancyPricing[indexStr].Nights[0][0].Value, 32)
	// baseRate, _ := strconv.ParseFloat(selectedRate.OccupancyPricing[indexStr].Nights[0][1].Value, 32)

	rest := ""
	finalFreeCancelStr := ""
	cancellationDeadline := ""

	if time.Now().UTC().Before(startDate) {

		for _, cancelPenalty := range selectedRate.CancelPenalty {

			i_startStr := strings.Split(cancelPenalty.Start, "T")[0]
			i_startDate, _ := time.Parse(layout, i_startStr)
			i_startDate = i_startDate.AddDate(0, 0, -2)

			i_endStr := strings.Split(cancelPenalty.End, "T")[0]
			i_endDate, _ := time.Parse(layout, i_endStr)
			i_endDate = i_endDate.AddDate(0, 0, -2)

			var total float64 = 0
			for _, costItem := range selectedRate.OccupancyPricing[indexStr].Nights[0] {
				cost, _ := strconv.ParseFloat(costItem.Value, 32)
				total += cost
			}

			totalStr := ""
			if cancelPenalty.Nights != "" {
				numOfNights, _ := strconv.Atoi(cancelPenalty.Nights)
				totalStr = fmt.Sprintf("%.2f", total*float64(numOfNights))
			} else if cancelPenalty.Percent != "" {

				s := cancelPenalty.Percent
				sz := len(s)
				if sz > 0 && s[sz-1] == '%' {
					s = s[:sz-1]
				}
				percentDecimal, _ := strconv.Atoi(s)
				temp := ""
				if selectedRate.OccupancyPricing[indexStr].Totals != nil &&
					selectedRate.OccupancyPricing[indexStr].Totals.Inclusive != nil && selectedRate.OccupancyPricing[indexStr].Totals.Inclusive.RequestCurrency != nil {
					temp = selectedRate.OccupancyPricing[indexStr].Totals.Inclusive.RequestCurrency.Value
					totalCost, _ := strconv.ParseFloat(temp, 32)
					percentResult := totalCost * float64(percentDecimal) / 100.0
					totalStr = fmt.Sprintf("%.2f", percentResult)
				}

			} else if cancelPenalty.Amount != "" {
				totalStr = cancelPenalty.Amount
			}

			totalStrAmount, totalStrAmountErr := strconv.ParseFloat(totalStr, 32)

			if totalStrAmountErr == nil {

				sellAmount := m.CommissionProvider.CalculateSellRate(float32(totalStrAmount)) * m.GetExchangeRateTo()
				totalStr = fmt.Sprintf("%.2f", sellAmount)
			}

			rest += "The following cancellation fees apply:<br />FREE Cancellation until " +
				freeEndDate.Format(utils.LayoutDD_Month_YYYY) +
				"<br />"
			if m.TargetCurrencyCode == "INR" /*cancelPenalty.Currency == "INR"*/ {
				rest += "₹" + totalStr + m.TargetCurrencyCode /*cancelPenalty.Currency*/ +
					" from " +
					i_startDate.Format(utils.LayoutDD_Month_YYYY) +
					" until " +
					i_endDate.Format(utils.LayoutDD_Month_YYYY) +
					"<br />" +
					"From " +
					i_endDate.Format(utils.LayoutDD_Month_YYYY) +
					" No show charge is 100% of the booking value." +
					"<br />"
			} else {
				rest += "$" + totalStr + cancelPenalty.Currency +
					" from " +
					i_startDate.Format(utils.LayoutDD_Month_YYYY) +
					" until " +
					i_endDate.Format(utils.LayoutDD_Month_YYYY) +
					"<br />" +
					"From " +
					i_endDate.Format(utils.LayoutDD_Month_YYYY) +
					" No show charge is 100% of the booking value." +
					"<br />"
			}
		}

		if numberOfRooms > 1 {

			restTmp := ""

			for i := 1; i <= numberOfRooms; i++ {

				if i > 1 {
					restTmp += "<br />"
				}

				restTmp += fmt.Sprintf("<b>Room %d :</b><br /> %s", i, rest)
			}

			rest = restTmp
		}

		freeCancelStr := fmt.Sprintf("%s", freeEndDate.Format(utils.LayoutDD_Month_YYYY))
		finalFreeCancelStr = fmt.Sprintf("FREE Cancellation until %s 12:00", freeCancelStr)
		cancellationDeadline = freeEndDate.Format(utils.LayoutYYYYMMDD)
		nonRefundable = false
	}

	return nonRefundable, rest, finalFreeCancelStr, cancellationDeadline
}

func (m *RapidClient) GenerateCancellationDeadlineExtended(
	checkIn string,
	los int,
	refundableRapid bool,
	cancelPenalty []*PenaltyObj,
	nonRefundableDateRanges []*NonRefundableDateRange) (bool, string) {

	nonRefundable := true
	layout := "2006-01-02"
	if len(cancelPenalty) == 0 {
		return nonRefundable, ""
	}

	nonRefundableNights := m.GetNonRefundableNights(checkIn, los, nonRefundableDateRanges)

	if nonRefundableNights > 0 {
		nonRefundable = true
		return nonRefundable, ""
	}

	startStr := strings.Split(cancelPenalty[0].Start, "T")[0]
	startDate, _ := time.Parse(layout, startStr)

	for _, cancelPenalty := range cancelPenalty {
		tempStr := strings.Split(cancelPenalty.Start, "T")[0]
		tempDate, _ := time.Parse(layout, tempStr)
		if !startDate.Before(tempDate) {
			startDate = tempDate
		}
	}

	freeEndDate := startDate.AddDate(0, 0, -1)

	// taxServiceFee, _ := strconv.ParseFloat(selectedRate.OccupancyPricing[indexStr].Nights[0][0].Value, 32)
	// baseRate, _ := strconv.ParseFloat(selectedRate.OccupancyPricing[indexStr].Nights[0][1].Value, 32)

	cancellationDeadline := ""

	for _, cancelPenalty := range cancelPenalty {

		i_startStr := strings.Split(cancelPenalty.Start, "T")[0]
		i_startDate, _ := time.Parse(layout, i_startStr)
		i_startDate = i_startDate.AddDate(0, 0, -2)

		i_endStr := strings.Split(cancelPenalty.End, "T")[0]
		i_endDate, _ := time.Parse(layout, i_endStr)
		i_endDate = i_endDate.AddDate(0, 0, -2)

		var total float64 = 100.0

		totalStr := ""
		if cancelPenalty.Nights != "" {
			numOfNights, _ := strconv.Atoi(cancelPenalty.Nights)
			totalStr = fmt.Sprintf("%.2f", total*float64(numOfNights))
		} else if cancelPenalty.Percent != "" {

			s := cancelPenalty.Percent
			sz := len(s)
			if sz > 0 && s[sz-1] == '%' {
				s = s[:sz-1]
			}
			percentDecimal, _ := strconv.Atoi(s)
			temp := ""
			totalCost, _ := strconv.ParseFloat(temp, 32)
			percentResult := totalCost * float64(percentDecimal) / 100.0
			totalStr = fmt.Sprintf("%.2f", percentResult)

		} else if cancelPenalty.Amount != "" {
			totalStr = cancelPenalty.Amount
		}

		totalStrAmount, totalStrAmountErr := strconv.ParseFloat(totalStr, 32)

		if totalStrAmountErr == nil {

			sellAmount := m.CommissionProvider.CalculateSellRate(float32(totalStrAmount))
			totalStr = fmt.Sprintf("%.2f", sellAmount)
		}
	}

	cancellationDeadline = freeEndDate.Format(utils.LayoutYYYYMMDD)
	nonRefundable = false

	return nonRefundable, cancellationDeadline
}
