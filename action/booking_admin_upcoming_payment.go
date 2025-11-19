package action

import (
	"roomres/model"
	"roomres/utils"
	"time"
)

func (m *BookingAction) GetBookingsWithUpcomingPayment(request *model.BookingSearchForUpcomingPayment) *model.BookingsForUpcomingPayment {

	upcomingPayments := []*model.UpcomingPayment{}

	bookingsForUpcomingPayment, count, err := m.BookingRepository.FindBookingsWithUpcomingPayment(request.Query, request.Offset, request.Limit)

	if err != nil {
		return &model.BookingsForUpcomingPayment{
			Total:               0,
			Offset:              request.Offset,
			PageSize:            request.Limit,
			UpcomingPaymentList: nil,
		}
	}

	for _, item := range bookingsForUpcomingPayment {
		upcomingPayment := &model.UpcomingPayment{
			Id:                     item.Id,
			CheckIn:                item.CheckIn,
			ProviderName:           item.ProviderName,
			CancellationDeadline:   item.CancellationDeadline,
			RequestedPaymentMethod: item.RequestedPaymentMethod,
			BookingPayByDate: func() *time.Time {
				if item.BookingPayByDate.Valid {
					t := utils.GetLocalCompanyTime(item.BookingPayByDate.Time)
					return &t
				}
				return nil
			}(),
			ItineraryPayByDate: func() *time.Time {
				if item.ItineraryPayByDate.Valid {
					t := utils.GetLocalCompanyTime(item.ItineraryPayByDate.Time)
					return &t
				}
				return nil
			}(),
			IsCritical: func() bool {
				if item.ItineraryPayByDate.Valid {
					payByDate := utils.GetLocalCompanyTime(item.ItineraryPayByDate.Time)
					return payByDate.Before(time.Now())
				}
				return false
			}(),
		}
		upcomingPayments = append(upcomingPayments, upcomingPayment)
	}

	return &model.BookingsForUpcomingPayment{
		Total:               count,
		Offset:              request.Offset,
		PageSize:            request.Limit,
		UpcomingPaymentList: upcomingPayments,
	}
}
