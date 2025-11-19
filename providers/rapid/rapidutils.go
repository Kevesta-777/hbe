package rapid

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"roomres/action/crypt"
	"roomres/hbemodels/models"
	rapidmodels "roomres/hbemodels/providers/rapid"
	"roomres/utils"
	"strconv"
	"strings"
	"sync"
	"time"

	. "github.com/ahmetb/go-linq"
)

const (
	JacHotelPrefix   string = "jac_"
	LayoutYYYY_MM_DD string = "2006-01-02"
	LayoutYYYYMMDD   string = "20060102"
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

func CheckDatesExclusionTag(body string) bool {

	return strings.Contains(body, "nonrefundable_date_ranges")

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
func getTotalPriceFromPriceCheckResponse(priceCheckresponse *PriceCheckResponse) string {

	priceArray := []string{}
	for _, value := range priceCheckresponse.OccupancyPricing {
		// priceArray = append(priceArray, value.Totals.Inclusive.RequestCurrency.Value)
		priceArray = append(priceArray, value.Totals.Inclusive.BillableCurrency.Value)
	}
	fmt.Printf("totalPRice==", priceArray[0])
	return priceArray[0]
}

func PopulatePayment(payment *rapidmodels.Payment, creditCardInfo *models.CreditCardInfo) {
	payment.Type = "customer_card"
	payment.CardType = creditCardInfo.CardType
	payment.PaymentNumber = creditCardInfo.Number
	payment.SecurityCode = creditCardInfo.Cvc
	payment.ExpirationMonth = strings.Split(creditCardInfo.ExpiryDate, "/")[0]
	payment.ExpirationYear = "20" + strings.Split(creditCardInfo.ExpiryDate, "/")[1]
}

func GenerateBookingRequestString(hbeBookingRequest *models.BookingRequest, settings *rapidmodels.RapidSettings, cryptAction *crypt.CryptAction) ([]byte, []byte) {

	finalBookingRequest := BookingRequest{}
	finalBookingRequest.AffiliateReferenceId = hbeBookingRequest.InternalRef
	finalBookingRequest.Hold = false
	finalBookingRequest.AffiliateMetadata = "data_point_1:123|data_point2:This is data."
	finalBookingRequest.TaxRegistrationNumber = "12345678910"
	finalBookingRequest.TravellerHandlingInstruction = "Please use the card"
	finalBookingRequest.Email = hbeBookingRequest.Customer.Email

	phone := Phone{}

	phone.CountryCode = "1"
	phone.AreaCode = "487"
	if settings.Payments[0] != nil && settings.Payments[0].BillingContact != nil && settings.Payments[0].BillingContact.Phone != nil {
		phone.CountryCode = settings.Payments[0].BillingContact.Phone.CountryCode
		phone.AreaCode = settings.Payments[0].BillingContact.Phone.AreaCode
	}
	phone.PhoneNumber = hbeBookingRequest.Customer.PhoneNumber
	finalBookingRequest.Phone = &phone

	for index, room := range hbeBookingRequest.Hotel.Rooms {
		fmt.Println("room status=+%v  %d\n", room, index)
		roomBook := RoomBook{}
		roomBook.Title = "Mr"
		if room.Guests[0].Title != "" {
			roomBook.Title = room.Guests[0].Title
		}
		roomBook.GivenName = room.Guests[0].FirstName
		roomBook.FamilyName = room.Guests[0].LastName

		finalBookingRequest.RoomBooks = append(finalBookingRequest.RoomBooks, &roomBook)
	}

	/*
		payment := Payment{}
		payment.Type = "customer_card"
		payment.CardType = "VI"
		payment.PaymentNumber = "4111111111111111"
		payment.SecurityCode = "123"
		payment.ExpirationMonth = "08"
		payment.ExpirationYear = "2025"

		if settings.Payments[0] != nil {
			payment.Type = settings.Payments[0].Type
			payment.CardType = settings.Payments[0].CardType
			payment.PaymentNumber = settings.Payments[0].PaymentNumber
			payment.SecurityCode = settings.Payments[0].SecurityCode
			payment.ExpirationMonth = settings.Payments[0].ExpirationMonth
			payment.ExpirationYear = settings.Payments[0].ExpirationYear
		}

		billingContact := BillingContact{}
		billingContact.GivenName = "John"
		billingContact.FamilyName = "Smith"
		billingContact.Email = "bookings@room-res.com"
		if settings.Payments[0] != nil && settings.Payments[0].BillingContact != nil {
			billingContact.GivenName = settings.Payments[0].BillingContact.GivenName
			billingContact.FamilyName = settings.Payments[0].BillingContact.FamilyName
			billingContact.Email = settings.Payments[0].BillingContact.Email
		}

		if hbeBookingRequest.Customer.Email != "" {
			billingContact.Email = hbeBookingRequest.Customer.Email
		}

		phone2 := Phone{}
		phone2.CountryCode = "1"
		phone2.AreaCode = "487"
		phone2.PhoneNumber = "5550077"

		if settings.Payments[0] != nil && settings.Payments[0].BillingContact != nil && settings.Payments[0].BillingContact.Phone != nil {
			phone2.CountryCode = settings.Payments[0].BillingContact.Phone.CountryCode
			phone2.AreaCode = settings.Payments[0].BillingContact.Phone.AreaCode
			phone2.PhoneNumber = settings.Payments[0].BillingContact.Phone.PhoneNumber
		}

		address := Address{}
		address.Line1 = "555 1st St"
		address.Line2 = "10th Floor"
		address.Line3 = "Unit 12"
		address.City = "Seattle"
		address.StateProvinceCode = "WA"
		address.PostalCode = "98121"
		address.CountryCode = "US"

		if settings.Payments[0] != nil && settings.Payments[0].BillingContact != nil && settings.Payments[0].BillingContact.Address != nil {
			address.Line1 = settings.Payments[0].BillingContact.Address.Line1
			address.Line2 = settings.Payments[0].BillingContact.Address.Line2
			address.Line3 = settings.Payments[0].BillingContact.Address.Line3
			address.City = settings.Payments[0].BillingContact.Address.City
			address.StateProvinceCode = settings.Payments[0].BillingContact.Address.StateProvinceCode
			address.PostalCode = settings.Payments[0].BillingContact.Address.PostalCode
			address.CountryCode = settings.Payments[0].BillingContact.Address.CountryCode
		}

		billingContact.Phone = &phone2
		billingContact.Address = &address
		payment.BillingContact = &billingContact
	*/

	payment := rapidmodels.Payment{}
	paymentLog := rapidmodels.Payment{}

	if settings.ProviderId == 23 {

		PopulatePayment(&paymentLog, hbeBookingRequest.CreditCardInfo)

		creditCardInfo, _ := cryptAction.DecryptCreditCardInfo(hbeBookingRequest.CreditCardInfo)

		PopulatePayment(&payment, creditCardInfo)

		creditCardInfo = nil

	} else {
		paymentLog.Type = "affiliate_collect"
	}

	billingContact := rapidmodels.BillingContact{}
	if settings.Payments[0] != nil && settings.Payments[0].BillingContact != nil {
		billingContact.GivenName = settings.Payments[0].BillingContact.GivenName
		billingContact.FamilyName = settings.Payments[0].BillingContact.FamilyName
		billingContact.Email = settings.Payments[0].BillingContact.Email
	}

	if hbeBookingRequest.Customer.Email != "" {
		billingContact.Email = hbeBookingRequest.Customer.Email
	}

	phone2 := rapidmodels.Phone{}

	if settings.Payments[0] != nil && settings.Payments[0].BillingContact != nil && settings.Payments[0].BillingContact.Phone != nil {
		phone2.CountryCode = settings.Payments[0].BillingContact.Phone.CountryCode
		phone2.AreaCode = settings.Payments[0].BillingContact.Phone.AreaCode
		phone2.PhoneNumber = settings.Payments[0].BillingContact.Phone.PhoneNumber
	}

	address := rapidmodels.Address{}

	if settings.Payments[0] != nil && settings.Payments[0].BillingContact != nil && settings.Payments[0].BillingContact.Address != nil {
		address.Line1 = settings.Payments[0].BillingContact.Address.Line1
		address.City = settings.Payments[0].BillingContact.Address.City
		address.StateProvinceCode = settings.Payments[0].BillingContact.Address.StateProvinceCode
		address.PostalCode = settings.Payments[0].BillingContact.Address.PostalCode
		address.CountryCode = settings.Payments[0].BillingContact.Address.CountryCode
	}

	billingContact.Phone = &phone2
	billingContact.Address = &address

	payment.BillingContact = &billingContact
	paymentLog.BillingContact = &billingContact

	finalBookingRequest.Payments = append(finalBookingRequest.Payments, &paymentLog)

	portingResLog, _ := json.Marshal(finalBookingRequest)

	var portingRes []byte

	if settings.ProviderId == HotelCollectProviderId {

		finalBookingRequest.Payments = finalBookingRequest.Payments[:0]
		finalBookingRequest.Payments = append(finalBookingRequest.Payments, &payment)

		portingRes, _ = json.Marshal(finalBookingRequest)
	} else {
		portingRes = portingResLog
	}

	return portingRes, portingResLog
}

func (m *RapidClient) GenerateCancellationPolicyShort(selectedRate Rate, durationDays int, indexStr string, numberOfRooms int) (bool, string, string, string) {

	nonRefundable := true
	layout := "2006-01-02"
	if len(selectedRate.CancelPenalty) == 0 {
		return nonRefundable, "", "", ""
	}

	startStr := strings.Split(selectedRate.CancelPenalty[0].Start, "T")[0]
	startDate, _ := time.Parse(layout, startStr)
	//endStr := strings.Split(selectedRate.CancelPenalty[0].End, "T")[0]
	//endDate, _ := time.Parse(layout, endStr)

	for _, cancelPenalty := range selectedRate.CancelPenalty {
		tempStr := strings.Split(cancelPenalty.Start, "T")[0]
		tempDate, _ := time.Parse(layout, tempStr)
		if !startDate.Before(tempDate) {
			startDate = tempDate
		}
	}

	freeEndDate := startDate.AddDate(0, 0, -2)

	// taxServiceFee, _ := strconv.ParseFloat(selectedRate.OccupancyPricing[indexStr].Nights[0][0].Value, 32)
	// baseRate, _ := strconv.ParseFloat(selectedRate.OccupancyPricing[indexStr].Nights[0][1].Value, 32)

	rest := ""
	finalFreeCancelStr := ""
	cancellationDeadline := ""

	if time.Now().UTC().Before(startDate) {

		for _, cancelPenalty := range selectedRate.CancelPenalty {

			i_startStr := strings.Split(cancelPenalty.Start, "T")[0]
			i_startDate, _ := time.Parse(layout, i_startStr)
			i_startDate = i_startDate.AddDate(0, 0, -2)

			i_endStr := strings.Split(cancelPenalty.End, "T")[0]
			i_endDate, _ := time.Parse(layout, i_endStr)
			i_endDate = i_endDate.AddDate(0, 0, -2)

			var total float64 = 0
			for _, costItem := range selectedRate.OccupancyPricing[indexStr].Nights[0] {
				cost, _ := strconv.ParseFloat(costItem.Value, 32)
				total += cost
			}

			totalStr := ""
			if cancelPenalty.Nights != "" {
				numOfNights, _ := strconv.Atoi(cancelPenalty.Nights)
				totalStr = fmt.Sprintf("%.2f", total*float64(numOfNights))
			} else if cancelPenalty.Percent != "" {

				s := cancelPenalty.Percent
				sz := len(s)
				if sz > 0 && s[sz-1] == '%' {
					s = s[:sz-1]
				}
				percentDecimal, _ := strconv.Atoi(s)
				temp := ""
				if selectedRate.OccupancyPricing[indexStr].Totals != nil &&
					selectedRate.OccupancyPricing[indexStr].Totals.Inclusive != nil && selectedRate.OccupancyPricing[indexStr].Totals.Inclusive.RequestCurrency != nil {
					temp = selectedRate.OccupancyPricing[indexStr].Totals.Inclusive.RequestCurrency.Value
					totalCost, _ := strconv.ParseFloat(temp, 32)
					percentResult := totalCost * float64(percentDecimal) / 100.0
					totalStr = fmt.Sprintf("%.2f", percentResult)
				}

			} else if cancelPenalty.Amount != "" {
				totalStr = cancelPenalty.Amount
			}

			totalStrAmount, totalStrAmountErr := strconv.ParseFloat(totalStr, 32)

			if totalStrAmountErr == nil {

				sellAmount := m.CommissionProvider.CalculateSellRate(float32(totalStrAmount))
				totalStr = fmt.Sprintf("%.2f", sellAmount)
			}

			rest += "The following cancellation fees apply:<br />FREE Cancellation until " +
				freeEndDate.Format(utils.LayoutDD_Month_YYYY) +
				"<br />"
			if cancelPenalty.Currency == "INR" {
				rest += "₹" + totalStr + cancelPenalty.Currency +
					" from " +
					i_startDate.Format(utils.LayoutDD_Month_YYYY) +
					" until " +
					i_endDate.Format(utils.LayoutDD_Month_YYYY) +
					"<br />" +
					"From " +
					i_endDate.Format(utils.LayoutDD_Month_YYYY) +
					" No show charge is 100% of the booking value." +
					"<br />"
			} else {
				rest += "$" + totalStr + cancelPenalty.Currency +
					" from " +
					i_startDate.Format(utils.LayoutDD_Month_YYYY) +
					" until " +
					i_endDate.Format(utils.LayoutDD_Month_YYYY) +
					"<br />" +
					"From " +
					i_endDate.Format(utils.LayoutDD_Month_YYYY) +
					" No show charge is 100% of the booking value." +
					"<br />"
			}
		}

		if numberOfRooms > 1 {

			restTmp := ""

			for i := 1; i <= numberOfRooms; i++ {

				if i > 1 {
					restTmp += "<br />"
				}

				restTmp += fmt.Sprintf("<b>Room %d :</b><br /> %s", i, rest)
			}

			rest = restTmp
		}

		freeCancelStr := fmt.Sprintf("%s", freeEndDate.Format(utils.LayoutDD_Month_YYYY))
		finalFreeCancelStr = fmt.Sprintf("FREE Cancellation until %s 12:00", freeCancelStr)
		cancellationDeadline = freeEndDate.Format(utils.LayoutYYYYMMDD)
		nonRefundable = false
	}

	return nonRefundable, rest, finalFreeCancelStr, cancellationDeadline
}

func (m *RapidClient) GenerateCancellationDeadline(cancelPenalty []*PenaltyObj) (bool, string) {

	nonRefundable := true
	layout := "2006-01-02"
	if len(cancelPenalty) == 0 {
		return nonRefundable, ""
	}

	startStr := strings.Split(cancelPenalty[0].Start, "T")[0]
	startDate, _ := time.Parse(layout, startStr)

	for _, cancelPenalty := range cancelPenalty {
		tempStr := strings.Split(cancelPenalty.Start, "T")[0]
		tempDate, _ := time.Parse(layout, tempStr)
		if !startDate.Before(tempDate) {
			startDate = tempDate
		}
	}

	freeEndDate := startDate.AddDate(0, 0, -1)

	// taxServiceFee, _ := strconv.ParseFloat(selectedRate.OccupancyPricing[indexStr].Nights[0][0].Value, 32)
	// baseRate, _ := strconv.ParseFloat(selectedRate.OccupancyPricing[indexStr].Nights[0][1].Value, 32)

	cancellationDeadline := ""

	for _, cancelPenalty := range cancelPenalty {

		i_startStr := strings.Split(cancelPenalty.Start, "T")[0]
		i_startDate, _ := time.Parse(layout, i_startStr)
		i_startDate = i_startDate.AddDate(0, 0, -2)

		i_endStr := strings.Split(cancelPenalty.End, "T")[0]
		i_endDate, _ := time.Parse(layout, i_endStr)
		i_endDate = i_endDate.AddDate(0, 0, -2)

		var total float64 = 100.0

		totalStr := ""
		if cancelPenalty.Nights != "" {
			numOfNights, _ := strconv.Atoi(cancelPenalty.Nights)
			totalStr = fmt.Sprintf("%.2f", total*float64(numOfNights))
		} else if cancelPenalty.Percent != "" {

			s := cancelPenalty.Percent
			sz := len(s)
			if sz > 0 && s[sz-1] == '%' {
				s = s[:sz-1]
			}
			percentDecimal, _ := strconv.Atoi(s)
			temp := ""
			totalCost, _ := strconv.ParseFloat(temp, 32)
			percentResult := totalCost * float64(percentDecimal) / 100.0
			totalStr = fmt.Sprintf("%.2f", percentResult)

		} else if cancelPenalty.Amount != "" {
			totalStr = cancelPenalty.Amount
		}

		totalStrAmount, totalStrAmountErr := strconv.ParseFloat(totalStr, 32)

		if totalStrAmountErr == nil {

			sellAmount := m.CommissionProvider.CalculateSellRate(float32(totalStrAmount))
			totalStr = fmt.Sprintf("%.2f", sellAmount)
		}
	}

	cancellationDeadline = freeEndDate.Format(utils.LayoutYYYYMMDD)
	nonRefundable = false

	return nonRefundable, cancellationDeadline
}

func GetStayDuration(checkIn string, checkOut string) int {

	layout := "2006-01-02"
	startDate, _ := time.Parse(layout, checkIn)
	endDate, _ := time.Parse(layout, checkOut)
	days := endDate.Sub(startDate).Hours() / 24
	return int(days)
}
func MakeOccupancyString(hotelSearchRequest *models.HotelSearchRequest) string {

	result := ""
	maxCapacityRoom := models.FindMaxCapacityRoomRequest(hotelSearchRequest.RequestedRooms)

	adults := maxCapacityRoom.Adults
	adultsString := fmt.Sprintf("%d", adults)
	var ageList []string
	for _, ageObj := range maxCapacityRoom.ChildAges {
		ageList = append(ageList, fmt.Sprintf("%d", ageObj.Age))
		fmt.Printf("split ever:%s", fmt.Sprintf("%d", ageObj.Age))
	}
	if len(ageList) > 0 {
		childString := strings.Join(ageList, ",")
		result = "&occupancy=" + adultsString + "-" + childString
	} else {
		result += ("&occupancy=" + adultsString)
	}
	finalResult := strings.Repeat(result, len(hotelSearchRequest.RequestedRooms))

	// return "&occupancy=1"
	return finalResult
}
func IsNonRefundableRoom(roomTypeName string) bool {
	return strings.Index(strings.ToLower(roomTypeName), "non-refundable") >= 0
}

func SortCancellationPolicies(cancelPolicies []*CancellationPolicy) []*CancellationPolicy {

	From(cancelPolicies).OrderByDescending(func(t interface{}) interface{} {
		return func() int {

			if t.(*CancellationPolicy).Deadline == "" {
				return math.MaxInt32
			}

			day, _ := strconv.Atoi(t.(*CancellationPolicy).Deadline)
			return day
		}()
	}).ToSlice(&cancelPolicies)

	return cancelPolicies
}

func GetFreeCancelDate(cancelPolicies []*CancellationPolicy, arrivalDate string) (string, string) {
	if cancelPolicies[0].Deadline == "" {
		return "", ""
	}

	message := ""
	cancellationDeadline := ""

	/*From(cancelPolicies).OrderByDescending(func(t interface{}) interface{} {

		return func() int {

			if t.(*CancellationPolicy).Deadline == "" {
				return math.MaxInt32
			}

			day, _ := strconv.Atoi(t.(*CancellationPolicy).Deadline)
			return day
		}()

	}).ToSlice(&cancelPolicies)*/

	if cancelPolicies != nil && len(cancelPolicies) > 0 {
		checkInDate, _ := time.Parse("2006-01-02", arrivalDate)

		cxlDate := GetCxlDate(ConvertStringToInt(cancelPolicies[0].Deadline), checkInDate)
		freeCancellationDate := GetCalculatedDate(cxlDate)
		cancellationDeadline = cxlDate.Format(utils.LayoutYYYYMMDD)

		message = fmt.Sprintf("FREE Cancellation until %s 12:00", freeCancellationDate)
	}

	return message, cancellationDeadline
}

func GetCxlDate(hours int, baseDate time.Time) time.Time {
	return baseDate.Add((-1) * time.Hour * time.Duration(hours))
}

func GetCalculatedDate(baseDate time.Time) string {
	return baseDate.Format("02/01/2006")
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

func GetRawHotelId(hotelId string) string {
	if strings.Index(hotelId, "_") >= 0 {

		values := strings.Split(hotelId, "_")

		return values[1]
	}

	return hotelId
}
func DownloadFile(filepath string, url string) error {

	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, resp.Body)
	return err
}
func gUnzipData(data []byte) (resData []byte, err error) {
	b := bytes.NewBuffer(data)
	var r io.Reader
	r, err = gzip.NewReader(b)
	if err != nil {
		return
	}
	var resB bytes.Buffer
	_, err = resB.ReadFrom(r)
	if err != nil {
		return
	}
	resData = resB.Bytes()
	return
}

// target must be directory
func ungzip(source, target string) error {
	reader, err := os.Open(source)
	if err != nil {
		return err
	}
	defer reader.Close()

	archive, err := gzip.NewReader(reader)
	if err != nil {
		return err
	}
	defer archive.Close()

	target = filepath.Join(target, archive.Name)
	writer, err := os.Create(target)
	if err != nil {
		return err
	}
	defer writer.Close()

	_, err = io.Copy(writer, archive)
	return err
}

func DecodeRoomRef(value string) *RoomRef {

	var roomRef RoomRef
	error := json.Unmarshal([]byte(value), &roomRef)
	if error != nil {
		return nil
	}

	return &roomRef
}

func PhoneNumberString(phone *Phone) string {

	if phone != nil {
		return fmt.Sprintf("%s-%s-%s", phone.CountryCode, phone.AreaCode, phone.PhoneNumber)
	}

	return ""
}
