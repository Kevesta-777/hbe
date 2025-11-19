package deferred

import (
	"roomres/utils"
	"time"
)

const (
	DeferDays int = 4
)

func DeferPaymentMessage(cancellationDeadline utils.NullTime, deferDays int) string {

	deferPaymentDate := DeferPaymentDate(cancellationDeadline, deferDays)

	if deferPaymentDate == "" {
		return ""
	}

	dt, _ := time.Parse(utils.LayoutYYYYMMDD, deferPaymentDate)

	return dt.Format(utils.LayoutDD_Month_YYYY)
}

func DeferPaymentDateString(cancellationDeadline string, deferDays int) string {
	return DeferPaymentDate(
		utils.NullTime{
			Time:  utils.ConvertStringToTimeWithFormat(cancellationDeadline, utils.LayoutYYYYMMDD),
			Valid: cancellationDeadline != "",
		}, deferDays)
}

func DeferPaymentDate(cancellationDeadline utils.NullTime, deferDays int) string {

	if !AllowDeferNull(cancellationDeadline, deferDays) {
		return ""
	}

	return cancellationDeadline.Time.Add(-time.Hour * time.Duration(24*deferDays)).Format(utils.LayoutYYYYMMDD)
}

func DeferPaymentDateValue(cancellationDeadline utils.NullTime, deferDays int) utils.NullTime {

	if !AllowDeferNull(cancellationDeadline, deferDays) {
		return utils.NullTime{}
	}

	return utils.NullTime{Valid: true, Time: cancellationDeadline.Time.Add(-time.Hour * time.Duration(24*deferDays))}
}

func AllowDeferString(cancellationDeadline string, deferDays int) bool {
	return AllowDeferNull(utils.NullTime{
		Time:  utils.ConvertStringToTimeWithFormat(cancellationDeadline, utils.LayoutYYYYMMDD),
		Valid: cancellationDeadline != "",
	}, deferDays)
}

func AllowDeferNull(cancellationDeadline utils.NullTime, deferDays int) bool {
	return cancellationDeadline.Valid && AllowDefer(time.Now(), cancellationDeadline.Time, deferDays)
}

func AllowDefer(currentTime, cancellationDeadline time.Time, deferDays int) bool {

	c := cancellationDeadline.Add(-time.Hour * time.Duration(24*deferDays))

	if currentTime.Before(c) {
		return true
	}

	return false
}

func CheckDeferDeadline(currentTime, cancellationDeadline time.Time, deferDays int) bool {

	h := cancellationDeadline.Add(-time.Duration(24*deferDays) * time.Hour)

	if h.Before(currentTime) {
		return true
	}

	return false
}
