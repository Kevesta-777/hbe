package attraction

import (
	"bytes"
	"fmt"
	"roomres/model"
	"roomres/utils"
)

func (m *AttractionAction) GenerateCancelDeadline(attractionBookingDb *model.AttractionBookingDb) string {

	return m.GenerateCancelDeadlineByAttractionDetails(attractionBookingDb.Details)
}

func (m *AttractionAction) GenerateCancelDeadlineByAttractionDetails(attractionDetails *model.AttractionDetails) string {

	cxlDeadline := utils.NullTime{}

	if attractionDetails != nil && attractionDetails.ActivityDetail != nil {

		for _, modality := range attractionDetails.ActivityDetail.Modalities {

			for _, rate := range modality.Rates {

				for _, rateDetail := range rate.RateDetails {

					for _, operationDate := range rateDetail.OperationDates {

						for _, policy := range operationDate.CancellationPolicies {

							if !cxlDeadline.Valid || policy.DateFrom.Before(cxlDeadline.Time) {

								cxlDeadline.Time = policy.DateFrom
								cxlDeadline.Valid = true
							}
						}
					}
				}
			}
		}

	}

	if !cxlDeadline.Valid {
		return ""
	}

	return cxlDeadline.Time.AddDate(0, 0, -1).Format(utils.LayoutYYYYMMDD)
}

func (m *AttractionAction) GenerateCancellationPolicyText(currencyCode string, cancellationPolicies []*model.ActivityCancellationPolicy) string {

	var cxlBuffer bytes.Buffer

	for i, policy := range cancellationPolicies {

		if i > 0 {
			cxlBuffer.WriteString(", ")
		}

		cxlBuffer.WriteString(fmt.Sprintf("$%.2f %s will be charged from %s", policy.Amount, currencyCode, policy.DateFrom.Format(utils.LayoutDD_Month_YYYY)))
	}

	return cxlBuffer.String()
}

func (m *AttractionAction) GenerateClientCancellationPolicyText(currencyCode string, cancellationPolicies []*model.ActivityCancellationPolicy, margin int) string {

	var cxlBuffer bytes.Buffer

	for i, policy := range cancellationPolicies {

		if i > 0 {
			cxlBuffer.WriteString(", ")
		}

		amount := utils.Round(policy.Amount*float32(100+margin)/100.0, 0.05)

		cxlBuffer.WriteString(fmt.Sprintf("$%.2f %s will be charged from %s", amount, currencyCode, policy.DateFrom.Format(utils.LayoutDD_Month_YYYY)))
	}

	return cxlBuffer.String()
}
