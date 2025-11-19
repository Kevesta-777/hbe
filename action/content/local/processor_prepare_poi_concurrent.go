package local

import (
	"fmt"
	"roomres/model/rapid"
	"roomres/repository"
)

const (
	MaxConcurrency = 3
)

type ProcessPoiBatch struct {
	BatchId int
	Counter int
	PoiIds  []*repository.RegionId

	Output chan *rapid.Region
	Done   chan bool
}

func (m *LocalContentAction) PreparePOIHotelMappingFiles_concurrent(contentFolderPath string) {

	context := m.CreateLocalFilesPOIContext(contentFolderPath)

	singlePois := m.RegionRepository.ListRegionsNOCityOrNeighborhoodParents()

	m.ProcessPois_concurrent(
		context,
		singlePois,
		m.ProcessSinglePois_concurrent)

	linkedPois := m.RegionRepository.ListRegionsWithCityOrNeighborhoodParents()

	m.ProcessPois_concurrent(
		context,
		linkedPois,
		m.ProcessLinkedPois_concurrent)
}

func (m *LocalContentAction) ProcessPois_concurrent(
	context *LocalFilesPOIContext,
	poiIds []*repository.RegionId,
	processorFunc func(batch *ProcessPoiBatch)) {

	outputCh := make(chan *rapid.Region)
	doneCh := make(chan bool)
	doneCounter := 0

	batches := [MaxConcurrency]*ProcessPoiBatch{}

	for i, poiId := range poiIds {

		index := i % MaxConcurrency

		if batches[index] == nil {

			batches[index] = &ProcessPoiBatch{
				BatchId: index + 1,
				Counter: 0,
				PoiIds:  []*repository.RegionId{},
				Output:  outputCh,
				Done:    doneCh,
			}
		}

		batches[index].PoiIds = append(batches[index].PoiIds, poiId)
	}

	bachesCounter := 0
	for i := range batches {

		if batches[i] != nil {
			bachesCounter++
			go processorFunc(batches[i])
		}
	}

	for true {

		select {
		case region := <-outputCh:
			m.PreparePoiPropertyMapping(context, region)
		case <-doneCh:
			doneCounter++
		}

		if doneCounter >= bachesCounter {
			fmt.Println("ALL DONE", doneCounter)
			break
		}
	}
}

func (m *LocalContentAction) ProcessSinglePois_concurrent(batch *ProcessPoiBatch) {

	fmt.Println("ProcessSinglePois> ", len(batch.PoiIds))

	for _, poiId := range batch.PoiIds {

		if batch.Counter%100 == 0 {
			fmt.Println("ProcessSinglePois ", batch.BatchId, batch.Counter)
		}

		batch.Counter++

		var region, _ = m.DownloadRegionById(fmt.Sprintf("%d", poiId.Id), PropertyMappingsOnlyExtendedOptions)

		if region == nil {
			continue
		}

		batch.Output <- region

		//m.PreparePoiPropertyMapping(context, region)
	}

	batch.Done <- true
}

func (m *LocalContentAction) ProcessLinkedPois_concurrent(batch *ProcessPoiBatch) {

	fmt.Println("ProcessLinkedPois> ", len(batch.PoiIds))

	for _, poiId := range batch.PoiIds {

		if batch.Counter%100 == 0 {
			fmt.Println("ProcessLinkedPois ", batch.BatchId, batch.Counter)
		}

		batch.Counter++

		// get region with pois
		// got thru region pois ans save their extended property mappings

		var region, _ = m.DownloadRegionByIdWithRetries(fmt.Sprintf("%d", poiId.Id), PropertyMappingsOptions)

		if region == nil {
			continue
		}

		pois := region.GetDecendants(rapid.RegionType_point_of_interest)

		for _, poiId := range pois {

			var region, _ = m.DownloadRegionByIdWithRetries(poiId, PropertyMappingsOnlyExtendedOptions)

			if region == nil {
				continue
			}

			//m.PreparePoiPropertyMapping(context, region)

			batch.Output <- region
		}
	}

	batch.Done <- true
}
