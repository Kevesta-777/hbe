package deferred

import (
	"roomres/repository"
	"roomres/utils"
	"strings"
	"time"
)

func IsPaymentMethodPaymentOnAccount(paymentMethod string) bool {
	return strings.EqualFold(paymentMethod, repository.PaymentTypePoa)
}

func IsPaymentMethodCreditCard(paymentMethod string) bool {
	return strings.EqualFold(paymentMethod, repository.PaymentTypeCc)
}

func IsPayLater(paymentMethod string) bool {
	return IsPaymentMethodPaymentOnAccount(paymentMethod) || IsPaymentMethodCreditCard(paymentMethod)
}

func PayByDateToDisplay(payByDate utils.NullTime) string {

	if payByDate.Valid {
		return payByDate.Time.Format(utils.LayoutDD_Month_YYYY)
	}

	return ""
}

func CalculateCreditCardPayInDate(payInDate time.Time) time.Time {
	return payInDate
}

func CalculatePaymentOnAccountPayInDate(payInDate time.Time) time.Time {

	paymentWeekPayInDate := payInDate.AddDate(0, 0, -7)

	for {
		paymentWeekPayInDate = paymentWeekPayInDate.AddDate(0, 0, -1)

		if paymentWeekPayInDate.Weekday() == time.Sunday {
			break
		}
	}

	return paymentWeekPayInDate
}

func CheckDeferDeadlinePayByDateCreditCard(currentTime, payByDate time.Time) bool {

	if CalculateCreditCardPayInDate(payByDate).Before(currentTime) {
		return true
	}

	return false
}

func CheckDeferDeadlinePayByDatePOA(currentTime, payByDate time.Time) bool {

	poaInvoiceSunday := CalculatePaymentOnAccountPayInDate(payByDate)
	currentDateSunday := CalculatePaymentOnAccountPayInDate(currentTime)

	if utils.CompareDay(poaInvoiceSunday, currentDateSunday) {
		return true
	}

	return false
}
