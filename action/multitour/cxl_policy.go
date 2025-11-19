package multitour

import (
	"bytes"
	"fmt"
	"roomres/bokun"
	"roomres/model"
	"roomres/utils"
	"sort"
	"time"
)

func (m *MultiTourAction) GenerateCancelDeadline(multitourBookingDb *model.MultiTourBookingDb) string {

	return m.GenerateCancelDeadlineByMultiTourDetails(multitourBookingDb.Details)
}

func (m *MultiTourAction) GenerateCancelDeadlineByMultiTourDetails(multitourDetails *model.MultiTourDetails) string {

	if multitourDetails.ActivityDetail == nil || multitourDetails.ActivityDetail.CancellationPolicy == nil ||
		len(multitourDetails.ActivityDetail.CancellationPolicy.PenaltyRules) == 0 {
		return ""
	}

	var cxlDeadline time.Time

	penaltyRules := multitourDetails.ActivityDetail.CancellationPolicy.PenaltyRules

	sort.Slice(penaltyRules, func(i, j int) bool {
		return penaltyRules[i].CutoffHours > penaltyRules[j].CutoffHours
	})

	hours := penaltyRules[0].CutoffHours

	cxlDeadline, _ = time.Parse(utils.LayoutYYYYMMDD, multitourDetails.BookingRequest.From)
	cxlDeadline = cxlDeadline.Add(-time.Hour * time.Duration(hours))
	cxlDeadline = cxlDeadline.AddDate(0, 0, -1)

	if cxlDeadline.Before(utils.GetCurrentLocalCompanyTime()) {
		return ""
	}

	return cxlDeadline.Format(utils.LayoutYYYYMMDD)
}

func (m *MultiTourAction) GenerateCancellationPolicyText(checkIn time.Time, cancellationPolicy *bokun.CancellationPolicyDto) string {

	if cancellationPolicy == nil ||
		len(cancellationPolicy.PenaltyRules) == 0 {
		return "This rate is non-refundable."
	}

	penaltyRules := cancellationPolicy.PenaltyRules

	sort.Slice(penaltyRules, func(i, j int) bool {
		return penaltyRules[i].CutoffHours > penaltyRules[j].CutoffHours
	})

	bookingFromDate := checkIn
	bookingFromDate = bookingFromDate.AddDate(0, 0, -2) //update for 2 days buffer

	var cxlBuffer bytes.Buffer

	for i, penaltyRule := range penaltyRules {

		if i == 0 {
			cxlBuffer.WriteString(fmt.Sprintf("No Charge if you cancel before %s",
				bookingFromDate.Add(-time.Hour*time.Duration(penaltyRule.CutoffHours)).Format(utils.LayoutDD_Month_YYYY)))
		}

		cxlBuffer.WriteString("<br />")

		if penaltyRule.ChargeType == "percentage" {
			cxlBuffer.WriteString(
				fmt.Sprintf("%d%% of the booking cost if you cancel after %s",
					int(penaltyRule.Charge),
					bookingFromDate.Add(-time.Hour*time.Duration(penaltyRule.CutoffHours)).Format(utils.LayoutDD_Month_YYYY),
				))
		}
	}

	return cxlBuffer.String()
}

/*
func (m *MultiTourAction) GenerateCancellationPolicyText(currencyCode string, cancellationPolicies []*model.ActivityCancellationPolicy) string {

	var cxlBuffer bytes.Buffer

	for i, policy := range cancellationPolicies {

		if i > 0 {
			cxlBuffer.WriteString(", ")
		}

		cxlBuffer.WriteString(fmt.Sprintf("$%.2f %s will be charged from %s", policy.Amount, currencyCode, policy.DateFrom.Format(utils.LayoutDD_Month_YYYY)))
	}

	return cxlBuffer.String()
}

*/
