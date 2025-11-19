package action

import (
	"encoding/json"
	"fmt"
	"log"
	"roomres/hbemodels"
	"roomres/hbemodels/models"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"time"

	"github.com/xuri/excelize/v2"
)

type DirectSupplierInventoryAction struct {
	Context                        *rrcontext.Context
	HbeClient                      *hbemodels.HbeClient
	DsRoomRepository               repository.IDsRoomRepository
	DsHotelRepository              repository.IDsHotelRepository
	BookingRepository              repository.IBookingRepository
	DsAvailabilityRepository       repository.IDsAvailabilityRepository
	DsSoldRepository               repository.IDsSoldRepository
	DsRateRepository               repository.IDsRateRepository
	HotelProviderContentRepository repository.IHotelProviderContentRepository
	Log                            utils.ILog
}

var inventoryHotelName = "Ramada Resort by Wyndham Po"
var inventoryHotelNameDb = "Ramada Resort by Wyndham Port Douglas"
var inventoryFileName = "/Users/dmitrymarenkin/Downloads/ovc20230626_port_douglas_b.xlsx"

func NewDirectSupplierInventoryAction(context *rrcontext.Context) *DirectSupplierInventoryAction {

	return &DirectSupplierInventoryAction{
		Context:                        context,
		HbeClient:                      hbemodels.NewHbeClientWithDefaults(context),
		DsRoomRepository:               context.RepositoryFactory.CreateDsRoomRepository(),
		DsRateRepository:               context.RepositoryFactory.CreateDsRateRepository(),
		BookingRepository:              context.RepositoryFactory.CreateBookingRepository(),
		DsAvailabilityRepository:       context.RepositoryFactory.CreateDsAvailabilityRepository(),
		DsHotelRepository:              context.RepositoryFactory.CreateDsHotelRepository(),
		DsSoldRepository:               context.RepositoryFactory.CreateDsSoldRepository(),
		HotelProviderContentRepository: context.RepositoryFactory.CreateHotelProviderContentRepository(),
	}
}

func SaveInventoryRoom(roomName string, m *DirectSupplierInventoryAction) {

	room := &repository.DsRoom{
		Id:        0,
		HotelId:   1,
		PartnerId: 1,
		Code:      "",
		Name:      roomName,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	m.DsRoomRepository.Save(room)
}

func SaveInventoryRate(
	existingRecord *repository.DsRate,
	fromDate time.Time,
	toDate time.Time,
	rate float32,
	meal bool,
	flexible bool,
	mealPremiumValue float32,
	flexiblePremiumValue float32,
	roomId int,
	m *DirectSupplierInventoryAction) {

	rateRecordId := 0
	defaultLos := 2

	if existingRecord != nil {
		rateRecordId = existingRecord.Id
		defaultLos = existingRecord.Los
	}

	rateVal := &repository.DsRate{
		Id:              rateRecordId,
		RoomId:          roomId,
		DateFrom:        fromDate,
		DateTo:          toDate,
		Rate:            utils.PriceToInt(rate),
		UpdatedAt:       time.Now(),
		Meal:            meal,
		Flexible:        flexible,
		MealPremium:     utils.PriceToInt(mealPremiumValue),
		FlexiblePremium: utils.PriceToInt(flexiblePremiumValue),
		Los:             defaultLos,
	}

	if rateRecordId == 0 {
		rateVal.CreatedAt = time.Now()
	} else {
		rateVal.CreatedAt = existingRecord.CreatedAt
	}

	m.DsRateRepository.Save(rateVal)
}

func SaveInventoryAvailability(exisistingRecord *repository.DsAvailability, date time.Time, roomId int, allotment int, m *DirectSupplierInventoryAction) {

	availabilityId := 0

	if exisistingRecord != nil {
		availabilityId = exisistingRecord.Id
	}

	availabilityVal := &repository.DsAvailability{
		Id:         availabilityId,
		RoomId:     roomId,
		Allotments: allotment,
		Date:       date,
		UpdatedAt:  time.Now(),
	}
	if availabilityId == 0 {
		availabilityVal.CreatedAt = time.Now()
	} else {
		availabilityVal.CreatedAt = exisistingRecord.CreatedAt
	}
	m.DsAvailabilityRepository.Save(availabilityVal)
}

func SaveInventorySold(soldId int, date time.Time, roomId int, soldValue int, m *DirectSupplierInventoryAction) {

	soldVal := &repository.DsSold{
		Id:         soldId,
		RoomId:     roomId,
		Allotments: soldValue,
		Date:       date,
		// UpdatedAt:  time.Now(),
	}
	if soldId == 0 {
		soldVal.CreatedAt = time.Now()
	}
	m.DsSoldRepository.Save(soldVal)
}

func UpdateByRoomForInventory(hotelId int, roomName string, position int32, m *DirectSupplierInventoryAction, f *excelize.File) {
	room := m.DsRoomRepository.GetByHotelAndName(hotelId, roomName)
	if room.Id != 0 {
		const timeLayout = "2006-01-02"
		i := int32(3)
		for {
			// ----- Get Date ----

			dateColumnName := fmt.Sprintf("A%d", i)
			date, _ := f.GetCellValue(inventoryHotelName, dateColumnName)
			if len(date) == 0 {
				break
			}
			finalDateStr := date
			time, _ := time.Parse(timeLayout, finalDateStr)
			fmt.Println(time)

			// ------- Get Net Rate ----
			rateColumnName := fmt.Sprintf("E%d", i)
			if position > 0 {
				rateColumnName = fmt.Sprintf("%s%d", IntToLetters(1+9*position+4), i)
				// fmt.Println("1+9*i+4--->", 1+9*i+4)
				// fmt.Println("IntToLetters(1+9*i+4)--->", IntToLetters(1+9*i+4))
				// fmt.Println("rateColumnName---->>>", rateColumnName)
			}
			rateStr, _ := f.GetCellValue(inventoryHotelName, rateColumnName)
			finalRateStr := rateStr
			rateValue := utils.ConvertStringToFloat32(finalRateStr)

			// ------- GET SOLD
			soldColumnName := fmt.Sprintf("C%d", i)
			if position > 0 {
				// soldColumnName = fmt.Sprintf("L%d", i)
				soldColumnName = fmt.Sprintf("%s%d", IntToLetters(1+9*position+2), i)
			}
			soldStr, _ := f.GetCellValue(inventoryHotelName, soldColumnName)
			finalSoldStr := soldStr
			soldValue := utils.ConvertStringToInt(finalSoldStr)
			// ----- Get Meal -----

			mealColumnName := fmt.Sprintf("F%d", i)
			if position > 0 {
				// mealColumnName = fmt.Sprintf("O%d", i)
				mealColumnName = fmt.Sprintf("%s%d", IntToLetters(1+9*position+5), i)
			}
			mealStr, _ := f.GetCellValue(inventoryHotelName, mealColumnName)
			meal := true
			if mealStr == "N" {
				meal = false
			}

			// ----- GET Flexible ----

			flexibleColumnName := fmt.Sprintf("G%d", i)
			if position > 0 {
				// flexibleColumnName = fmt.Sprintf("P%d", i)
				flexibleColumnName = fmt.Sprintf("%s%d", IntToLetters(1+9*position+6), i)
			}
			flexibleStr, _ := f.GetCellValue(inventoryHotelName, flexibleColumnName)
			flexible := true
			if flexibleStr == "N" {
				flexible = false
			}

			// ------ GET meal premium ---

			mealPremiumColumnName := fmt.Sprintf("H%d", i)
			if position > 0 {
				// mealPremiumColumnName = fmt.Sprintf("Q%d", i)
				mealPremiumColumnName = fmt.Sprintf("%s%d", IntToLetters(1+9*position+7), i)
			}
			mealPremiumStr, _ := f.GetCellValue(inventoryHotelName, mealPremiumColumnName)
			mealPremiumValue := float32(0.0)
			if mealPremiumStr != "N/A" {
				mealPremiumValue = utils.ConvertStringToFloat32(mealPremiumStr)
			}

			// ------- GET flexible premium ---

			flexiblePremiumColumnName := fmt.Sprintf("I%d", i)
			if position > 0 {
				// flexiblePremiumColumnName = fmt.Sprintf("R%d", i)
				flexiblePremiumColumnName = fmt.Sprintf("%s%d", IntToLetters(1+9*position+8), i)

			}
			flexiblePremiumStr, _ := f.GetCellValue(inventoryHotelName, flexiblePremiumColumnName)
			flexiblePremiumValue := float32(0.0)
			if flexiblePremiumStr != "N/A" {
				flexiblePremiumValue = utils.ConvertStringToFloat32(flexiblePremiumStr)
			}

			// ------- GET allotments ---

			allotmentsColumnName := fmt.Sprintf("D%d", i)
			if position > 0 {
				// allotmentsColumnName = fmt.Sprintf("M%d", i)
				allotmentsColumnName = fmt.Sprintf("%s%d", IntToLetters(1+9*position+3), i)
			}
			allotmentsStr, _ := f.GetCellValue(inventoryHotelName, allotmentsColumnName)
			allotmentsValue := utils.ConvertStringToInt(allotmentsStr)
			existingRateRecord := m.DsRateRepository.GetByDateAndRoomId(time, room.Id)
			existingAvailabilityRecord := m.DsAvailabilityRepository.GetByDateAndRoomId(time, room.Id)
			existingSoldRecord := m.DsSoldRepository.GetByDateAndRoomId(time, room.Id)
			fmt.Println("existingSoldRecord.id--", existingSoldRecord.Id)
			// Save Rate
			fmt.Println("Updating RateRecord:",
				existingRateRecord.Id,
				room.Id,
				time,
				rateValue,
				meal,
				flexible,
				mealPremiumValue,
				flexiblePremiumValue)
			SaveInventoryRate(
				existingRateRecord,
				time,
				time,
				rateValue,
				meal,
				flexible,
				mealPremiumValue,
				flexiblePremiumValue,
				room.Id,
				m)
			// Save Availability
			fmt.Println("Updating Availability Record:",
				existingAvailabilityRecord.Id,
				room.Id,
				existingAvailabilityRecord.Date,
				existingAvailabilityRecord.Allotments)
			SaveInventoryAvailability(existingAvailabilityRecord, time, room.Id, allotmentsValue, m)
			SaveInventorySold(existingSoldRecord.Id, time, room.Id, soldValue, m)
			i++
		}
	}
}

func (m *DirectSupplierInventoryAction) LoadInventoryExcel() {

	HOTEL_ID := m.DsHotelRepository.GetByName(inventoryHotelNameDb).Id
	//f, err := excelize.OpenFile("/Users/dmitrymarenkin/Downloads/ovc20221121.xlsx")
	f, err := excelize.OpenFile(inventoryFileName)

	if err != nil {
		log.Fatal(err)
	}
	firstRoomName, _ := f.GetCellValue(inventoryHotelName, "A1")

	fmt.Println(firstRoomName)

	UpdateByRoomForInventory(HOTEL_ID, firstRoomName, 0, m, f)
	i := int32(1)

	for {
		roomName, _ := f.GetCellValue(inventoryHotelName, fmt.Sprintf("%s1", IntToLetters(1+9*i+1)))
		if len(roomName) == 0 {
			break
		}
		UpdateByRoomForInventory(HOTEL_ID, roomName, i, m, f)
		i++
	}

}

func (m *DirectSupplierInventoryAction) BatchUpdate(request *model.DsAvailabilityBatchUpdateRequest) error {

	selectedRows := request.SelectedRows

	var roomMinStay int

	if len(selectedRows) > 0 {

		var dsRoom = m.DsRoomRepository.Get(selectedRows[0].Id)

		if dsRoom != nil {
			roomMinStay = dsRoom.MinStay
		}
	}

	for _, row := range selectedRows {
		availabiliity := m.DsAvailabilityRepository.Get(row.AvailabilityId)
		if request.AllocationSelected {
			availabiliity.Allotments = request.Allocation
			availabiliity.Date = row.DateFrom
			availabiliity.RoomId = row.Id
			m.DsAvailabilityRepository.Save(availabiliity)
		}
		rate := m.DsRateRepository.Get(row.RateId)
		if request.MealSelected {
			rate.Meal = request.Meal
		}
		if request.FlexibleSelected {
			rate.Flexible = request.Flexible
		}
		if request.FlexiblePremiumSelected {
			rate.MealPremium = utils.PriceToInt(request.MealPremium)
		}
		if request.FlexiblePremiumSelected {
			rate.FlexiblePremium = utils.PriceToInt(request.FlexiblePremium)
		}
		if request.RateSelected {
			rate.Rate = utils.PriceToInt(request.Rate)
		}
		rate.DateFrom = row.DateFrom
		rate.DateTo = row.DateFrom
		rate.RoomId = row.Id
		rate.Los = roomMinStay
		m.DsRateRepository.Save(rate)
	}
	return nil
}
func (m *DirectSupplierInventoryAction) GetRooms(hotelId int) ([]*model.DsRoomView, error) {

	roomsRawData := m.DsRoomRepository.ListByHotelId(hotelId)
	rooms := []*model.DsRoomView{}

	for _, rawRoom := range roomsRawData {
		rawRoomDb, _ := model.NewDsRoomDetailDb(rawRoom)

		resRoom := &model.DsRoomView{
			Id:                            rawRoom.Id,
			PartnerId:                     rawRoom.PartnerId,
			HotelId:                       rawRoom.HotelId,
			Code:                          rawRoom.Code,
			Name:                          rawRoom.Name,
			MaxOccupancy:                  rawRoom.MaxOccupancy,
			MaxChildren:                   rawRoom.MaxChildren,
			MaxAdults:                     rawRoom.MaxAdults,
			CancellationDeadlineThreshold: rawRoom.CancellationDeadlineThreshold,
			MealName:                      rawRoom.MealName,
			ChildAgePolicy:                rawRoom.ChildAgePolicy,
			RoomDetails:                   rawRoomDb.DsRoomDetail,
			MinStay:                       rawRoom.MinStay,
			LongStayDiscount:              rawRoom.LongStayDiscount,
			RoomNote:                      rawRoom.RoomNote,
		}
		rooms = append(rooms, resRoom)
	}
	return rooms, nil
}

func (m *DirectSupplierInventoryAction) UpdateHcn(request *model.UpdatHcnRequest) error {
	booking := m.BookingRepository.Get(request.BookingId)
	booking.Hcn = request.Hcn
	m.BookingRepository.Save(booking)
	return nil
}
func (m *DirectSupplierInventoryAction) GetBookings() ([]*model.DsBookingView, error) {

	bookingsRawData := m.BookingRepository.ListDsBookingsNoHcn(models.DirectSupplier)
	bookings := []*model.DsBookingView{}
	for _, rawBooking := range bookingsRawData {
		resBooking := &model.DsBookingView{
			Id:       rawBooking.BookingId,
			CheckIn:  rawBooking.CheckIn,
			CheckOut: rawBooking.CheckOut,
		}
		type DsBookingDetail struct {
			FirstName string `json:"firstname"`
			LastName  string `json:"lastname"`
			HotelName string `json:"hotelName"`
		}
		bookingDetails := rawBooking.Details
		var dsBookingDetail *DsBookingDetail
		_ = json.Unmarshal([]byte(bookingDetails), &dsBookingDetail)
		resBooking.HotelName = dsBookingDetail.HotelName
		resBooking.GuestName = dsBookingDetail.FirstName + " " + dsBookingDetail.LastName
		bookings = append(bookings, resBooking)
	}
	return bookings, nil
}

func (m *DirectSupplierInventoryAction) SearchHotels(searchWord string) ([]*model.DsHotelView, error) {

	hotelsRawData := m.DsHotelRepository.Search(searchWord)
	hotels := []*model.DsHotelView{}
	for _, rawHotel := range hotelsRawData {
		resHotel := &model.DsHotelView{
			Id:   rawHotel.Id,
			Name: rawHotel.Name,
		}
		hotels = append(hotels, resHotel)
	}
	return hotels, nil
}
func (m *DirectSupplierInventoryAction) GetHotel(id int) (*model.DsHotelView, error) {

	hotelRawData := m.DsHotelRepository.Get(id)
	hotel := &model.DsHotelView{
		Id:   hotelRawData.Id,
		Name: hotelRawData.Name,
	}
	return hotel, nil
}

func (m *DirectSupplierInventoryAction) GetRoomDetail(roomRequest *model.DsRoomDetailRequest) ([]*model.DsRoomRateItem, error) {

	roomDetailItems := []*model.DsRoomRateItem{}
	rawData := m.DsRoomRepository.GetRoomDetailsByMonth(roomRequest.RoomId, roomRequest.SelectedYear, roomRequest.SelectedMonth)

	for _, rawItem := range rawData {
		roomDetailItem := &model.DsRoomRateItem{
			Id:              roomRequest.RoomId,
			Available:       rawItem.Available,
			Date:            rawItem.Date,
			Meal:            rawItem.Meal,
			Flexible:        rawItem.Flexible,
			FlexiblePremium: utils.PriceToFloat(rawItem.FlexiblePremium),
			MealPremium:     utils.PriceToFloat(rawItem.MealPremium),
			Rate:            utils.PriceToFloat(rawItem.Rate),
			RateId:          rawItem.RateId,
			AvailabilityId:  rawItem.AvailabilityId,
			Allocation:      rawItem.Allotments,
			Sold:            rawItem.Sold,
		}
		roomDetailItems = append(roomDetailItems, roomDetailItem)
	}

	return roomDetailItems, nil
}

func (m *DirectSupplierInventoryAction) PrintRoomsPerHotel(hotelId int, reportFile *excelize.File) {
	// m.GetHotel(hotelId)

	hotel, _ := m.GetHotel(hotelId)
	hotelName := hotel.Name
	reportFile.NewSheet(hotelName)
	rooms := m.DsRoomRepository.ListByHotelId(hotelId)
	for roomIndex, room := range rooms {
		m.ExportRoom(hotelName, roomIndex, room, reportFile)
	}

}
func IntToLetters(number int32) (letters string) {
	number--
	if firstLetter := number / 26; firstLetter > 0 {
		letters += IntToLetters(firstLetter)
		letters += string('A' + number%26)
	} else {
		letters += string('A' + number)
	}

	return
}
func (m *DirectSupplierInventoryAction) ExportRoom(hotelName string, roomIndex int, room *repository.DsRoom, reportFile *excelize.File) {

	firstRoom := room
	rawData := m.DsRoomRepository.GetAllRoomDetails(firstRoom.Id)

	// ROOM-1
	if roomIndex == 0 {
		reportFile.MergeCell(hotelName, "A1", "I1")
	} else {
		reportFile.MergeCell(hotelName, fmt.Sprintf("%s1", IntToLetters(int32(roomIndex)*9+2)), fmt.Sprintf("%s1", IntToLetters(int32(roomIndex)*9+10)))
	}

	centerStyle, _ := reportFile.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			WrapText:   true,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#dde1e7"},
			Pattern: 1,
		},
	})
	contentCenterStyle, _ := reportFile.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			WrapText:   true,
		},
	})

	if roomIndex == 0 {
		reportFile.SetCellStyle(hotelName, "A1", "A1", centerStyle)
		reportFile.SetCellValue(hotelName, "A1", firstRoom.Name)
		reportFile.SetCellValue(hotelName, "A2", "Date")
	} else {
		reportFile.SetCellStyle(hotelName, fmt.Sprintf("%s1", IntToLetters(int32(roomIndex)*9+2)), fmt.Sprintf("%s1", IntToLetters(int32(roomIndex)*9+2)), centerStyle)
		reportFile.SetCellValue(hotelName, fmt.Sprintf("%s1", IntToLetters(int32(roomIndex)*9+2)), firstRoom.Name)
	}

	reportFile.SetCellValue(hotelName, fmt.Sprintf("%s2", IntToLetters(int32(roomIndex)*9+2)), "Allocation")
	reportFile.SetCellValue(hotelName, fmt.Sprintf("%s2", IntToLetters(int32(roomIndex)*9+3)), "Sold")
	reportFile.SetCellValue(hotelName, fmt.Sprintf("%s2", IntToLetters(int32(roomIndex)*9+4)), "Available")
	reportFile.SetCellValue(hotelName, fmt.Sprintf("%s2", IntToLetters(int32(roomIndex)*9+5)), "Room-Res Cost")
	reportFile.SetCellValue(hotelName, fmt.Sprintf("%s2", IntToLetters(int32(roomIndex)*9+6)), "Meal Inclusion Available Y/N")
	reportFile.SetCellValue(hotelName, fmt.Sprintf("%s2", IntToLetters(int32(roomIndex)*9+7)), "Flexible Cancellation Available Y/N")
	reportFile.SetCellValue(hotelName, fmt.Sprintf("%s2", IntToLetters(int32(roomIndex)*9+8)), "Meal Premium")
	reportFile.SetCellValue(hotelName, fmt.Sprintf("%s2", IntToLetters(int32(roomIndex)*9+9)), "Flexible Premium")

	for rowIndex, row := range rawData {
		if roomIndex == 0 {
			reportFile.SetCellValue(hotelName, fmt.Sprintf("A%d", rowIndex+3), row.Date.Format("2006-01-02"))
		}
		reportFile.SetCellValue(hotelName, fmt.Sprintf("%s%d", IntToLetters(int32(roomIndex)*9+2), rowIndex+3), row.Allotments)
		reportFile.SetCellValue(hotelName, fmt.Sprintf("%s%d", IntToLetters(int32(roomIndex)*9+3), rowIndex+3), row.Sold)
		reportFile.SetCellValue(hotelName, fmt.Sprintf("%s%d", IntToLetters(int32(roomIndex)*9+4), rowIndex+3), row.Available)
		reportFile.SetCellValue(hotelName, fmt.Sprintf("%s%d", IntToLetters(int32(roomIndex)*9+5), rowIndex+3), row.Rate)

		colNameOfMeal := fmt.Sprintf("%s%d", IntToLetters(int32(roomIndex)*9+6), rowIndex+3)
		colNameOfFlexible := fmt.Sprintf("%s%d", IntToLetters(int32(roomIndex)*9+7), rowIndex+3)
		reportFile.SetCellStyle(hotelName, colNameOfMeal, colNameOfMeal, contentCenterStyle)
		reportFile.SetCellStyle(hotelName, colNameOfFlexible, colNameOfFlexible, contentCenterStyle)
		if row.Meal {
			reportFile.SetCellValue(hotelName, colNameOfMeal, "Y")
		} else {
			reportFile.SetCellValue(hotelName, colNameOfMeal, "N")
		}
		if row.Flexible {
			reportFile.SetCellValue(hotelName, colNameOfFlexible, "Y")
		} else {
			reportFile.SetCellValue(hotelName, colNameOfFlexible, "N")
		}

		reportFile.SetCellValue(hotelName, fmt.Sprintf("%s%d", IntToLetters(int32(roomIndex)*9+8), rowIndex+3), row.MealPremium)
		reportFile.SetCellValue(hotelName, fmt.Sprintf("%s%d", IntToLetters(int32(roomIndex)*9+9), rowIndex+3), row.FlexiblePremium)
	}
}

func (m *DirectSupplierInventoryAction) ExportDsExcel(roomRequest *model.DsRoomDetailRequest) ([]byte, error) {

	reportFile := excelize.NewFile()

	// ListAll
	hotels := m.DsHotelRepository.ListAll()

	for _, hotel := range hotels {
		m.PrintRoomsPerHotel(hotel.Id, reportFile)
	}
	reportFile.DeleteSheet("Sheet1")
	buffer, _ := reportFile.WriteToBuffer()
	return buffer.Bytes(), nil
}

func (m *DirectSupplierInventoryAction) ExportConfirmedBookings(roomRequest *model.DsRoomDetailRequest) ([]byte, error) {

	reportFile := excelize.NewFile()

	bookingsRawData := m.BookingRepository.ListDsBookingsForExcel()

	reportFile.SetCellValue("Sheet1", "A1", "Hotel Name")
	reportFile.SetCellValue("Sheet1", "B1", "Hotel Confirmation Number")
	reportFile.SetCellValue("Sheet1", "C1", "Check In")
	reportFile.SetCellValue("Sheet1", "D1", "Check Out")
	reportFile.SetCellValue("Sheet1", "E1", "Booking ID")
	reportFile.SetCellValue("Sheet1", "F1", "Booking Status")
	reportFile.SetCellValue("Sheet1", "G1", "Customer Name")
	reportFile.SetCellValue("Sheet1", "H1", "Suppy Cost")
	reportFile.SetCellValue("Sheet1", "I1", "Booking Date")
	reportFile.SetCellValue("Sheet1", "J1", "Is it Flexible Rate")
	reportFile.SetCellValue("Sheet1", "K1", "Is OVC the agency")
	reportFile.SetCellValue("Sheet1", "L1", "Did OVC pay")

	for index, booking := range bookingsRawData {
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("A%d", index+2), booking.HotelName)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("B%d", index+2), booking.Hcn)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("C%d", index+2), booking.CheckIn.Format("02-Jan-2006"))
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("D%d", index+2), booking.CheckOut.Format("02-Jan-2006"))
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("E%d", index+2), booking.BookingId)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("F%d", index+2), booking.StatusName)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("G%d", index+2), booking.CustomerName)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("H%d", index+2), booking.ProviderTotal)
		reportFile.SetCellValue("Sheet1", fmt.Sprintf("I%d", index+2), booking.PaidAt.Time.Format("02-Jan-2006"))

		if booking.IsFlexible != "" {
			reportFile.SetCellValue("Sheet1", fmt.Sprintf("J%d", index+2), "Y")
		} else {
			reportFile.SetCellValue("Sheet1", fmt.Sprintf("J%d", index+2), "N")
		}

		if booking.AgencyId == 4 {
			reportFile.SetCellValue("Sheet1", fmt.Sprintf("K%d", index+2), "Y")
		} else {
			reportFile.SetCellValue("Sheet1", fmt.Sprintf("K%d", index+2), "N")
		}

		if booking.PaymentRef == repository.CreditPaymentReference {
			reportFile.SetCellValue("Sheet1", fmt.Sprintf("L%d", index+2), "N")
		} else {
			if booking.PaymentRef == "" {
				reportFile.SetCellValue("Sheet1", fmt.Sprintf("L%d", index+2), "N")
			} else {
				reportFile.SetCellValue("Sheet1", fmt.Sprintf("L%d", index+2), "Y")
			}
		}
	}

	buffer, _ := reportFile.WriteToBuffer()
	return buffer.Bytes(), nil
}

func (m *DirectSupplierInventoryAction) UpdateRate(updateRequest *model.DsRateUpdateRequest) (*model.DsRateUpdateResult, error) {

	availabiliity := m.DsAvailabilityRepository.Get(updateRequest.AvailabilityId)
	availabiliity.Allotments = updateRequest.Allocation

	m.DsAvailabilityRepository.Save(availabiliity)

	rate := m.DsRateRepository.Get(updateRequest.RateId)
	rate.Meal = updateRequest.Meal
	rate.Flexible = updateRequest.Flexible
	rate.MealPremium = utils.PriceToInt(updateRequest.MealPremium)
	rate.FlexiblePremium = utils.PriceToInt(updateRequest.FlexiblePremium)
	rate.Rate = utils.PriceToInt(updateRequest.Rate)
	m.DsRateRepository.Save(rate)

	newResponse := &model.DsRateUpdateResult{
		Rate:      utils.PriceToFloat(rate.Rate),
		Available: availabiliity.Allotments,
	}

	return newResponse, nil
}

func (m *DirectSupplierInventoryAction) SaveRoom(roomRequest *model.DsRoomRequest) (*model.DsRoomView, error) {

	newRoom := &repository.DsRoom{
		Id:                            roomRequest.Id,
		Name:                          roomRequest.Name,
		Code:                          roomRequest.Code,
		PartnerId:                     roomRequest.PartnerId,
		MaxAdults:                     roomRequest.MaxAdults,
		MaxChildren:                   roomRequest.MaxChildren,
		MaxOccupancy:                  roomRequest.MaxOccupancy,
		MealName:                      roomRequest.MealName,
		CancellationDeadlineThreshold: roomRequest.CancellationDeadlineThreshold,
		HotelId:                       roomRequest.HotelId,
		ChildAgePolicy:                roomRequest.ChildAgePolicy,
		MinStay:                       roomRequest.MinStay,
		LongStayDiscount:              roomRequest.LongStayDiscount,
		RoomNote:                      roomRequest.RoomNote,
		// RoomDetalis:                   roomRequest.RoomDetails,
	}
	newRoomDb := &model.DsRoomDb{
		DsRoom:       newRoom,
		DsRoomDetail: roomRequest.RoomDetail,
	}
	newRoomDb.Serialize()
	savedRoom := m.DsRoomRepository.Save(newRoomDb.DsRoom)
	savedRoomView := &model.DsRoomView{
		Id:                            savedRoom.Id,
		Name:                          savedRoom.Name,
		Code:                          savedRoom.Code,
		PartnerId:                     savedRoom.PartnerId,
		MaxAdults:                     savedRoom.MaxAdults,
		MaxChildren:                   savedRoom.MaxChildren,
		MaxOccupancy:                  savedRoom.MaxOccupancy,
		HotelId:                       savedRoom.HotelId,
		MealName:                      savedRoom.MealName,
		CancellationDeadlineThreshold: savedRoom.CancellationDeadlineThreshold,
		ChildAgePolicy:                savedRoom.ChildAgePolicy,
		// RoomDetails:                   savedRoom.RoomDetalis,
	}

	// update system content to display on the website
	m.UpdateRoomsContent(roomRequest.HotelId)

	return savedRoomView, nil
}
