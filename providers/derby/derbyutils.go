package derby

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"os"
	"reflect"
	"roomres/hbemodels/models"
	"strconv"
	"strings"
	"sync"
	"time"
	//. "github.com/ahmetb/go-linq"
)

const (
	//DerbyHotelPrefix   string = "drb_"
	LayoutYYYY_MM_DD string = "2006-01-02"
	LayoutYYYYMMDD   string = "20060102"

	//DerbyProviderId int = 15
)

type HotelIdTransformer struct {
	HotelIdInfoItems map[string]*HotelIdInfo
}

func NewHotelIdTransformer() *HotelIdTransformer {
	return &HotelIdTransformer{HotelIdInfoItems: map[string]*HotelIdInfo{}}
}

type HotelIdInfo struct {
	SupplierHotelId string
	Region          string
}

func TrimSuffix(s, suffix string) string {
	if strings.HasSuffix(s, suffix) {
		s = s[:len(s)-len(suffix)]
	}
	return s
}

func DecodeRoomRef(value string) *RoomRef {

	var roomRef RoomRef
	error := json.Unmarshal([]byte(value), &roomRef)
	if error != nil {
		return nil
	}

	return &roomRef
}


func convertTime(_time string) string {

	newTime, err := time.Parse(LayoutYYYY_MM_DD, _time)
	if err != nil {
		return ""
	}

	return fmt.Sprintf("%d%02d%02d", newTime.Year(), newTime.Month(), newTime.Day())
}

func IsNonRefundableRoom(roomTypeName string) bool {
	return strings.Index(strings.ToLower(roomTypeName), "non-refundable") >= 0
}

func GetCancelAmount(penaltyCharge *PenaltyCharge, nights int, price float32) float32 {
	amount := float32(0.0)

	if penaltyCharge.Amount > 0 {
		amount = penaltyCharge.Amount
	} else if penaltyCharge.Percent > 0 {
		amount = price / float32(100.0) * float32(penaltyCharge.Percent)
	} else if penaltyCharge.Nights > 0 {
		amount = price / float32(nights) * float32(penaltyCharge.Nights)
	}

	return amount
}

func GetCancelDate(checkInDate string, cancelPenalty *CancelPenalty) string {
	arrivalDate, _ := time.Parse("2006-01-02", checkInDate)
	if cancelPenalty.NoShow {
		return GetCalculatedDate(0, arrivalDate)
	}

	if cancelPenalty.Cancellable {
		deadline := cancelPenalty.CancelDeadline
		hours := 0
		if deadline.OffsetTimeUnit == "D" {
			hours += 24 * deadline.OffsetTimeValue
		} else {
			hours += deadline.OffsetTimeValue
		}
		return GetCalculatedDate(hours, arrivalDate)
	}

	return checkInDate
}

func GenerateCancellationPolicyShort(commissionProvider models.ICommissionProvider, cancelPolicy *CancelPolicy, checkInDate string, price float32, nights int) string {
	var cxlPolicy bytes.Buffer
	//cancellableDeadline := ""

	totalRows := len(cancelPolicy.CancelPenalties)
	td := ""
	fd := ""
	for i, cancelPenalty := range cancelPolicy.CancelPenalties {
		if i == 0 && cancelPenalty.Cancellable {
			cxlPolicy.WriteString("If you cancel this booking ")

			deadline := cancelPenalty.CancelDeadline
			penaltyCharge := cancelPenalty.PenaltyCharge
			amount := GetCancelAmount(penaltyCharge, nights, price)
			td = GetCancelDate(checkInDate, cancelPenalty)

			if deadline.OffsetTimeValue > 0 {
				cxlPolicy.WriteString("from now ")
				cxlPolicy.WriteString(fmt.Sprintf(" until %s, cancellation charge 0.0.",
					td))
			} else {
				cxlPolicy.WriteString("from now ")
				cxlPolicy.WriteString(fmt.Sprintf(" until %s, cancellation charge $%.2f.",
					td,
					CalculateCancellationAmount(commissionProvider, amount, 0)))
			}

			//cancellableDeadline = td
		}

		if cxlPolicy.Len() != 0 {
			cxlPolicy.WriteString("<br />")
		}

		if i < totalRows-1 {
			amount := GetCancelAmount(cancelPenalty.PenaltyCharge, nights, price)
			fd = td
			td = GetCancelDate(checkInDate, cancelPolicy.CancelPenalties[i+1])

			if td != fd {
				cxlPolicy.WriteString("If you cancel this booking ")
				cxlPolicy.WriteString(fmt.Sprintf("from %s until %s, cancellation charge=$%.2f.",
					fd,
					td,
					CalculateCancellationAmount(commissionProvider, amount, 0)))
				if amount < price {
					//cancellableDeadline = td
				}
			}
		} else {
			cxlPolicy.WriteString("If you cancel this booking ")
			cxlPolicy.WriteString(fmt.Sprintf("from %s onwards, cancellation charge $%.2f.",
				td,
				CalculateCancellationAmount(commissionProvider, price, 0)))
		}
	}

	return cxlPolicy.String()
}

func CalculateCancellationAmount(commissionProvider models.ICommissionProvider, amount, mandatoryFee float32) float32 {
	// return amount
	if amount > 0 {
		return commissionProvider.CalculateSellRate(amount + mandatoryFee)
	} else {
		return 0
	}
}

func GetFreeCancelDate(cancelPolicy *CancelPolicy, arrivalDate string) (string, string) {
	cancellableDeadline := ""
	if cancelPolicy == nil {
		return "", ""
	}

	message := ""

	cancelPanelties := cancelPolicy.CancelPenalties

	if len(cancelPanelties) > 0 && cancelPanelties[0].Cancellable {
		if cancelPanelties[0].NoShow {
			return "", ""
		}

		checkInDate, _ := time.Parse("2006-01-02", arrivalDate)
		deadline := cancelPanelties[0].CancelDeadline
		penaltyCharge := cancelPanelties[0].PenaltyCharge

		if deadline.OffsetTimeDropType == "BeforeArrival" && deadline.OffsetTimeValue == 0 && penaltyCharge.ChargeBase == "FullStay" {
			return "", ""
		}
		hours := 0
		if deadline.OffsetTimeUnit == "D" {
			hours += 24 * deadline.OffsetTimeValue
		} else {
			hours += deadline.OffsetTimeValue
		}
		freeCancellationDate := GetCalculatedDate(hours, checkInDate)
		cancellableDeadline = GetCalculatedDate(hours+1, checkInDate)
		message = fmt.Sprintf("FREE Cancellation until %s %s", freeCancellationDate, deadline.DealineTime)
	}

	return message, cancellableDeadline
}

func GetCalculatedDate(hours int, baseDate time.Time) string {
	calcDate := baseDate.Add((-1) * time.Hour * time.Duration(hours))
	return calcDate.Format("02-Jan-06")
}

func ConvertToISODate(calcDateStr string) string {
	calcDate, _ := time.Parse("02-Jan-06", calcDateStr)
	return calcDate.Format("2006-01-02")
}

func getResources(pax string) (string, string, string, string, string) {
	adult := "0"
	children := "0"
	k1a := ""
	k2a := ""
	k3a := ""
	if pax == "" {
		return adult, children, k1a, k2a, k3a
	}
	items := strings.Split(pax, "A")
	if items[1] != "" {
		items = strings.Split(items[1], "C")
		adult = items[0]
		items = strings.Split(items[1], "-")
		children = items[0]
		if items[1] != "" {
			items = strings.Split(items[1], ",")
			if len(items) > 0 {
				k1a = items[0]
			}
			if len(items) > 1 {
				k2a = items[1]
			}
			if len(items) > 2 {
				k3a = items[2]
			}
		}
	}

	return adult, children, k1a, k2a, k3a
}

func ConvertObjectsToArray(objectNames []string, input string) string {

	output := input
	transformed := false

	for _, objectName := range objectNames {

		transformed = true

		for transformed {
			output, transformed = ConvertObjectToArray(objectName, output)
		}

	}

	return output
}

func ConvertObjectToArray(objectName string, input string) (string, bool) {

	objectNameSearch := fmt.Sprintf("\"%s\":{", objectName)

	i := strings.Index(input, objectNameSearch)

	if i >= 0 {

		var output bytes.Buffer

		output.WriteString(input[:i])
		output.WriteString(fmt.Sprintf("\"%s\":", objectName))
		output.WriteString("[{")

		var counter int = 1
		var prevCh rune

		for j, ch := range input[i+len(objectNameSearch):] {

			if ch == '{' && prevCh != '\\' {
				counter++
			} else if ch == '}' && prevCh != '\\' {
				counter--
			}

			if counter == 0 {
				output.WriteString("}]")
				output.WriteString(input[i+len(objectNameSearch)+j+1:])
				break
			}

			output.WriteString(string(ch))

			prevCh = ch
		}

		return output.String(), true

	} else {
		return input, false
	}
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

type ClosableChannelPayload func(channel chan interface{})

type ClosableChannel struct {
	Channel  chan interface{}
	IsClosed bool
	Lock     sync.Mutex
}

func NewClosableChannel() *ClosableChannel {
	return &ClosableChannel{IsClosed: false, Channel: make(chan interface{})}
}

func (m *ClosableChannel) Close() {
	m.Lock.Lock()
	m.IsClosed = true
	close(m.Channel)
	m.Lock.Unlock()
}

func (m *ClosableChannel) Execute(payload ClosableChannelPayload) {

	m.Lock.Lock()
	if !m.IsClosed {
		payload(m.Channel)
	}
	m.Lock.Unlock()
}

// setField sets field of v with given name to given value.
func SetField(v interface{}, name string, value string) error {
	// v must be a pointer to a struct
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Ptr || rv.Elem().Kind() != reflect.Struct {
		return errors.New("v must be pointer to struct")
	}

	// Dereference pointer
	rv = rv.Elem()

	// Lookup field by name
	fv := rv.FieldByName(name)
	if !fv.IsValid() {
		return fmt.Errorf("not a field name: %s", name)
	}

	// Field must be exported
	if !fv.CanSet() {
		return fmt.Errorf("cannot set field %s", name)
	}

	// We expect a string field
	if fv.Kind() != reflect.String {
		return fmt.Errorf("%s is not a string field", name)
	}

	// Set the value
	fv.SetString(value)
	return nil
}

const numberBytes = "01234567890"
const hexBytes = "01234567890ABCDEF"
const complexBytes = "01234567890ABCDEFGHIJKLMNOPQRSTUVWXYZ"
const DistributorResID = "346512366"

var letterRunes = []rune("01234567890")

func RandSeq(n int) string {
	b := make([]rune, n)
	for i := range b {
		b[i] = letterRunes[rand.Intn(len(letterRunes))]
	}
	return string(b)
}
func GenerateDistributorResID() string {
	n := 10
	b := make([]byte, n)
	for i := range b {
		b[i] = complexBytes[rand.Intn(len(complexBytes))]
	}
	return string(b)
}
func GenerateDerbyResID() string {
	n := 12
	b := make([]byte, n)
	for i := range b {
		b[i] = hexBytes[rand.Intn(len(hexBytes))]
	}
	return string(b)
}
func GenerateSupplierResID() string {
	n := 8
	b := make([]byte, n)
	for i := range b {
		b[i] = numberBytes[rand.Intn(len(numberBytes))]
	}
	return string(b)
}

func LogToFile(prefix string, content string) {

	return

	currentTime := time.Now()
	filename := currentTime.Format("20060102") + ".log"
	f, err := os.OpenFile("G:/hotel-service/"+filename,
		os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Println(err)
	}
	defer f.Close()

	logger := log.New(f, "roomres/"+prefix, log.LstdFlags)
	logger.Println(content)
}
