package action

import (
	"fmt"
	"log"
	"roomres/hbemodels"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"time"

	"github.com/xuri/excelize/v2"
)

type DirectSupplierAction struct {
	Context                  *rrcontext.Context
	HbeClient                *hbemodels.HbeClient
	DsRoomRepository         repository.IDsRoomRepository
	DsAvailabilityRepository repository.IDsAvailabilityRepository
	DsHotelRepository        repository.IDsHotelRepository
	DsRateRepository         repository.IDsRateRepository
	Log                      utils.ILog
}

var hotelName = "Balmain Furnished Apartments 12 Foy Street"
var sheetName = "Sheet1"

func NewDirectLoadAction(context *rrcontext.Context) *DirectSupplierAction {

	return &DirectSupplierAction{
		Context:                  context,
		HbeClient:                hbemodels.NewHbeClientWithDefaults(context),
		DsRoomRepository:         context.RepositoryFactory.CreateDsRoomRepository(),
		DsRateRepository:         context.RepositoryFactory.CreateDsRateRepository(),
		DsHotelRepository:        context.RepositoryFactory.CreateDsHotelRepository(),
		DsAvailabilityRepository: context.RepositoryFactory.CreateDsAvailabilityRepository(),
	}
}

func SaveRate(
	rateRecordId int,
	fromDate time.Time,
	toDate time.Time,
	rate float32,
	meal bool,
	flexible bool,
	mealPremiumValue float32,
	flexiblePremiumValue float32,
	roomId int,
	m *DirectSupplierAction) {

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
	}
	if rateRecordId == 0 {
		rateVal.CreatedAt = time.Now()
	}
	m.DsRateRepository.Save(rateVal)
}

func SaveAvailability(availabilityId int, date time.Time, roomId int, allotment int, m *DirectSupplierAction) {

	availabilityVal := &repository.DsAvailability{
		Id:         availabilityId,
		RoomId:     roomId,
		Allotments: allotment,
		Date:       date,
		UpdatedAt:  time.Now(),
	}
	if availabilityId == 0 {
		availabilityVal.CreatedAt = time.Now()
	}
	m.DsAvailabilityRepository.Save(availabilityVal)
}

func UpdateByRoom(hotelId int, roomName string, position string, m *DirectSupplierAction, f *excelize.File) {
	room := m.DsRoomRepository.GetByHotelAndName(hotelId, roomName)
	if room.Id != 0 {
		const timeLayout = "02-Jan-06"
		for i := 5; i <= 400; i++ {
			// ----- Get Date ----

			dateColumnName := fmt.Sprintf("A%d", i)
			if position == "right" {
				dateColumnName = fmt.Sprintf("Y%d", i)
			}
			date, _ := f.GetCellValue("Sheet1", dateColumnName)
			finalDateStr := date
			if len(date) < 9 {
				finalDateStr = fmt.Sprintf("0%s", date)
			}
			time, _ := time.Parse(timeLayout, finalDateStr)
			fmt.Println(time)

			// ------- Get Net Rate ----
			rateColumnName := fmt.Sprintf("C%d", i)
			if position == "right" {
				rateColumnName = fmt.Sprintf("AA%d", i)
			}
			rateStr, _ := f.GetCellValue(sheetName, rateColumnName)
			finalRateStr := rateStr
			rateValue := utils.ConvertStringToFloat32(finalRateStr)

			// ------- GET allotments ---
			allotmentsColumnName := fmt.Sprintf("D%d", i)
			if position == "right" {
				allotmentsColumnName = fmt.Sprintf("AB%d", i)
			}
			allotmentsStr, _ := f.GetCellValue(sheetName, allotmentsColumnName)
			allotmentsValue := utils.ConvertStringToInt(allotmentsStr)
			existingRateRecord := m.DsRateRepository.GetByDateAndRoomId(time, room.Id)
			existingAvailabilityRecord := m.DsAvailabilityRepository.GetByDateAndRoomId(time, room.Id)
			fmt.Println("existingRateRecord.DateFrom", existingRateRecord.DateFrom)
			// Save Rate
			fmt.Println("Updating RateRecord:",
				existingRateRecord.Id,
				room.Id,
				time,
				rateValue,
				false,
				false,
				0,
				0)
			SaveRate(
				existingRateRecord.Id,
				time,
				time,
				rateValue,
				false,
				false,
				0,
				0,
				room.Id,
				m)
			// Save Availability
			fmt.Println("Updating Availability Record:",
				existingAvailabilityRecord.Id,
				room.Id,
				existingAvailabilityRecord.Date,
				existingAvailabilityRecord.Allotments)
			SaveAvailability(existingAvailabilityRecord.Id, time, room.Id, allotmentsValue, m)

		}
	}
}

func (m *DirectSupplierAction) LoadExcel() {

	HOTEL_ID := m.DsHotelRepository.GetByName(hotelName).Id
	f, err := excelize.OpenFile("ds_rates_sample.xlsm")
	if err != nil {
		log.Fatal(err)
	}
	roomName1, _ := f.GetCellValue(sheetName, "A3")
	roomName2, _ := f.GetCellValue(sheetName, "Y3")
	fmt.Println("hotelName", hotelName)
	fmt.Println("roomname1", roomName1, roomName2)
	// UpdateByRoom(HOTEL_ID, roomName1, "left", m, f)
	UpdateByRoom(HOTEL_ID, roomName2, "right", m, f)

}

// func (m *DirectSupplierAction) LoadExcel() {

// 	f, err := excelize.OpenFile("ds_rates_sample.xlsm")
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	// insertRooms(m, f)
// 	// insertRates(m, f, 25)
// 	// insertRates(m, f, 26)
// 	// insertAvailabilities(m, f, 25)
// 	insertAvailabilities(m, f, 26)

// }
