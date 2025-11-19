package bd

import (
	"encoding/json"
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/utils"
	"sort"
	"time"
)

func (m *BdAction) UpdateSupplierPerformance(currentDate time.Time) {

	logItemsChannel := make(chan *repository.PriceLog, 1)
	stopChannel := make(chan bool)

	go func() {
		m.PriceLogRepository.ListByRequestTypeIdCreatedAtFrom(logItemsChannel,
			stopChannel,
			[]int{model.PricelogPayloadTypeId_SearchRaw},
			currentDate.AddDate(0, 0, -90),
		)
	}()

	dateContainers := m.GenerateBdDateContainers(2019)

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

				rawItems := m.ProduceSupplierPerformanceModel(nextRecord, priceDetails)

				fmt.Printf("items : %s %d \n", nextRecord.RequestedAt.Format(utils.LayoutDD_Month_YYYY_HH_MM), len(rawItems))

				dateContainers.CompressRawItems(rawItems)
			}
		case <-stopChannel:
			{
				exitFor = true
			}
		}
	}

	for _, item := range dateContainers.Items {

		for _, rawItem := range item.RawPerformances {

			pItem := &repository.BdSupplierPerformance{
				Id:                     0,
				ProfileId:              rawItem.ProfileId,
				DestinationCountryCode: "",
				DestinationId:          rawItem.DestinationId,
				DestinationHotelId:     0,
				ProviderId:             rawItem.ProviderId,
				DateId:                 item.BdDate.Id,
				Searches:               rawItem.Searches,
				Hotels:                 rawItem.Hotels,
				HotelsOta:              rawItem.HotelsOta,
				Leads:                  rawItem.Leads,
				LowestLeads:            rawItem.LowestLeads,
				LowestLeadsOta:         rawItem.LowestLeadsOta,
				LeadKpiTotal:           rawItem.LeadKpiTotal,
				LeadKpiOtaTotal:        rawItem.LeadKpiOtaTotal,

				LeadLossLess1:  rawItem.LeadLossLess1,
				LeadLoss1To3:   rawItem.LeadLoss1To3,
				LeadLoss3To5:   rawItem.LeadLoss3To5,
				LeadLoss5To10:  rawItem.LeadLoss5To10,
				LeadLossMore10: rawItem.LeadLossMore10,

				LeadLossOtaLess1:  rawItem.LeadLossOtaLess1,
				LeadLossOta1To3:   rawItem.LeadLossOta1To3,
				LeadLossOta3To5:   rawItem.LeadLossOta3To5,
				LeadLossOta5To10:  rawItem.LeadLossOta5To10,
				LeadLossOtaMore10: rawItem.LeadLossOtaMore10,

				UpdatedAt: time.Now().UTC(),
			}

			m.BdSupplierPerformanceRepository.Create(pItem)
		}
	}
}

func (m *BdAction) GenerateBdDateContainers(yearFrom int) *BdDateContainers {

	dateContainers := &BdDateContainers{
		Items: []*BdDateContainer{},
	}

	bdDates := m.BdDateRepository.ListByPeriodTypeAndFromDate(
		repository.PeriodTypeIdHour,
		time.Date(yearFrom, 1, 1, 0, 0, 0, 0, time.UTC),
	)

	for _, date := range bdDates {

		dateContainers.Items = append(dateContainers.Items, &BdDateContainer{
			BdDate:          date,
			RawPerformances: []*BdSupplierPerformanceRaw{},
		})
	}

	sort.Slice(dateContainers.Items, func(i, j int) bool {
		return dateContainers.Items[i].BdDate.ValueUtc.Before(dateContainers.Items[j].BdDate.ValueUtc)
	})

	return dateContainers
}

type BdDateContainers struct {
	Items []*BdDateContainer
}

func (m *BdDateContainers) CompressRawItems(rawItems []*BdSupplierPerformanceRaw) {

	for _, item := range rawItems {
		m.CompressRawItem(item)
	}
}

func (m *BdDateContainers) CompressRawItem(rawItem *BdSupplierPerformanceRaw) {

	index := sort.Search(len(m.Items), func(i int) bool {
		return m.Items[i].BdDate.ValueUtc.After(rawItem.RequestedAt) ||
			m.Items[i].BdDate.ValueUtc.Equal(rawItem.RequestedAt)
	})

	item := m.Items[index]

	var currentRawItem *BdSupplierPerformanceRaw

	for _, performance := range item.RawPerformances {

		if performance.ProfileId == rawItem.ProfileId &&
			performance.DestinationId == rawItem.DestinationId &&
			performance.ProviderId == rawItem.ProviderId {

			currentRawItem = performance
			break
		}
	}

	if currentRawItem == nil {

		currentRawItem = rawItem
		item.RawPerformances = append(item.RawPerformances, currentRawItem)
	} else {

		currentRawItem.Searches += rawItem.Searches
		currentRawItem.Hotels += rawItem.Hotels
		currentRawItem.HotelsOta += rawItem.HotelsOta
		currentRawItem.LeadKpiTotal += rawItem.LeadKpiTotal
		currentRawItem.LeadKpiOtaTotal += rawItem.LeadKpiOtaTotal
		currentRawItem.Leads += rawItem.Leads
		currentRawItem.LowestLeads += rawItem.LowestLeads
		currentRawItem.LowestLeadsOta += rawItem.LowestLeadsOta

		currentRawItem.LeadLossLess1 += rawItem.LeadLossLess1
		currentRawItem.LeadLoss1To3 += rawItem.LeadLoss1To3
		currentRawItem.LeadLoss3To5 += rawItem.LeadLoss3To5
		currentRawItem.LeadLoss5To10 += rawItem.LeadLoss5To10
		currentRawItem.LeadLossMore10 += rawItem.LeadLossMore10

		currentRawItem.LeadLossOtaLess1 += rawItem.LeadLossOtaLess1
		currentRawItem.LeadLossOta1To3 += rawItem.LeadLossOta1To3
		currentRawItem.LeadLossOta3To5 += rawItem.LeadLossOta3To5
		currentRawItem.LeadLossOta5To10 += rawItem.LeadLossOta5To10
		currentRawItem.LeadLossOtaMore10 += rawItem.LeadLossOtaMore10

	}

	fmt.Printf("compress items : %s %d \n", item.BdDate.ValueUtc.Format(utils.LayoutDD_Month_YYYY_HH_MM), len(item.RawPerformances))
}

type BdDateContainer struct {
	BdDate *repository.BdDate

	RawPerformances []*BdSupplierPerformanceRaw
}

type BdSupplierPerformanceRaw struct {
	ProfileId     int
	ProviderId    int
	DestinationId int

	Searches        int
	Hotels          int
	HotelsOta       int
	Leads           int
	LowestLeads     int
	LowestLeadsOta  int
	LeadKpiTotal    float32
	LeadKpiOtaTotal float32

	LeadLossLess1  int
	LeadLoss1To3   int
	LeadLoss3To5   int
	LeadLoss5To10  int
	LeadLossMore10 int

	LeadLossOtaLess1  int
	LeadLossOta1To3   int
	LeadLossOta3To5   int
	LeadLossOta5To10  int
	LeadLossOtaMore10 int

	RequestedAt time.Time
}

func (m *BdAction) ProduceSupplierPerformanceModel(priceLog *repository.PriceLog, priceDetails *model.PriceLogDetails) []*BdSupplierPerformanceRaw {

	rawItems := map[int]*BdSupplierPerformanceRaw{}

	totalLowestLeads := 0
	totalLowestLeadsOta := 0

	for _, price := range priceDetails.HotelPrices {

		includedRates := []*model.ProviderRate{}
		allRates := []*model.ProviderRate{}

		for _, rate := range price.ProviderRates {

			allRates = append(allRates, rate)

			if rate.ProviderId == 1 || rate.ProviderId == 18 {
				continue
			}

			includedRates = append(includedRates, rate)
		}

		sort.Slice(includedRates, func(i, j int) bool {
			return m.GetActualProviderRate(includedRates[i]) < m.GetActualProviderRate(includedRates[j])
		})

		sort.Slice(allRates, func(i, j int) bool {
			return m.GetActualProviderRate(allRates[i]) < m.GetActualProviderRate(allRates[j])
		})

		for i, rate := range includedRates {

			var rawItem *BdSupplierPerformanceRaw
			var ok bool

			if rawItem, ok = rawItems[rate.ProviderId]; !ok {
				rawItem = &BdSupplierPerformanceRaw{
					ProfileId:     priceLog.ProfileId,
					ProviderId:    rate.ProviderId,
					DestinationId: priceDetails.DestinationId,
					RequestedAt:   priceLog.RequestedAt,
					Searches:      1,
				}

				rawItems[rate.ProviderId] = rawItem
			}

			rawItem.Leads++

			if i == 0 {
				rawItem.LowestLeads++
				totalLowestLeads++
			} else {
				m.CalculateLossLevel(false, rate, includedRates[i-1], rawItem)
			}

			rawItem.LeadKpiTotal += float32(len(includedRates)-i-1) / float32(len(includedRates))
		}

		for i, rate := range allRates {

			//fmt.Printf("%v ", rate)

			var rawItem *BdSupplierPerformanceRaw
			var ok bool

			if rawItem, ok = rawItems[rate.ProviderId]; !ok {
				rawItem = &BdSupplierPerformanceRaw{
					ProfileId:     priceLog.ProfileId,
					ProviderId:    rate.ProviderId,
					DestinationId: priceDetails.DestinationId,
					RequestedAt:   priceLog.RequestedAt,
					Searches:      1,
				}

				rawItems[rate.ProviderId] = rawItem
			}

			if rate.ProviderId == 1 || rate.ProviderId == 18 {

				rawItem.Leads++
			}

			if i == 0 {
				rawItem.LowestLeadsOta++
				totalLowestLeadsOta++
			} else {
				m.CalculateLossLevel(true, rate, includedRates[i-1], rawItem)
			}

			rawItem.LeadKpiOtaTotal += float32(len(allRates)-i-1) / float32(len(allRates))
		}

		//fmt.Printf("\n")
	}

	rawItemsArray := []*BdSupplierPerformanceRaw{}

	for _, item := range rawItems {

		item.Hotels = totalLowestLeads
		item.HotelsOta = totalLowestLeadsOta

		rawItemsArray = append(rawItemsArray, item)
	}

	return rawItemsArray
}

func (m *BdAction) CalculateLossLevel(ota bool, lostRate, wonRate *model.ProviderRate, lostPerformance *BdSupplierPerformanceRaw) {

	lostRateValue := m.GetActualProviderRate(lostRate)
	wonRateValue := m.GetActualProviderRate(wonRate)

	diff := (lostRateValue - wonRateValue) / lostRateValue * 100.0

	if diff < 0 {
		fmt.Printf("rate issue : %v %v \n", lostRateValue, wonRateValue)
		panic(diff)
	}

	if diff < 1.0 {

		if ota {
			lostPerformance.LeadLossOtaLess1++
		} else {
			lostPerformance.LeadLossLess1++
		}
	} else if diff >= 1.0 && diff < 3.0 {

		if ota {
			lostPerformance.LeadLossOta1To3++
		} else {
			lostPerformance.LeadLoss1To3++
		}
	} else if diff >= 3.0 && diff < 5.0 {

		if ota {
			lostPerformance.LeadLossOta3To5++
		} else {
			lostPerformance.LeadLoss3To5++
		}
	} else if diff >= 5.0 && diff < 10.0 {

		if ota {
			lostPerformance.LeadLossOta5To10++
		} else {
			lostPerformance.LeadLoss5To10++
		}
	} else if diff >= 10.0 {

		if ota {
			lostPerformance.LeadLossOtaMore10++
		} else {
			lostPerformance.LeadLossMore10++
		}
	}
}

func (m *BdAction) GetActualProviderRate(providerRate *model.ProviderRate) float32 {

	if providerRate.ProviderId == 5 ||
		providerRate.ProviderId == 19 {

		return providerRate.ProviderTotal - providerRate.UserCommission*0.55/1.45
	}

	if providerRate.ProviderId == 1 ||
		providerRate.ProviderId == 18 {

		return providerRate.ProviderTotal - providerRate.UserCommission*0.55/0.34
	}

	return providerRate.ProviderTotal
}
