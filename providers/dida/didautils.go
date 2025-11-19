package dida

import (
	"bytes"
	"fmt"
	"roomres/utils"
	"strconv"
	"sync"
	"time"

	. "github.com/ahmetb/go-linq"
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

func GetBedTypeName(value int) string {
	switch value {
	case 1:
		return "1 Single"
	case 2:
		return "1 Double"
	case 3:
		return "1 Twin"
	case 4:
		return "3 Single"
	case 5:
		return "1 Double 1 Single"
	case 6:
		return "2 Double"
	case 7:
		return "1 Double 1 Twin"
	case 8:
		return "2 Twin"
	case 9:
		return "1 Double or 1 Twin"
	case 10:
		return "1 Double 1 Sofa"
	case 11:
		return "1 Single 1 Sofa"
	case 14:
		return "2 Single 1 Sofa"
	case 15:
		return "3 Single 1 Sofa"
	case 16:
		return "4 Single 1 Sofa"
	case 17:
		return "2 Double 1 Sofa"
	case 18:
		return "1 Double 2 Sofa"
	case 21:
		return "1 Double 1 Single 1 Sofa"
	case 22:
		return "1 Double 2 Single 1 Sofa"
	case 23:
		return "1 Double 2 Single 1 Double-Sofa"
	case 24:
		return "1 Sofa"
	case 25:
		return "1 Sofa 1 Bunk"
	case 26:
		return "1 Double 2 Bunk"
	case 27:
		return "1 Double 1 Single 1 Bunk"
	case 28:
		return "1 Double 1 Bunk"
	case 31:
		return "1 Bunk"
	case 32:
		return "2 Bunk"
	case 35:
		return "3 Bunk"
	case 36:
		return "4 Bunk"
	case 37:
		return "2 Double 1 Bunk"
	case 38:
		return "2 Single 1 Bunk"
	case 39:
		return "2 Single 2 Bunk"
	case 40:
		return "1 Single 1 Bunk"
	case 41:
		return "3 Single 1 Bunk"
	case 42:
		return "1 Double 2 Single 1 Bunk"
	case 43:
		return "1 Double 4 Bunk"
	case 44:
		return "2 Double 1 Single"
	case 45:
		return "2 Double 2 Single"
	case 46:
		return "1 Double 3 Single"
	case 47:
		return "1 Double 4 Single"
	case 48:
		return "3 Double"
	case 49:
		return "4 Double"
	case 52:
		return "2 Single"
	case 53:
		return "4 Single"
	case 54:
		return "Semi-Double"
	case 55:
		return "TATAMI"
	case 57:
		return "2 TATAMI"
	case 58:
		return "3 TATAMI"
	case 59:
		return "4 TATAMI"
	case 60:
		return "10 TATAMI"
	case 61:
		return "4 Double 2 Single"
	case 62:
		return "1 Double 1 Ondol"
	case 63:
		return "2 Single 1 Ondol"
	case 64:
		return "2 Sofa"
	case 65:
		return "1 Semi Double 1 Single"
	case 67:
		return "3 double 1 twin"
	case 68:
		return "2 Bunk 1 Single 3 Futon"
	case 69:
		return "2 Futon 2 Single"
	case 70:
		return "2 Semi Double 1 Single"
	case 71:
		return "1 King 1 Queen 1 Twin"
	case 72:
		return "6 Single"
	case 73:
		return "1 King"
	case 74:
		return "1 Queen"
	case 75:
		return "1 King 1 Twin"
	case 76:
		return "7 Single"
	case 77:
		return "10 Single"
	case 78:
		return "6 Bunk"
	case 79:
		return "8 Bunk"
	case 80:
		return "5 Single"
	case 81:
		return "3 Double 5 Single"
	case 82:
		return "1 King 1 Sofa"
	case 83:
		return "2 King 1 Sofa"
	case 84:
		return "2 Double 6 Single"
	case 85:
		return "1 King 4 Queen"
	case 86:
		return "2 Queen"
	case 87:
		return "1 Double 6 Single"
	case 88:
		return "2 King"
	case 89:
		return "1 King 4 Single"
	case 90:
		return "2 King 1 Twin"
	case 91:
		return "1 King or 1 Bunk Bed"
	case 92:
		return "1 Dormitory"
	case 93:
		return "2 Double 1 Twin 2 Bunk"
	case 94:
		return "7 Bunk"
	case 95:
		return "6 Queen"
	case 96:
		return "2 King 2 Bunk"
	case 97:
		return "5 Double"
	case 98:
		return "6 Double"
	case 99:
		return "7 Double"
	case 103:
		return "2 Double 1 Twin 1 Single"
	default:
		return ""
	}
}

func GetMealTypeName(value int) string {
	switch value {
	case 1:
		return "Room Only"
	case 2:
		return "Bed and Breakfast"
	case 3:
		return "Half Board"
	case 4:
		return "Full Board"
	case 5:
		return "All Inclusive"
	case 6:
		return "Dinner"
	case 7:
		return "Breakfast and Dinner"
	case 8:
		return "Breakfast And Lunch"
	case 9:
		return "Lunch"
	case 10:
		return "Lunch And Dinner"
	default:
		return ""
	}
}

func GenerateCancellationDeadline(cancelPolicies []*CancellationPolicy) string {

	var deadline string

	From(cancelPolicies).OrderBy(func(t interface{}) interface{} {
		return t.(*CancellationPolicy).FromDate
	}).ToSlice(&cancelPolicies)

	for _, cancelPolicy := range cancelPolicies {

		amount := cancelPolicy.Amount

		if amount > 0.0 {
			fd, _ := time.Parse(time.RFC3339, cancelPolicy.FromDate)
			fd = fd.AddDate(0, 0, -2)
			if fd.Before(time.Now()) {
				deadline = ""
			} else {
				deadline = fd.Format(utils.LayoutYYYYMMDD)
			}

			break
		}

	}

	return deadline
}

func GetFreeCancelDate(cancelPolicies []*CancellationPolicy) string {
	message := ""
	From(cancelPolicies).OrderBy(func(t interface{}) interface{} {
		return t.(*CancellationPolicy).FromDate
	}).ToSlice(&cancelPolicies)

	if cancelPolicies != nil {
		freeCondition := cancelPolicies[0]
		//fd, _ := time.Parse("2006-01-02T15:04:05-07:00", freeCondition.From)
		fd, _ := time.Parse(time.RFC3339, freeCondition.FromDate)
		fd = fd.AddDate(0, 0, -2)
		lastDate := fd.Format(utils.LayoutDD_Month_YYYY)

		if freeCondition != nil {
			message = fmt.Sprintf("FREE Cancellation until %s", lastDate)
		}
	}

	return message
}

func GetDidaStatus(value int) string {
	switch value {
	case 0:
		return "PreBook"
	case 2:
		return "Confirmed"
	case 3:
		return "Canceled"
	case 4:
		return "Failed"
	case 5:
		return "Pending"
	case 6:
		return "OnRequest"
	default:
		return ""
	}
}

func (m *DidaClient) GenerateCancellationPolicyShort(cancelPolicies []*CancellationPolicy) string {
	var cxlPolicy bytes.Buffer
	From(cancelPolicies).OrderBy(func(t interface{}) interface{} {
		return t.(*CancellationPolicy).FromDate
	}).ToSlice(&cancelPolicies)
	lastDate := ""

	if len(cancelPolicies) == 0 {
		cxlPolicy.WriteString("")
	}
	for i, cancelPolicy := range cancelPolicies {

		if cxlPolicy.Len() != 0 {

			cxlPolicy.WriteString("<br />")
		}

		cxlPolicy.WriteString("If you cancel this booking ")

		sellAmount := m.CommissionProvider.CalculateSellRate(cancelPolicy.Amount)

		if lastDate == "" {
			fd, _ := time.Parse(time.RFC3339, cancelPolicy.FromDate)
			td := fd.AddDate(0, 0, -2)
			lastDate = fd.Format("02/01/2006")
			cxlPolicy.WriteString("from now ")
			cxlPolicy.WriteString(fmt.Sprintf(" until %s, cancellation charge=$%.2f.",
				td.Format(utils.LayoutDD_Month_YYYY),
				0.0))
		} else {
			fd, _ := time.Parse("02/01/2006", lastDate)
			fd2, _ := time.Parse(time.RFC3339, cancelPolicy.FromDate)
			td := fd2.AddDate(0, 0, -2)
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
			fd, _ := time.Parse(time.RFC3339, cancelPolicy.FromDate)
			td := fd.AddDate(0, 0, -1)
			cxlPolicy.WriteString(fmt.Sprintf("from %s onwards, cancellation charge $%.2f.",
				td.Format(utils.LayoutDD_Month_YYYY),
				sellAmount))
		}
	}

	return cxlPolicy.String()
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
