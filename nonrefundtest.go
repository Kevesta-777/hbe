package main

import (
	"fmt"
	"roomres/utils"
	"strings"
	"time"
)

type PenaltyObj struct {
	Start    string `json:"start"`
	End      string `json:"end"`
	Nights   string `json:"nights"`
	Percent  string `json:"percent"`
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type NonRefundableDateRange struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

func GetNonRefundableNights(checkIn string, los int, nonRefundableDateRanges []*NonRefundableDateRange) int {

	if nonRefundableDateRanges == nil || len(nonRefundableDateRanges) == 0 {
		return 0
	}

	checkInDate, _ := time.Parse(utils.LayoutYYYYMMDD, checkIn)

	nonRefundableNights := 0
	for _, nonRefundableDateRange := range nonRefundableDateRanges {

		start, _ := time.Parse(utils.LayoutYYYYMMDD, nonRefundableDateRange.Start)
		end, _ := time.Parse(utils.LayoutYYYYMMDD, nonRefundableDateRange.End)

		rangeDate := checkInDate
		for i := 0; i < los; i++ {

			rangeDate = rangeDate.AddDate(0, 0, i)
			targetDate := rangeDate.AddDate(0, 0, i)
			fmt.Println("targetDate:", targetDate, " ", "start:", start, "end:", end)
			if utils.TimeBetween(targetDate, start, end) {

				nonRefundableNights++
			}
		}
	}

	return nonRefundableNights
}

func main() {
	nonRefundable := true
	simCancelPenaly := []PenaltyObj{ // selectedRate.CancelPenalty
		{
			Start:    "2024-07-02T19:00:00.000+02:00",
			End:      "2024-07-03T19:00:00.000+02:00",
			Percent:  "80%",
			Currency: "AUD",
		},
	}

	simNonRefundableDateRanges := []*NonRefundableDateRange{
		{
			Start: "2024-07-05",
			End:   "2024-07-05",
		},
	}

	layout := "2006-01-02"
	if len(simCancelPenaly) == 0 {

		fmt.Println("First .nonRefundable value= ", nonRefundable)
		// return nonRefundable, "", "", "" -> return point
	}
	los := 3
	checkIn := "2024-07-03"
	nonRefundableNights := GetNonRefundableNights(checkIn, los, simNonRefundableDateRanges)

	if nonRefundableNights > 0 {
		nonRefundable = true
		fmt.Println("Second calc result:, ", nonRefundable)
	}

	startStr := strings.Split(simCancelPenaly[0].Start, "T")[0]
	startDate, _ := time.Parse(layout, startStr)

	for _, cancelPenalty := range simCancelPenaly {
		tempStr := strings.Split(cancelPenalty.Start, "T")[0]
		tempDate, _ := time.Parse(layout, tempStr)
		if !startDate.Before(tempDate) {
			startDate = tempDate
		}
	}

	if time.Now().UTC().Before(startDate) {
		nonRefundable = false
		fmt.Println("3rd calc result-->", nonRefundable)
	}
}
