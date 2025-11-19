package utils

import (
	"strings"
	"time"

	"github.com/labstack/gommon/log"
)

const (
	ZERO_TIME = "0001-01-01T00:00:00Z"

	LayoutYYYY_MM_DD_T_HH_MM_SSZ = "2006-01-02T15:04:05Z"

	LayoutDD_MMM_YYYY_HH_MM = "02-Jan-2006 15:04"
)

func GetCompanyLocation() *time.Location {

	loc, err := time.LoadLocation("Australia/Sydney")
	if err != nil {
		panic(err)
	}

	return loc
}

func GetLocalCompanyTime(utcTime time.Time) time.Time {

	return utcTime.In(GetCompanyLocation())
}

func GetCurrentLocalCompanyTime() time.Time {
	return GetLocalCompanyTime(time.Now().UTC())
}

func GetLocalProfileTime(profileId int, utcTime time.Time) time.Time {

	loc, err := time.LoadLocation(GetTimeZoneByProfileId(profileId))
	if err != nil {
		//panic(err)
		loc = time.UTC
	}

	return utcTime.In(loc)
}

func ConvertLocalToUTC(profileId int, localTime time.Time) time.Time {

	localTimeWithLocation := CloneDate(localTime, GetLocationByProfileId(profileId))

	return localTimeWithLocation.UTC()
}

func GetLocationByProfileId(profileId int) *time.Location {
	loc, err := time.LoadLocation(GetTimeZoneByProfileId(profileId))

	if err != nil {
		return nil
	}

	return loc
}

func GetTimeZoneByProfileId(profileId int) string {

	if profileId == 2 {
		return "America/New_York"
	} else if profileId == 3 {
		return "Pacific/Auckland"
	}

	return "Australia/Sydney"
}

func GetCanonicDate(value string) time.Time {

	v := strings.Split(value, "T")[0]

	m, _ := time.Parse(LayoutYYYYMMDD, v)

	return m
}

func ConvertStringToTimeWithFormat(value string, format string) time.Time {

	m, _ := time.Parse(format, value)

	return m
}

func ConvertTimeToStringWithFormat(value time.Time, format string) string {
	return value.Format(format)
}

func ConvertStringToTimeWithFormatAndLocation(value string, format string, loc *time.Location) time.Time {

	m, _ := time.ParseInLocation(format, value, loc)

	return m
}

func GetDiffOfTwoTime(value1 time.Time, value2 time.Time) int {
	return int(value2.Sub(value1).Hours())
}

func ConvertISOStringToDate(value string) time.Time {

	m, _ := time.Parse("2006-01-02T15:04:05", value)

	return m
}

func ConvertISOStringToDateYYYMMDD(value string) time.Time {

	m, _ := time.Parse("2006-01-02", value)

	return m
}

func ConvertISOStringToDateMMDDYYYY(value string) time.Time {

	m, _ := time.Parse("01-02-2006", value)

	return m
}

func ConvertISOStringToMMDDYYYY(value string) time.Time {

	m, _ := time.Parse("02-01-2006", value)

	return m
}

func AdjustYMD(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
}

func CloneDate(date time.Time, cloneLocation *time.Location) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), date.Hour(), date.Minute(), date.Second(), date.Nanosecond(), cloneLocation)
}

func ConvertDateToString(value time.Time) string {

	const (
		layoutFrom string = "02-Jan-2006"
	)

	return value.Format(layoutFrom)
}

func ConvertDateToString1(value time.Time) string {
	const (
		layoutFrom string = "02-01-2006"
	)

	return value.Format(layoutFrom)
}

func ConvertDateToString2(value time.Time) string {
	const (
		layoutFrom string = "2006-01-02"
	)

	return value.Format(layoutFrom)
}

func AdjustDateToYMD(date string) (string, time.Time) {

	d, err := time.Parse(LayoutYYYYMMDD, date)

	if err != nil {

		const (
			layoutFrom string = "02-Jan-2006"
		)

		d, err := time.Parse(layoutFrom, date)

		if err != nil {
			return date, d
		}

		return d.Format(LayoutYYYYMMDD), d
	}

	return date, d
}

// FewDaysLater return time that days after
func FewDaysLater(day int) time.Time {
	return FewDurationLater(time.Duration(day) * 24 * time.Hour)
}

// FewDurationLater return time that hrs after
func FewDurationLater(duration time.Duration) time.Time {
	// When Save time should considering UTC
	baseTime := time.Now()
	log.Debugf("basetime : %s", baseTime)
	fewDurationLater := baseTime.Add(duration)
	log.Debugf("time : %s", fewDurationLater)
	return fewDurationLater
}

// FewDurationLaterFrom return time that hrs after
func FewDurationLaterFrom(baseTime time.Time, duration time.Duration) time.Time {
	// When Save time should considering UTC
	log.Debugf("basetime : %s", baseTime)
	fewDurationLater := baseTime.Add(duration)
	log.Debugf("time : %s", fewDurationLater)
	return fewDurationLater
}

// FewDurationBeforeFrom return time that hrs after
func FewDurationBeforeFrom(value string, day int) string {
	// When Save time should considering UTC
	before := ConvertISOStringToMMDDYYYY(value)
	fewDurationBefore := before.AddDate(0, 0, -day)
	then := ConvertDateToString1(fewDurationBefore)
	return then
}

func TimeAfterOrEqual(x, y time.Time) bool {
	return x.After(y) || x.Equal(y)
}

func TimeBeforeOrEqual(x, y time.Time) bool {
	return x.Before(y) || x.Equal(y)
}

func TimeBetween(m, x, y time.Time) bool {

	return TimeAfterOrEqual(m, x) && TimeBeforeOrEqual(m, y)
}

func MicroTime() float64 {
	loc, _ := time.LoadLocation("UTC")
	now := time.Now().In(loc)
	micSeconds := float64(now.Nanosecond()) / 1000000000
	return float64(now.Unix()) + micSeconds
}

func UnixMilli(t time.Time) int64 {
	return t.UnixNano() / 1e6
}

func CompareDay(x, y time.Time) bool {
	return x.Year() == y.Year() && x.Month() == y.Month() && x.Day() == y.Day()
}

func TruncateToDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func GetFirstWeekdayBefore(sourceDate time.Time, targetWeekday time.Weekday) time.Time {

	targetDate := sourceDate

	for {
		if targetDate.Weekday() == targetWeekday {
			break
		}

		targetDate = targetDate.AddDate(0, 0, -1)
	}

	return targetDate
}
