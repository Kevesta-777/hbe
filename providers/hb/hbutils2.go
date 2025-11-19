package hb

import (
	"bytes"
	"fmt"
	"roomres/utils"
	"strconv"
	"time"

	. "github.com/ahmetb/go-linq"
)

func GenerateCancellationDeadline(cancelPolicies []*CancelationPolicy) string {

	var deadline string

	From(cancelPolicies).OrderBy(func(t interface{}) interface{} {
		return t.(*CancelationPolicy).From
	}).ToSlice(&cancelPolicies)

	for _, cancelPolicy := range cancelPolicies {

		amount := ConvertStringToFloat32(cancelPolicy.Amount)

		if amount > 0.0 {
			fd, _ := time.Parse(time.RFC3339, cancelPolicy.From)
			deadline = fd.Format(utils.LayoutYYYYMMDD)

			break
		}

	}

	return deadline
}

func (m *HBClient) GenerateCancellationPolicyShort(cancelPolicies []*CancelationPolicy) string {
	var cxlPolicy bytes.Buffer
	From(cancelPolicies).OrderBy(func(t interface{}) interface{} {
		return t.(*CancelationPolicy).From
	}).ToSlice(&cancelPolicies)
	lastDate := ""
	for i, cancelPolicy := range cancelPolicies {
		if cxlPolicy.Len() != 0 {

			cxlPolicy.WriteString("<br />")
		}

		cxlPolicy.WriteString("If you cancel this booking ")

		sellAmount := m.CommissionProvider.CalculateSellRate(ConvertStringToFloat32(cancelPolicy.Amount))

		if lastDate == "" {
			fd, _ := time.Parse(time.RFC3339, cancelPolicy.From)
			td := fd.AddDate(0, 0, -1)
			lastDate = fd.Format("02/01/2006")
			cxlPolicy.WriteString("from now ")
			cxlPolicy.WriteString(fmt.Sprintf(" until %s, cancellation charge=$%.2f.",
				td.Format(utils.LayoutDD_Month_YYYY),
				0.0))
		} else {
			fd, _ := time.Parse("02/01/2006", lastDate)
			fd2, _ := time.Parse(time.RFC3339, cancelPolicy.From)
			td := fd2.AddDate(0, 0, -1)
			lastDate = fd2.Format("02/01/2006")

			cxlPolicy.WriteString(fmt.Sprintf("from %[1]s until %[2]s, cancellation charge=$%.2f.",
				fd.Format(utils.LayoutDD_Month_YYYY),
				td.Format(utils.LayoutDD_Month_YYYY),
				sellAmount))
		}

		if i == len(cancelPolicies)-1 {
			if cxlPolicy.Len() != 0 {
				cxlPolicy.WriteString("<br />")
			}
			lastDateParsed, _ := time.Parse("02/01/2006", lastDate)
			cxlPolicy.WriteString(fmt.Sprintf("from %s onwards, cancellation charge $%.2f.",
				lastDateParsed.Format(utils.LayoutDD_Month_YYYY),
				sellAmount))
		}
	}

	return cxlPolicy.String()
}

func GetFreeCancelDate(cancelPolicies []*CancelationPolicy) string {
	message := ""
	From(cancelPolicies).OrderBy(func(t interface{}) interface{} {
		return t.(*CancelationPolicy).From
	}).ToSlice(&cancelPolicies)

	if cancelPolicies != nil {
		freeCondition := cancelPolicies[0]
		//fd, _ := time.Parse("2006-01-02T15:04:05-07:00", freeCondition.From)
		fd, _ := time.Parse(time.RFC3339, freeCondition.From)
		fd = fd.AddDate(0, 0, -1)
		lastDate := fd.Format(utils.LayoutDD_Month_YYYY)

		if freeCondition != nil {
			message = fmt.Sprintf("FREE Cancellation until %s", lastDate)
		}
	}

	return message
}

func ConvertStringToInt(s string) int {
	r, _ := strconv.Atoi(s)
	return r
}

func ConvertStringToFloat32(s string) float32 {
	r, _ := strconv.ParseFloat(s, 32)
	return float32(r)
}

func ConvertIntToString(s int) string {
	return strconv.Itoa(s)
}

func ConvertFloat32ToString(s float32) string {
	return fmt.Sprintf("%f", s)
}
