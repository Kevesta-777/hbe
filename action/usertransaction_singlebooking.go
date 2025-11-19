package action

import (
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"time"
)

/*


	userTransaction := m.UserTransactionAction.Charge(&model.UserTransactionRequest{
		AgencyId: itineraryRequest.AgencyId,
		UserId:   itineraryRequest.UserId,

		//ObjectType: repository.UserTransactionObjectTypeItinerary,
		//ObjectId:   itinerary.Id,

		TotalAmount: itinerary.TotalChargeAmount,
		PointsToUse: itineraryRequest.PointsToUse,

		Items: func() []*model.UserTransactionItem {

			items := []*model.UserTransactionItem{}

			for _, v := range itinerary.Bookings {

				items = append(items, &model.UserTransactionItem{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   v.BookingId,

					Amount: v.Total,
				})
			}

			return items
		}(),
	})
*/

func (m *UserTransactionAction) ChargeSingleBooking(request *model.UserTransactionBookingRequest) *model.UserTransactionResponse {

	userTransaction := m.Charge(&model.UserTransactionRequest{
		AgencyId: request.AgencyId,
		UserId:   request.UserId,

		TotalAmount: request.TotalAmount,
		PointsToUse: request.PointsToUse,

		Items: func() []*model.UserTransactionItem {

			return []*model.UserTransactionItem{
				{

					ObjectType: repository.UserTransactionObjectTypeBooking,
					ObjectId:   request.BookingId,

					Amount: request.TotalAmount,
				},
			}
		}(),
	})

	m.BookingRepository.UpdatePaidByPoints(request.BookingId, userTransaction.PointsAmount)

	m.BookingAction.PreserveBookingsLoyaltyScopeSingleBooking(&model.SingleBookingScopeRequest{
		AgencyId: request.AgencyId, UserId: request.UserId, BookingId: request.BookingId})

	booking := m.BookingRepository.Get(request.BookingId)

	userTransaction.PointsEarned = booking.PointsEarned

	if userTransaction.FullAmountPaidByPoints {

		m.BookingRepository.UpdateRefPaidAt(request.BookingId, "loyalty", utils.NullTime{Valid: true, Time: time.Now()})
	}

	//PreserveBookingsLoyaltyScopeSingleBooking

	//fmt.Printf("RRR %v \n", *request)
	fmt.Printf("TTT %v \n", *userTransaction)

	//m.ActivateTransactions(userTransaction)

	// update booking scope

	return userTransaction
}
