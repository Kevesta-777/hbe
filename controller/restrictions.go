package controller

import (
	"encoding/json"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
)

func (m *ItineraryController) RestrictItineraryData(itinerary *repository.Itinerary) {

	for _, booking := range itinerary.Bookings {
		booking.Details = ""
	}
}

func (m *ItineraryController) SetTransferDetail(itinerary *repository.Itinerary) {

	for _, booking := range itinerary.TransferBookings {
		var transferDetail *model.TransferDetails

		json.Unmarshal([]byte(booking.DetailsJson), &transferDetail)
		booking.Transfers = transferDetail.BookingRequest.Request.Transfers
		for _, transfer := range transferDetail.BookingRequest.Request.Transfers {
			transfer.ProductImage = utils.GetImageUrlByProductType(transfer.ProductType)
		}
	}
}

func (m *ItineraryController) SetAttractionDetail(itinerary *repository.Itinerary) {

	for _, booking := range itinerary.AttractionBookings {

		activityDb, err := model.NewAttractionBookingDbFromBooking(booking)

		if err != nil {
			// do something
			continue
		}

		booking.Activities = activityDb.Details
	}
}

func (m *ItineraryController) SetCarRentalDetail(itinerary *repository.Itinerary) {

	for _, booking := range itinerary.CarRentalBookings {

		activityDb, err := model.NewCarRentalBookingDbFromBooking(booking)

		if err != nil {
			// do something
			continue
		}

		booking.Activities = activityDb.Details
	}
}

func (m *ItineraryController) SetMultiTourDetail(itinerary *repository.Itinerary) {

	for _, booking := range itinerary.MultiTourBookings {

		activityDb, err := model.NewMultiTourBookingDbFromBooking(booking)

		if err != nil {
			// do something
			continue
		}

		booking.Activities = activityDb.Details
	}
}
