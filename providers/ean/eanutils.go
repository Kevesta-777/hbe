package ean

import (
	"bytes"
	"fmt"
	roomresutils "roomres/utils"
	"time"
)

func GenerateSignature(apiKey string, password string) string {

	now := time.Now()

	var signature bytes.Buffer

	signature.WriteString(apiKey)
	signature.WriteString(password)
	signature.WriteString(fmt.Sprint(now.Unix()))

	return roomresutils.GetMD5Hash(signature.String())
}

func GenerateCancellationPolicyText(cancelPolicyInfoList *CancelPolicyInfoList) string {

	return ""
}

func GenerateCancellationDeadline(checkIn time.Time, cancelPolicyInfoList *CancelPolicyInfoList) string {

	var deadline string

	if len(cancelPolicyInfoList.CancelPolicyInfo) > 0 {

		var lastFreeCxl *CancelPolicyInfo

		for i := len(cancelPolicyInfoList.CancelPolicyInfo) - 1; i >= 0; i-- {

			item := cancelPolicyInfoList.CancelPolicyInfo[i]

			if item.NightCount == 0 && item.Percent == 0 {

				lastFreeCxl = item
			}
		}

		if lastFreeCxl != nil {

			clxDate := checkIn.Add(-time.Duration(int64(time.Hour) * int64(lastFreeCxl.StartWindowHours)))

			deadline = clxDate.Format(roomresutils.LayoutYYYYMMDD)
		}
	}

	return deadline
}

func GenerateFreeCancellationPolicyText(checkIn time.Time, cancelPolicyInfoList *CancelPolicyInfoList) string {

	var clxText bytes.Buffer

	if len(cancelPolicyInfoList.CancelPolicyInfo) > 0 {

		var lastFreeCxl *CancelPolicyInfo

		for i := len(cancelPolicyInfoList.CancelPolicyInfo) - 1; i >= 0; i-- {

			item := cancelPolicyInfoList.CancelPolicyInfo[i]

			if item.NightCount == 0 && item.Percent == 0 {

				lastFreeCxl = item
			}
		}

		if lastFreeCxl != nil {

			clxText.WriteString("FREE Cancellation")
			clxText.WriteString(" until ")

			clxDate := checkIn.Add(-time.Duration(int64(time.Hour) * int64(lastFreeCxl.StartWindowHours)))

			clxText.WriteString(clxDate.Format("02/01/2006"))
			clxText.WriteString(" ")
			clxText.WriteString(lastFreeCxl.CancelTime)
			clxText.WriteString(lastFreeCxl.TimeZoneDescription)
		}

	}

	return clxText.String()
}

func GetDynamicValToString(x interface{}) string {

	switch x.(type) {
	case nil:
		return ""
	case int:
		return fmt.Sprintf("%d", x.(int))
	case string:
		return x.(string)
	default:
		return ""
	}
}
