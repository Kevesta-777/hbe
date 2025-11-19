package carrental

import (
	"roomres/model"
	"roomres/model/carrental"
	"roomres/utils"
	"strings"
	"time"
)

func (m *CarRentalAction) GenerateCancelDeadline(carrentalBookingDb *model.CarRentalBookingDb) string {

	return m.GenerateCancelDeadlineByCarRentalDetails(carrentalBookingDb.Details)
}

func (m *CarRentalAction) GenerateCancelDeadlineByCarRentalDetails(carrentalDetails *model.CarRentalDetails) string {
	cxlDeadline := utils.NullTime{}
	if carrentalDetails.RateDetail != nil {
		rateDetail := carrentalDetails.RateDetail
		for _, pricedCoverage := range rateDetail.PricedCoverages {
			if pricedCoverage.Coverage.Code == "CF" {
				for _, policy := range pricedCoverage.Coverage.CoverageDetails {
					if policy.Charge.Amount == 0 {
						timeRanges := strings.Split(policy.Coverage.CoverageType, "_")
						deadline, err := time.Parse(utils.LayoutUTC, timeRanges[1])
						if err == nil {
							cxlDeadline.Valid = true
							cxlDeadline.Time = deadline
						}
					}
				}
			}
		}
	}

	if !cxlDeadline.Valid {
		return ""
	}

	return cxlDeadline.Time.Format(utils.LayoutYYYYMMDD)
}

func (m *CarRentalAction) GenerateCancellationPolicyText(currencyCode string, PricedCoverages []*carrental.PricedCoverage) string {

	for _, pricedCoverage := range PricedCoverages {

		if pricedCoverage.Coverage.Code == "CF" {
			return pricedCoverage.Coverage.CoverageDetails[0].Charge.Description
		}
	}

	return ""
}
