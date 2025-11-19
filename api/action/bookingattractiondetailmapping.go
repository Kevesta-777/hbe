package action

import (
	"roomres/model"

	. "roomres/api/model"
)

func (m *BookingAction) AttractionDetailMapping(attractionDetails *model.AttractionDetails) *AttractionDetails {
	result := &AttractionDetails{
		CancellationPolicyText: attractionDetails.CancellationPolicyText,
	}

	if attractionDetails.BookingRequest != nil {
		result.BookingRequest = &AttractionBookingRequest{
			From:         attractionDetails.BookingRequest.From,
			To:           attractionDetails.BookingRequest.To,
			ActivityCode: attractionDetails.BookingRequest.ActivityCode,
			ModalityCode: attractionDetails.BookingRequest.ModalityCode,
			Email:        attractionDetails.BookingRequest.Email,
			Phone:        attractionDetails.BookingRequest.Phone,
			Paxes:        []*PaxRequest{},
			Answers:      []*AnswerAndQuestion{},
		}

		if attractionDetails.BookingRequest.Paxes != nil {
			for _, pax := range attractionDetails.BookingRequest.Paxes {
				result.BookingRequest.Paxes = append(result.BookingRequest.Paxes, &PaxRequest{
					Type:      pax.Type,
					Firstname: pax.Firstname,
					Lastname:  pax.Lastname,
					Age:       pax.Age,
				})
			}
		}

		if attractionDetails.BookingRequest.Answers != nil {
			for _, answer := range attractionDetails.BookingRequest.Answers {
				result.BookingRequest.Answers = append(result.BookingRequest.Answers, &AnswerAndQuestion{
					Answer:   answer.Answer,
					Question: answer.Question.Text,
					Code:     answer.Question.Code,
				})
			}
		}
	}

	if attractionDetails.ActivityDetail != nil {
		result.ActivityDetail = &ActivityDetail{
			Code:            attractionDetails.ActivityDetail.Code,
			Name:            attractionDetails.ActivityDetail.Name,
			ActivityCode:    attractionDetails.ActivityDetail.ActivityCode,
			Type:            attractionDetails.ActivityDetail.Type,
			CountryCode:     attractionDetails.ActivityDetail.CountryCode,
			CountryName:     attractionDetails.ActivityDetail.CountryName,
			DestinationCode: attractionDetails.ActivityDetail.DestinationCode,
			DestinationName: attractionDetails.ActivityDetail.DestinationName,
			Currency:        attractionDetails.ActivityDetail.Currency,
			CurrencyName:    attractionDetails.ActivityDetail.CurrencyName,
			OperationDays:   attractionDetails.ActivityDetail.OperationDays,
			Modalities:      []*Modality{},
			Content:         &ActivityContent{},
		}

		if attractionDetails.ActivityDetail.Modalities != nil {
			for _, modality := range attractionDetails.ActivityDetail.Modalities {
				newModality := &Modality{
					Code:                modality.Code,
					Name:                modality.Name,
					DurationValue:       modality.DurationValue,
					DurationMetric:      modality.DurationMetric,
					Comments:            modality.Comments,
					SupplierInformation: modality.SupplierInformation,
					ProviderInformation: modality.ProviderInformation,
					DestinationCode:     modality.DestinationCode,
					RateCode:            modality.RateCode,
					Rates:               []*ActivityRate{},
				}
				if modality.Rates != nil {
					for _, rate := range modality.Rates {
						newModality.Rates = append(newModality.Rates, &ActivityRate{
							RateCode:  rate.RateCode,
							RateClass: rate.RateClass,
							Name:      rate.Name,
						})
					}
				}

				result.ActivityDetail.Modalities = append(result.ActivityDetail.Modalities, newModality)
			}
		}

		if attractionDetails.ActivityDetail.Content != nil {
			content := attractionDetails.ActivityDetail.Content
			result.ActivityDetail.Content = &ActivityContent{
				Name:                  content.Name,
				ActivityFactsheetType: content.ActivityFactsheetType,
				ActivityCode:          content.ActivityCode,
				ModalityCode:          content.ModalityCode,
				ModalityName:          content.ModalityName,
				ContentId:             content.ContentId,
				Description:           content.Description,
				Summary:               content.Summary,
				Highlights:            content.Highlights,
				Images:                []*ActivityImage{},
			}

			if content.Images != nil {
				for _, contentImage := range content.Images {
					urls := []*ActivityImageUrl{}
					for _, url := range contentImage.Urls {
						urls = append(urls, &ActivityImageUrl{
							Resource: url.Resource,
							SizeType: url.SizeType,
						})
					}
					result.ActivityDetail.Content.Images = append(result.ActivityDetail.Content.Images, &ActivityImage{
						Urls: urls,
					})
				}
			}
		}
	}

	bookingDetailResponse := attractionDetails.ConfirmationResponse
	if bookingDetailResponse != nil {
		result.ResponseData = &AttractionResponseData{IsConfirmResponse: true}
	} else {
		if attractionDetails.CancellationResponse != nil {
			bookingDetailResponse = attractionDetails.CancellationResponse
			result.ResponseData = &AttractionResponseData{IsConfirmResponse: false}
		}
	}

	if bookingDetailResponse != nil && bookingDetailResponse.Booking != nil {
		result.ResponseData.ClientReference = bookingDetailResponse.Booking.ClientReference
		result.ResponseData.CreationDate = bookingDetailResponse.Booking.CreationDate
		result.ResponseData.Reference = bookingDetailResponse.Booking.Reference
		result.ResponseData.Status = bookingDetailResponse.Booking.Status
		result.ResponseData.Currency = bookingDetailResponse.Booking.Currency
		result.ResponseData.PendingAmount = bookingDetailResponse.Booking.PendingAmount
		result.ResponseData.ClientReference = bookingDetailResponse.Booking.ClientReference
		result.ResponseData.Total = bookingDetailResponse.Booking.Total

		paymentData := bookingDetailResponse.Booking.PaymentData
		result.ResponseData.PaymentData = &PaymentData{
			PaymentType: paymentData.PaymentType.Code,
			Description: paymentData.Description,
			InvoicingCompany: &InvoicingCompany{
				Code:               paymentData.InvoicingCompany.Code,
				Name:               paymentData.InvoicingCompany.Name,
				RegistrationNumber: paymentData.InvoicingCompany.RegistrationNumber,
			},
		}
	}

	return result
}
