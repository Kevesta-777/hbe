package action

import (
	"encoding/json"
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"strconv"
	"strings"
	"time"

	"github.com/stripe/stripe-go/v74"
)

const (
// StripePk         string = "sk_test_4GCs0JDKajd4zhioCN8P0GCv"
// StripeCustomerId string = "cus_DW5YqCVT1igX9S"
// StripeCardId     string = "card_1D8ZZUFPvh2XGKyjKo6NiiwQ"
)

func (m *PaymentAction) StripeRefundExecute(chargeId string, amount float32) bool {

	sc := m.CreateStripeClient()
	amount64 := int64(amount)

	//stripe.Key = m.Context.Profile.GetVariableValueOrEmpty(repository.StripeApiKeyEnum)
	params := &stripe.RefundParams{}
	if amount > 0 {
		params = &stripe.RefundParams{
			Charge: &chargeId,
			Amount: &amount64,
		}
	} else {
		params = &stripe.RefundParams{
			Charge: &chargeId,
		}
	}

	//r, error := refund.New(params)
	r, error := sc.Refunds.New(params)

	if error != nil {
		refundError, _ := json.Marshal(error)
		fmt.Printf("\n\nrefund_error==== %s\n\n", refundError)
		return false
	}
	refundResult, _ := json.Marshal(r)
	fmt.Printf("\n\nrefund_result==== %s\n\n", refundResult)
	return true
}

func (m *PaymentAction) SimplePaymentIntentRelease(profileId int, paymentIntentId string) error {

	if paymentIntentId == "" {
		return nil
	}

	sc := m.CreateStripeClientByProfileId(profileId)

	_, err := sc.PaymentIntents.Cancel(paymentIntentId, nil)

	if err != nil {
		m.Context.Log.LogEvent(utils.EventTypeError, "SimplePaymentIntentRelease", fmt.Sprint("Payment Intent Release Failed", paymentIntentId, err))
	}

	return err
}

func (m *PaymentAction) StripeOrEnettRefundExecute(id int64, amount float32) *repository.PureRefund {

	targetRefund := m.RefundRepository.Get(id)
	booking := m.BookingRepository.Get(targetRefund.BookingId)
	targetAmount := amount
	includeRewards := (booking.PaidByPoints > 0)
	if includeRewards {
		response := m.UserTransactionAction.Refund(&model.UserTransactionRefundRequest{
			AgencyId:   booking.AgencyId,
			UserId:     booking.UserId,
			Amount:     amount,
			ObjectType: 1,
			ObjectId:   booking.BookingId,
		})
		fmt.Printf("\n\nrefundAmount of user_transaction_refund %f \n\n", response.RefundAmount)
		targetAmount = response.RefundAmount

	}
	if targetAmount == 0 {
		targetRefund.Amount = targetAmount
		targetRefund.Status = 1
		targetRefund.ApproverId = m.Context.User.Id
		targetRefund.CompletedAt = time.Now().UTC()
		finalRefund := m.RefundRepository.Save(targetRefund)
		return finalRefund
	}
	if targetRefund.PaymentType == repository.PaymentTypeEnett { //"enett" //Enett Refund

		currency := utils.GetCurrencyFromProfile(booking.ProfileId)

		agencySettings := m.AgencyRepository.GetSettings(booking.AgencyId)
		fmt.Println(booking.CheckOut.String())

		slices := strings.Split(booking.CheckOut.String(), " ")
		departureDate := slices[0]
		/// charge ennet

		debitRequest := &utils.EnettDebitRequest{
			TransId:       "refund-" + strconv.Itoa(int(targetRefund.Id)),
			PrimaryRef:    booking.PaymentRef,
			SecondaryRef:  booking.BookingGroupCode,
			PassengerName: booking.CustomerName,
			DepartureDate: departureDate,
			Notes:         "",
			Amount:        targetAmount,
			Currency:      currency,
			PaymentDate:   time.Now().Format(utils.LayoutYYYYMMDD),
			AgentId:       agencySettings.EnettEcn,
			Payer:         m.CreateEnettClientByProfileId(booking.ProfileId).EnettSettings.RoomResEcn, //  m.EnettClient.EnettSettings.RoomResEcn,
		}

		//response := m.CreateEnettClientByProfileId(booking.ProfileId).ProcessDebitRequest(debitRequest)

		response := m.CreateEnettClientByProfileId(booking.ProfileId).ProcessDebitRequestDoNothing(debitRequest)

		refundLogDb := &model.RefundLogDb{
			RefundLog: &repository.RefundLog{
				BookingId: booking.BookingId,
				RefundId:  int(targetRefund.Id),
				Amount:    targetAmount,
			},
			RequestLog: debitRequest,
		}
		refundLogDb.UpdateRequestLogData()

		m.RefundLogRepository.Save(refundLogDb.RefundLog)

		if response.Successful {

			targetRefund.Amount = targetAmount
			targetRefund.Status = 1
			targetRefund.ApproverId = m.Context.User.Id
			targetRefund.CompletedAt = time.Now().UTC()
			targetRefund.RefundRef = response.TransactionId

			if targetRefund.Amount > 0 {
				m.UpdateBookingBalance(booking, targetRefund)
			}

			finalRefund := m.RefundRepository.Save(targetRefund)
			return finalRefund
		} else {
			return nil

		}

	} else if targetRefund.PaymentType == repository.PaymentTypeCc { //Stripe Refund
		chargeId := targetRefund.PaymentRef
		//stripe.Key = m.Context.Profile.GetVariableValueOrEmpty(repository.StripeApiKeyEnum)
		sc := m.CreateStripeClientByProfileId(booking.ProfileId)
		chargeDetail, err := sc.Charges.Get(chargeId, nil)
		if err != nil {
			return nil
		}

		if chargeDetail.PaymentIntent != nil && chargeDetail.AmountCaptured == 0 {
			_, err := sc.PaymentIntents.Cancel(chargeDetail.PaymentIntent.ID, nil)

			if err != nil {
				return nil
			}
		} else {
			params := &stripe.RefundParams{}
			//if targetAmount > 0 && (targetAmount < targetRefund.Amount) {
			/*if targetAmount > 0 && (booking.ItineraryId > 0 || targetAmount < booking.Total) {
				params = &stripe.RefundParams{
					Charge: chargeId,
					Amount: uint64(targetAmount * 100),
				}
			} else {
				params = &stripe.RefundParams{
					Charge: chargeId,
				}
			}*/

			amount64 := int64(targetAmount * 100)

			params = &stripe.RefundParams{
				Charge: &chargeId,
				Amount: &amount64,
			}

			//r, error := refund.New(params)
			r, error := sc.Refunds.New(params)

			refundResult, _ := json.Marshal(r)
			fmt.Printf("\n\nrefund_result==== %s\n\n", refundResult)

			if error != nil {
				return nil
			}

		}

		targetRefund.Amount = targetAmount
		targetRefund.Status = 1
		targetRefund.ApproverId = m.Context.User.Id
		targetRefund.CompletedAt = time.Now().UTC()
		fmt.Printf("refundRes before confirm", targetRefund.Status)

		if targetRefund.Amount > 0 {
			m.UpdateBookingBalance(booking, targetRefund)
		}

		finalRefund := m.RefundRepository.Save(targetRefund)
		return finalRefund

	} else if targetRefund.PaymentType == repository.PaymentTypePoa {

		if booking.IsPaid() && len(booking.PaymentRef) > 0 {

			targetRefund.Amount = targetAmount
			targetRefund.Status = 1
			targetRefund.ApproverId = m.Context.User.Id
			targetRefund.CompletedAt = time.Now().UTC()
			targetRefund.RefundRef = utils.GeneratePOARefundReference(booking.PaymentRef)

			if targetRefund.Amount > 0 {
				m.UpdateBookingBalance(booking, targetRefund)
			}

			finalRefund := m.RefundRepository.Save(targetRefund)
			return finalRefund
		} else {
			return nil

		}
	}

	return nil
}

func (m *PaymentAction) UpdateBookingBalance(booking *repository.Booking, refund *repository.PureRefund) {

	newBalance := booking.GetRefundBalance() - refund.Amount

	booking.BookingDetails.Balance = &newBalance

	m.BookingRepository.UpdateBookingDetails(
		repository.BookingDetailsUpdateFlagBalance, booking.BookingId, booking.BookingDetails)
}
