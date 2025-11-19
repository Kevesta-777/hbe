package bd

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"sort"
	"time"
)

func (m *BdAction) UpdateSupplierHotelPerformance(currentDate time.Time) {

	logItemsChannel := make(chan *repository.PriceLog, 1)
	stopChannel := make(chan bool)

	go func() {
		m.PriceLogRepository.ListByRequestTypeIdCreatedAtFrom(logItemsChannel,
			stopChannel,
			[]int{model.PricelogPayloadTypeId_SearchRaw},
			currentDate.AddDate(0, 0, -400),
		)
	}()

	dateContainers := m.GenerateBdDateContainersSupplierHotelPerformance(2019)

	counterProcessed := 0

	exitFor := false
	for !exitFor {
		select {
		case nextRecord := <-logItemsChannel:
			{
				var priceDetails *model.PriceLogDetails

				if err := json.Unmarshal([]byte(nextRecord.PriceDetails), &priceDetails); err != nil {
					fmt.Printf("decoding error :%s, %s \n", nextRecord.PriceDetails, err.Error())
					break
				}

				rawItems := m.ProduceSupplierHotelPerformanceModel(nextRecord, priceDetails)

				//fmt.Printf("items : %s %d \n", nextRecord.RequestedAt.Format(utils.LayoutDD_Month_YYYY_HH_MM), len(rawItems))

				dateContainers.CompressRawItems(rawItems)

				counterProcessed++

				if counterProcessed%100 == 0 {
					fmt.Printf("items : %d %d %s %d \n", counterProcessed, nextRecord.Id, nextRecord.RequestedAt.Format(utils.LayoutDD_Month_YYYY_HH_MM), len(rawItems))
				}

			}
		case <-stopChannel:
			{
				exitFor = true
			}
		}
	}

	for _, item := range dateContainers.Items {

		for _, rawItem := range item.RawPerformances {

			pItem := &repository.BdSupplierHotelPerformance{
				Id:         0,
				ProfileId:  rawItem.ProfileId,
				ProviderId: rawItem.ProviderId,
				HotelId:    rawItem.HotelId,
				DateId:     item.BdDate.Id,

				CounterSearch: rawItem.CounterSearch,
				MinRate: sql.NullFloat64{
					Float64: float64(rawItem.MinRate),
					Valid:   true,
				},

				UpdatedAt: time.Now().UTC(),
			}

			m.BdSupplierHotelPerformanceRepository.Create(pItem)
		}
	}
}

func (m *BdAction) GenerateBdDateContainersSupplierHotelPerformance(yearFrom int) *BdDateContainersSupplierHotelPerformance {

	dateContainers := &BdDateContainersSupplierHotelPerformance{
		Items: []*BdDateContainerSupplierHotelPerformance{},
	}

	bdDates := m.BdDateRepository.ListByPeriodTypeAndFromDate(
		repository.PeriodTypeIdWeek,
		time.Date(yearFrom, 1, 1, 0, 0, 0, 0, time.UTC),
	)

	for _, date := range bdDates {

		dateContainers.Items = append(dateContainers.Items, &BdDateContainerSupplierHotelPerformance{
			BdDate:          date,
			RawPerformances: map[string]*BdSupplierHotelPerformanceRaw{},
		})
	}

	sort.Slice(dateContainers.Items, func(i, j int) bool {
		return dateContainers.Items[i].BdDate.ValueUtc.Before(dateContainers.Items[j].BdDate.ValueUtc)
	})

	return dateContainers
}

type BdDateContainersSupplierHotelPerformance struct {
	Items []*BdDateContainerSupplierHotelPerformance
}

type BdDateContainerSupplierHotelPerformance struct {
	BdDate *repository.BdDate

	RawPerformances map[string]*BdSupplierHotelPerformanceRaw
}

type BdSupplierHotelPerformanceRaw struct {
	ProfileId  int
	ProviderId int
	HotelId    int

	CounterSearch int
	MinRate       float32

	RequestedAt time.Time
}

func (m *BdDateContainersSupplierHotelPerformance) CompressRawItems(rawItems []*BdSupplierHotelPerformanceRaw) {

	for _, item := range rawItems {
		m.CompressRawItem(item)
	}
}

func (m *BdDateContainersSupplierHotelPerformance) CompressRawItem(rawItem *BdSupplierHotelPerformanceRaw) {

	index := sort.Search(len(m.Items), func(i int) bool {
		return m.Items[i].BdDate.ValueUtc.After(rawItem.RequestedAt) ||
			m.Items[i].BdDate.ValueUtc.Equal(rawItem.RequestedAt)
	})

	item := m.Items[index]

	keyFun := func(profileId, hotelId, providerId int) string {
		return fmt.Sprintf("%d_%d_%d", hotelId, providerId, profileId)
	}

	keyRawItem := keyFun(rawItem.ProfileId, rawItem.HotelId, rawItem.ProviderId)

	var currentRawItem *BdSupplierHotelPerformanceRaw

	currentRawItem, _ = item.RawPerformances[keyRawItem]

	if currentRawItem == nil {

		currentRawItem = rawItem
		item.RawPerformances[keyRawItem] = currentRawItem

	} else {

		currentRawItem.CounterSearch += rawItem.CounterSearch

		if currentRawItem.MinRate > rawItem.MinRate {
			currentRawItem.MinRate = rawItem.MinRate
		}

	}

	//fmt.Printf("compress items : %s %v %d \n", item.BdDate.ValueUtc.Format(utils.LayoutDD_Month_YYYY_HH_MM), *rawItem, len(item.RawPerformances))
}

func (m *BdAction) ProduceSupplierHotelPerformanceModel(priceLog *repository.PriceLog, priceDetails *model.PriceLogDetails) []*BdSupplierHotelPerformanceRaw {

	rawItems := []*BdSupplierHotelPerformanceRaw{}

	for _, price := range priceDetails.HotelPrices {

		for _, rate := range price.ProviderRates {

			rawItems = append(rawItems, &BdSupplierHotelPerformanceRaw{

				ProfileId:     priceLog.ProfileId,
				ProviderId:    rate.ProviderId,
				HotelId:       price.HotelId,
				CounterSearch: 1,
				MinRate:       rate.ProviderTotal,

				RequestedAt: priceLog.RequestedAt,
			})
		}
	}

	return rawItems
}
