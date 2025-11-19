package booking

import (
	"bytes"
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
	//BookingHotelPrefix   string = "drb_"
	LayoutYYYY_MM_DD string = "2006-01-02"
	LayoutYYYYMMDD   string = "20060102"

	//BookingProviderId int = 15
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

func convertTime(_time string) string {

	newTime, err := time.Parse(LayoutYYYY_MM_DD, _time)
	if err != nil {
		return ""
	}

	return fmt.Sprintf("%d%02d%02d", newTime.Year(), newTime.Month(), newTime.Day())
}

func GenerateCancellationPolicyShort(commissionProvider models.ICommissionProvider, cancelPolicy []*CancellationInfo, checkInDate string, price float32, nights int) (string, string) {
	var cxlPolicy bytes.Buffer
	cancellableDeadline := ""
	var fromTime time.Time
	var untilTime time.Time
	isFinished := false
	for _, cancellationInfo := range cancelPolicy {
		fromTime, _ = time.Parse("2006-01-02 15:04:05", cancellationInfo.From)
		untilTime, _ = time.Parse("2006-01-02 15:04:05", cancellationInfo.Until)
		if cancellationInfo.Fee == 0 {
			cxlPolicy.WriteString("If you cancel this booking ")
			cxlPolicy.WriteString("from now ")
			cxlPolicy.WriteString(fmt.Sprintf(" until %s, cancellation charge 0.0.",
				untilTime.Format("02-Jan-06 15:04")))
			cancellableDeadline = untilTime.Format("2006-01-02 15:04")
			cxlPolicy.WriteString("<br />")
		} else {
			if cancellationInfo.Until != "" {
				if cancellationInfo.From != cancellationInfo.Until {
					cxlPolicy.WriteString("If you cancel this booking ")
					cxlPolicy.WriteString(fmt.Sprintf("from %s until %s, cancellation charge=$%.2f.",
						fromTime.Format("02-Jan-06 15:04"),
						untilTime.Format("02-Jan-06 15:04"),
						CalculateCancellationAmount(commissionProvider, cancellationInfo.Fee, 0)))
					if cancellationInfo.Fee < price {
						cancellableDeadline = untilTime.Format("2006-01-02 15:04")
					}
					cxlPolicy.WriteString("<br />")
				}
			} else {
				isFinished = true
				cxlPolicy.WriteString("If you cancel this booking ")
				cxlPolicy.WriteString(fmt.Sprintf("from %s onwards, cancellation charge $%.2f.",
					fromTime.Format("02-Jan-06 15:04"),
					CalculateCancellationAmount(commissionProvider, cancellationInfo.Fee, 0)))
			}
		}
	}
	if !isFinished {
		cxlPolicy.WriteString("If you cancel this booking ")
		cxlPolicy.WriteString(fmt.Sprintf("from %s onwards, cancellation charge $%.2f.",
			untilTime.Format("02-Jan-06 15:04"),
			CalculateCancellationAmount(commissionProvider, price, 0)))
	}

	return cxlPolicy.String(), cancellableDeadline
}

func CalculateCancellationAmount(commissionProvider models.ICommissionProvider, amount, mandatoryFee float32) float32 {
	// return amount
	if amount > 0 {
		return commissionProvider.CalculateSellRate(amount + mandatoryFee)
	} else {
		return 0
	}
}

func GetFreeCancelDate(cancelPolicy []*CancellationInfo) string {
	if cancelPolicy == nil {
		return ""
	}

	message := ""
	for _, cancelInfo := range cancelPolicy {
		if cancelInfo.Fee == 0 {
			until, _ := time.Parse("2006-01-02 15:04:05", cancelInfo.Until)
			message = fmt.Sprintf("FREE Cancellation until %s", until.Format("02-Jan-06 15:04"))
			break
		}
	}

	return message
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
func GenerateBookingResID() string {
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
