package action

import (
	"fmt"
	"roomres/action"
	"roomres/action/multitour"
	apiutils "roomres/api/utils"
	"roomres/model"
	repository2 "roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"time"

	. "roomres/api/model"
	"roomres/api/repository"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
)

type BookingAction struct {
	Context                        echo.Context
	RrContext                      *rrcontext.Context
	BookingRepository              *repository.BookingRepository
	ProfileRepository              repository2.IProfileRepository
	BookingAgentRequestRepository  repository2.IBookingAgentRequestRepository
	RefundAction                   *action.RefundAction
	SupplierStatementBookingAction *action.SupplierStatementBookingAction
	MultiTourAction                *multitour.MultiTourAction
	BookingRepositoryForSp         repository2.IBookingRepository
	// BookingAgentRequest            repository2.IBoo
}

func NewBookingAction(context echo.Context, rrcontext *rrcontext.Context) *BookingAction {
	return &BookingAction{
		Context:                        context,
		RrContext:                      rrcontext,
		BookingRepository:              repository.NewBookingRepository(context.Get("db").(*gorm.DB)),
		ProfileRepository:              rrcontext.RepositoryFactory.CreateProfileRepository(),
		BookingAgentRequestRepository:  rrcontext.RepositoryFactory.CreateBookingAgentRequestRepository(),
		BookingRepositoryForSp:         rrcontext.RepositoryFactory.CreateBookingRepository(),
		RefundAction:                   action.NewRefundAction(rrcontext),
		SupplierStatementBookingAction: action.NewSupplierStatementBookingAction(rrcontext),
		MultiTourAction:                multitour.NewMultiTourAction(rrcontext),
	}
}

func (m *BookingAction) GetBookings(searchItem *BookingSearch) (bookings []*Booking, totalCount int, err error) {

	bookings, totalCount, err = m.BookingRepository.FindBookings(searchItem)
	return
}

func (m *BookingAction) GetSpecialRequests(id int) ([]*model.BookingAgentRequest, error) {

	fmt.Println("requested booking id---------->", id)
	bookings := m.BookingAgentRequestRepository.GetSpecialRequests(id)
	bookingRecords := []*model.BookingAgentRequest{}

	for _, booking := range bookings {
		item := &model.BookingAgentRequest{
			RequestType:    booking.RequestTypeId,
			RequestMessage: booking.RequestMessage,
			RequestAt:      booking.CreatedAt,
		}
		bookingRecords = append(bookingRecords, item)
	}
	return bookingRecords, nil
}

func (m *BookingAction) GetBooking(id int) (*Booking, error) {

	booking, err := m.BookingRepository.Find(id)

	if booking.DetailInfo != nil {
		booking.DetailInfo.Notes = utils.PrepareBookingNotes(booking.DetailInfo.Notes)
	}

	booking.SupplierBookingStatements = m.SupplierStatementBookingAction.ListSupplierBookingStatementsByBookingId(id)

	if booking.ProductTypeId == repository2.ProductTypeIdAttraction {
		if booking.ActivityDetails.Valid {

			attractionDetails, err := model.NewAttractionDetailsFromJson(booking.ActivityDetails.String)

			if err == nil {
				booking.AttractionDetail = m.AttractionDetailMapping(attractionDetails)

				if booking.DetailInfo == nil {
					booking.DetailInfo = &BookingDetails{}
				}

				booking.DetailInfo.CancelPolicies = attractionDetails.CancellationPolicyText
			}

		}
	} else if booking.ProductTypeId == repository2.ProductTypeIdCarRental {
		if booking.ActivityDetails.Valid {
			carrentalDetails, err := model.NewCarRentalDetailsFromJson(booking.ActivityDetails.String)

			if err == nil {
				booking.CarRentalDetail = carrentalDetails

				if booking.DetailInfo == nil {
					booking.DetailInfo = &BookingDetails{}
				}

				booking.DetailInfo.CancelPolicies = carrentalDetails.CancellationPolicyText
			}
		}
	} else if booking.ProductTypeId == repository2.ProductTypeIdMultiTour {
		if booking.ActivityDetails.Valid {
			multitourDetails, err := model.NewMultiTourDetailsFromJson(booking.ActivityDetails.String)

			if err == nil {
				booking.MultiTourDetail = multitourDetails

				if booking.DetailInfo == nil {
					booking.DetailInfo = &BookingDetails{}
				}

				booking.DetailInfo.CancelPolicies = multitourDetails.CancellationPolicyText
				cancellationDeadline := m.MultiTourAction.GenerateCancelDeadline(&model.MultiTourBookingDb{
					Details: multitourDetails,
				})

				if cancellationDeadline != "" {
					fullPaymentDeadline := ""
					cancellationDeadlineDate, _ := time.Parse(utils.LayoutYYYYMMDD, cancellationDeadline)
					fullPaymentDeadlineDate := cancellationDeadlineDate.AddDate(0, 0, action.FULL_PAYMENT_DEADLINE_GAP)
					if fullPaymentDeadlineDate.After(time.Now().AddDate(0, 0, 2)) {
						fullPaymentDeadline = fullPaymentDeadlineDate.Format(utils.LayoutYYYYMMDD)
					}

					booking.FullPaymentDeadlineDate = fullPaymentDeadline
				}
			}
		}
	}

	if booking.PaymentRef != "" && booking.PaymentType == "cc" {
		profile := m.ProfileRepository.Get(booking.ProfileId, true)
		stripeApiKey := profile.GetVariableValueOrEmpty(repository2.StripeApiKeyEnum)

		stripeInfo, err := apiutils.GetStripeInfo(booking.PaymentRef, stripeApiKey)
		if err != nil {
			booking.StripeInfoMessage = "unable to retrieve"
		} else {
			if stripeInfo.AmountRefunded > 0 {
				if stripeInfo.AmountRefunded == stripeInfo.Amount {
					booking.StripeInfoMessage = fmt.Sprintf("stripe: %.2f$ - Fully Refunded", float32(stripeInfo.Amount)/100.0)
				} else {
					booking.StripeInfoMessage = fmt.Sprintf("stripe: %.2f$ - Partially Refunded", float32(stripeInfo.Amount-stripeInfo.AmountRefunded)/100.0)
				}
			} else if stripeInfo.Captured {
				booking.StripeInfoMessage = fmt.Sprintf("stripe: %.2f$ - Captured", float32(stripeInfo.AmountCaptured)/100.0)
			} else {
				booking.StripeInfoMessage = fmt.Sprintf("stripe: %.2f$ - Not Captured", float32(stripeInfo.Amount)/100.0)
			}
		}

		if booking.SecondaryPaymentRef != "" && booking.PaymentType == "cc" {
			stripeInfo, err := apiutils.GetStripeInfo(booking.SecondaryPaymentRef, stripeApiKey)
			if err != nil {
				booking.StripeInfoMessageForSecondary = "unable to retrieve"
			} else {
				if stripeInfo.AmountRefunded > 0 {
					if stripeInfo.AmountRefunded == stripeInfo.Amount {
						booking.StripeInfoMessageForSecondary = fmt.Sprintf("stripe: %.2f$ - Fully Refunded", float32(stripeInfo.Amount)/100.0)
					} else {
						booking.StripeInfoMessageForSecondary = fmt.Sprintf("stripe: %.2f$ - Partially Refunded", float32(stripeInfo.Amount-stripeInfo.AmountRefunded)/100.0)
					}
				} else if stripeInfo.Captured {
					booking.StripeInfoMessageForSecondary = fmt.Sprintf("stripe: %.2f$ - Captured", float32(stripeInfo.AmountCaptured)/100.0)
				} else {
					booking.StripeInfoMessageForSecondary = fmt.Sprintf("stripe: %.2f$ - Not Captured", float32(stripeInfo.Amount)/100.0)
				}
			}
		}
	}

	return booking, err
}

func (m *BookingAction) GetBookingComment(request *BookingCommentRequest) (response *BookingCommentResponse) {

	booking, _ := m.BookingRepository.Find(request.BookingId)

	if booking.DetailInfo != nil {
		return &BookingCommentResponse{
			BookingId:      request.BookingId,
			BookingComment: utils.PrepareBookingNotes(booking.DetailInfo.Notes),
		}
	}
	return &BookingCommentResponse{
		BookingId:      request.BookingId,
		BookingComment: "",
	}
}

func (m *BookingAction) GetBookingsAll(searchItem *BookingAllSearch) (bookings []*Booking, totalCount int, err error) {

	bookings, totalCount, err = m.BookingRepository.FindBookingsAll(searchItem)
	for _, booking := range bookings {

		if booking.DetailInfo == nil {
			booking.DetailInfo = &BookingDetails{}
		}

		booking.DetailInfo.Notes = utils.RemoveDatetime(booking.DetailInfo.Notes)

		refunds := m.RefundAction.GetRefundsByBookingId(booking.Id)

		if refunds != nil && len(refunds) > 0 {

			lastRefund := refunds[len(refunds)-1]
			if lastRefund != nil {
				booking.RefundStatus = lastRefund.Status
				booking.IsPartialRefund = lastRefund.Partial
			}
		}
	}
	return
}

func (m *BookingAction) GetHeldBookings(searchItem *BookingAllSearch) (bookings []*Booking, totalCount int, err error) {

	bookings, totalCount, err = m.BookingRepository.FindHeldBookings(searchItem)
	return
}

func (m *BookingAction) GetBookingsWithDeferredConfirmed(searchItem *BookingSearch) (bookings []*Booking, totalCount int, err error) {

	bookings, totalCount, err = m.BookingRepository.FindBookingsWithDeferredConfirmed(searchItem)
	return
}

func (m *BookingAction) GetBookingsWithDeferredHeld(searchItem *HeldAndDefferedBookingSearch) (bookings []*Booking, totalCount int, err error) {

	bookings, totalCount, err = m.BookingRepository.FindBookingsWithDeferredHeld(searchItem)
	return
}

func (m *BookingAction) GetBookingsByProvider(searchItem *BookingForSupplierSearch) (bookings []*Booking, totalCount int, err error) {

	bookings, totalCount, err = m.BookingRepository.FindBookingsByProvider(searchItem)
	return
}

func (m *BookingAction) GetBookingsByProviderAndRef(searchItem *ProviderAndRefSearchRequest) (res *ProviderAndRefSearchResponse, err error) {

	res, err = m.BookingRepository.FindBookingsByProviderAndRef(searchItem)
	return
}

func (m *BookingAction) GetMatchesWithSupplierBooking(searchItem *BookingForSupplierSearch) (bookings []*Booking, totalCount int, err error) {

	bookings, totalCount, err = m.BookingRepository.FindMatchesWithSupplierBooking(searchItem)
	return
}

func (m *BookingAction) GetBookingsNullPaidDate(searchItem *BookingSearch) (bookings []*Booking, totalCount int, err error) {

	bookings, totalCount, err = m.BookingRepository.FindBookingsNullPaidDate(searchItem)
	return
}

func (m *BookingAction) UpdateBooking(booking *Booking) error {
	return m.BookingRepository.Update(booking)
}

func (m *BookingAction) UpdateBookingPaidDate(booking *Booking) (*Booking, error) {
	err := m.BookingRepository.UpdatePaidDate(booking)
	if err != nil {
		return nil, err
	}

	return m.GetBooking(booking.Id)
}
