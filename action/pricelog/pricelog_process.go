package pricelog

import (
	"database/sql"
	"encoding/json"
	"roomres/model"
	"roomres/repository"
	roomresutils "roomres/utils"
	"time"
)

func (m *PriceLogAction) ProcessPriceLogPayload(payload *model.PricelogPayload) {

	if payload.RequestValue == nil || payload.ResponseValue == nil {
		return
	}

	var priceLogDetails *model.PriceLogDetails

	if payload.ActionTypeId == model.PricelogPayloadTypeId_SearchRaw {

		priceLogDetails = m.GenerateRawSearchDetails(payload)

	} else if payload.ActionTypeId == model.PricelogPayloadTypeId_SearchCache {

		priceLogDetails = m.GenerateCachedSearchDetails(payload)

	} else if payload.ActionTypeId == model.PricelogPayloadTypeId_HotelMain || payload.ActionTypeId == model.PricelogPayloadTypeId_BookingPage {

		priceLogDetails = m.GenerateHotelMainDetails(payload)

	} else if payload.ActionTypeId == model.PricelogPayloadTypeId_HotelAdditionals {

		priceLogDetails = m.GenerateHotelAdditionalDetails(payload)

	} else {

		return
	}

	if priceLogDetails == nil {
		return
	}

	checkIn, err := time.Parse(roomresutils.LayoutYYYYMMDD, priceLogDetails.CheckIn)

	if err != nil {
		return
	}

	priceDetails, errJson := json.Marshal(priceLogDetails)

	if errJson != nil {
		return
	}

	priceLog := &repository.PriceLog{
		ProfileId: priceLogDetails.ProfileId,
		AgencyId:  priceLogDetails.AgencyId,
		UserId:    priceLogDetails.UserId,
		ActionId: func() sql.NullString {

			if payload.ActionId != "" {
				return sql.NullString{Valid: true, String: payload.ActionId}
			}

			return sql.NullString{}
		}(),
		RequestedAt:   payload.RequestedAt,
		RequestTypeId: payload.ActionTypeId,
		CheckIn:       checkIn,
		CheckOut:      checkIn.AddDate(0, 0, priceLogDetails.Los),
		PriceDetails:  string(priceDetails),
		CreatedAt:     time.Now().UTC(),
	}

	m.PriceLogRepository.Create(priceLog)
}
