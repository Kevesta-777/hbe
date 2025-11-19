package carrental

import (
	model "roomres/model"
	"roomres/model/carrental"
)

func (m *CarRentalClient) MappingSearchResponse(searchResponse *carrental.CarRentalSearchResponse, rrSearchResponse *model.CarRentalSearchResult) {

	if searchResponse == nil {
		return
	}

	VehAvailRSCore := searchResponse.SoapBody.VehAvailRSCore
	rrSearchResponse.Quantity = VehAvailRSCore.VehRentalCore.Quantity
	rrSearchResponse.VehAvails = []*carrental.VehAvail{}
	if VehAvailRSCore.VehVendorAvails != nil {
		for _, vendorAvail := range VehAvailRSCore.VehVendorAvails.VehVendorAvail {
			for _, avail := range vendorAvail.VehAvails {
				var preferredCharge *carrental.VehicleCharge = nil
				for _, charge := range avail.VehAvailCore.RentalRate.VehicleCharges.VehicleCharge {
					if charge.Purpose == "preferred" {
						preferredCharge = charge
					}
				}

				if preferredCharge != nil {
					avail.VehAvailCore.TotalCharge.EstimatedTotalAmount = preferredCharge.Amount
					avail.VehAvailCore.TotalCharge.CurrencyCode = preferredCharge.CurrencyCode
				}
			}
			rrSearchResponse.VehAvails = append(rrSearchResponse.VehAvails, vendorAvail.VehAvails...)
		}
	}
}

func (m *CarRentalClient) MappingRateRuleResponse(response *carrental.CarRentalRateRuleResponse, rrRateRuleResponse *model.CarRentalRateRuleResult) {

	if response == nil {
		return
	}

	var preferredCharge *carrental.VehicleCharge = nil

	if response.SoapBody != nil && response.SoapBody.RentalRate != nil {
		for _, charge := range response.SoapBody.RentalRate.VehicleCharges.VehicleCharge {
			if charge.Purpose == "preferred" {
				preferredCharge = charge
			}
		}

		if preferredCharge != nil {
			response.SoapBody.TotalCharge.EstimatedTotalAmount = preferredCharge.Amount
			response.SoapBody.TotalCharge.CurrencyCode = preferredCharge.CurrencyCode
		}
	}

	rrRateRuleResponse.Result = response.SoapBody
}

// func (m *CarRentalClient) MappingActivityContent(activityContent *carrental.ActivityContent) *model.ActivityContentSimple {

// 	content := activityContent

// 	activityContentSimple := &model.ActivityContentSimple{
// 		Name:                  content.Name,
// 		ActivityFactsheetType: content.ActivityFactsheetType,
// 		ActivityCode:          content.ActivityCode,
// 		ModalityCode:          content.ModalityCode,
// 		ModalityName:          content.ModalityName,
// 		ContentId:             content.ContentId,
// 		Description:           content.Description,
// 		Summary:               content.Summary,
// 	}

// 	if content.Scheduling != nil {
// 		activityContentSimple.Scheduling = &model.ActivityScheduling{
// 			Opened: []*model.ActivityOpened{},
// 		}

// 		if content.Scheduling.Duration != nil {
// 			activityContentSimple.Scheduling.DurationValue = content.Scheduling.Duration.Value
// 			activityContentSimple.Scheduling.DurationMetric = content.Scheduling.Duration.Metric
// 		}

// 		if content.Scheduling.Opened != nil {
// 			for _, opened := range content.Scheduling.Opened {
// 				activityContentSimple.Scheduling.Opened = append(activityContentSimple.Scheduling.Opened, &model.ActivityOpened{
// 					OpeningTime: opened.OpeningTime,
// 					CloseTime:   opened.CloseTime,
// 					WeekDays:    opened.WeekDays,
// 				})
// 			}
// 		}
// 	}

// 	if content.Media != nil && content.Media.Images != nil && len(content.Media.Images) > 0 {

// 		activityImages := []*model.ActivityImage{}
// 		for _, image := range content.Media.Images {
// 			if image.Urls != nil && len(image.Urls) > 0 {
// 				activityImage := &model.ActivityImage{
// 					Urls: []*model.ActivityImageUrl{},
// 				}
// 				for _, url := range image.Urls {
// 					activityImage.Urls = append(activityImage.Urls, &model.ActivityImageUrl{
// 						Dpi:      url.Dpi,
// 						Height:   url.Height,
// 						Width:    url.Width,
// 						Resource: url.Resource,
// 						SizeType: url.SizeType,
// 					})
// 				}

// 				activityImages = append(activityImages, activityImage)
// 			}
// 		}

// 		activityContentSimple.Images = activityImages
// 	}

// 	return activityContentSimple
// }

// func (m *CarRentalClient) MappingDetailResponse(detailResponse *carrental.DetailResponse, modalityCode string) *model.ActivityDetail {
// 	activity := detailResponse.Activity
// 	rrActivity := &model.ActivityDetail{
// 		Code:          activity.Code,
// 		Name:          activity.Name,
// 		ActivityCode:  activity.ActivityCode,
// 		Type:          activity.Type,
// 		CountryCode:   activity.CountryCode,
// 		Currency:      activity.Currency,
// 		CurrencyName:  activity.CurrencyName,
// 		PaxAmounts:    ConvertPaxAmount(activity.PaxAmounts),
// 		ModalityCount: len(activity.Modalities),
// 		OperationDays: []string{},
// 		Modalities:    []*model.Modality{},
// 	}

// 	if activity.Country != nil {
// 		rrActivity.CountryName = activity.Country.Name

// 		if activity.Country.Destinations != nil && len(activity.Country.Destinations) > 0 {
// 			rrActivity.DestinationCode = activity.Country.Destinations[0].Code
// 			rrActivity.DestinationName = activity.Country.Destinations[0].Name
// 		}
// 	}

// 	if activity.Content != nil {
// 		content := activity.Content
// 		rrActivity.Content = &model.ActivityContent{
// 			Name:                  content.Name,
// 			ActivityFactsheetType: content.ActivityFactsheetType,
// 			ActivityCode:          content.ActivityCode,
// 			ModalityCode:          content.ModalityCode,
// 			ModalityName:          content.ModalityName,
// 			ContentId:             content.ContentId,
// 			Description:           content.Description,
// 			Summary:               content.Summary,
// 			Highlights:            content.Highligths,
// 		}

// 		if content.Scheduling != nil {
// 			rrActivity.Content.Scheduling = &model.ActivityScheduling{
// 				Opened: []*model.ActivityOpened{},
// 			}

// 			if content.Scheduling.Duration != nil {
// 				rrActivity.Content.Scheduling.DurationValue = content.Scheduling.Duration.Value
// 				rrActivity.Content.Scheduling.DurationMetric = content.Scheduling.Duration.Metric
// 			}

// 			if content.Scheduling.Opened != nil {
// 				for _, opened := range content.Scheduling.Opened {
// 					rrActivity.Content.Scheduling.Opened = append(rrActivity.Content.Scheduling.Opened, &model.ActivityOpened{
// 						OpeningTime: opened.OpeningTime,
// 						CloseTime:   opened.CloseTime,
// 						WeekDays:    opened.WeekDays,
// 					})
// 				}
// 			}
// 		}

// 		if content.Media != nil && content.Media.Images != nil && len(content.Media.Images) > 0 {
// 			activityImages := []*model.ActivityImage{}
// 			for _, image := range content.Media.Images {
// 				if image.Urls != nil && len(image.Urls) > 0 {
// 					activityImage := &model.ActivityImage{
// 						Urls: []*model.ActivityImageUrl{},
// 					}
// 					for _, url := range image.Urls {
// 						activityImage.Urls = append(activityImage.Urls, &model.ActivityImageUrl{
// 							Dpi:      url.Dpi,
// 							Height:   url.Height,
// 							Width:    url.Width,
// 							Resource: url.Resource,
// 							SizeType: url.SizeType,
// 						})
// 					}

// 					activityImages = append(activityImages, activityImage)
// 				}
// 			}

// 			rrActivity.Content.Images = activityImages
// 		}
// 	}

// 	if activity.OperationDays != nil {
// 		for _, operationDay := range activity.OperationDays {
// 			rrActivity.OperationDays = append(rrActivity.OperationDays, operationDay.Name)
// 		}
// 	}

// 	if activity.Modalities != nil {
// 		for _, modality := range activity.Modalities {
// 			if modalityCode != "" {
// 				modalityCodeToken := strings.Split(modality.Code, "#")
// 				if modalityCodeToken[1] != modalityCode {
// 					continue
// 				}
// 			}

// 			rrModality := &model.Modality{
// 				Code:           modality.Code,
// 				Name:           modality.Name,
// 				DurationValue:  modality.Duration.Value,
// 				DurationMetric: modality.Duration.Metric,
// 				Questions: func() []*carrental.Question {

// 					questions := []*carrental.Question{}

// 					for _, question := range modality.Questions {

// 						if question.Required {
// 							questions = append(questions, question)
// 						}
// 					}

// 					return questions
// 				}(),
// 				Comments:             []string{},
// 				DestinationCode:      modality.DestinationCode,
// 				RateCode:             modality.RateCode,
// 				Rates:                []*model.ActivityRate{},
// 				PaxAmount:            ConvertPaxAmount(modality.PaxAmount),
// 				CancellationPolicies: ConvertCancellationPolicies(modality.CancellationPolicies),
// 				UniqueIdentifier:     modality.UniqueIdentifier,
// 				AmountUnitType:       modality.AmountUnitType,
// 			}

// 			if modality.Comments != nil {
// 				for _, comment := range modality.Comments {
// 					rrModality.Comments = append(rrModality.Comments, comment.Text)
// 				}
// 			}

// 			if modality.SupplierInformation != nil {
// 				rrModality.SupplierInformation = modality.SupplierInformation.Name
// 			}

// 			if modality.ProviderInformation != nil {
// 				rrModality.ProviderInformation = modality.ProviderInformation.Name
// 			}

// 			if modality.Rates != nil {
// 				for _, rate := range modality.Rates {
// 					rateDetails := []*model.RateDetail{}
// 					if rate.RateDetails != nil {
// 						for _, rateDetail := range rate.RateDetails {
// 							operationDates := []*model.OperationDate{}
// 							operationDatesBytes, _ := json.Marshal(rateDetail.OperationDates)
// 							json.Unmarshal(operationDatesBytes, &operationDates)
// 							rateDetails = append(rateDetails, &model.RateDetail{
// 								RateKey:         rateDetail.RateKey,
// 								MinimumDuration: GetDurationText(rateDetail.MinimumDuration),
// 								MaximumDuration: GetDurationText(rateDetail.MaximumDuration),
// 								TotalAmount: &model.TotalAmount{
// 									Amount:               rateDetail.TotalAmount.Amount,
// 									BoxOfficeAmount:      rateDetail.TotalAmount.BoxOfficeAmount,
// 									MandatoryApplyAmount: rateDetail.TotalAmount.MandatoryApplyAmount,
// 								},
// 								PaxAmounts:     ConvertPaxAmount(rateDetail.PaxAmounts),
// 								OperationDates: operationDates,
// 							})
// 						}
// 					}
// 					rrModality.Rates = append(rrModality.Rates, &model.ActivityRate{
// 						RateCode:    rate.RateCode,
// 						RateClass:   rate.RateClass,
// 						Name:        rate.Name,
// 						RateDetails: rateDetails,
// 					})
// 				}
// 			}

// 			rrActivity.Modalities = append(rrActivity.Modalities, rrModality)
// 		}
// 	}

// 	return rrActivity
// }

// func (m *CarRentalClient) MappingBookingResponse(response *carrental.BookingDetailResponse) *model.CarRentalBooking {
// 	return &model.CarRentalBooking{}
// }
