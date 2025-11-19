package autocomplete

import (
	"sort"
)

func (m *AutocompleteManager) ProducePOIs(foundDestinations []*FoundDestination) []*PreparedDestination {

	type MapPos struct {
		IndexedText *IndexedText
		Counter     int
		TotalPos    int
		TotalScore  float64
		AvgPos      float32
		AvgScore    float64
	}

	poiMapPoses := map[int64]*MapPos{}

	for _, foundDestination := range foundDestinations {

		if foundDestination.IndexedText.TypeEnum == m.DestTypePOIEnum || foundDestination.IndexedText.RelatedInfo == nil {
			continue
		}

		for i, poiIndexedText := range foundDestination.IndexedText.RelatedInfo.POIs {

			if mapPos, ok := poiMapPoses[poiIndexedText.Id]; !ok {
				poiMapPoses[poiIndexedText.Id] = &MapPos{
					IndexedText: poiIndexedText,
					Counter:     1,
					TotalPos:    i + 1,
					TotalScore:  foundDestination.Score,
				}
			} else {

				mapPos.Counter++
				mapPos.TotalPos += i + 1
				mapPos.TotalScore += foundDestination.Score
			}
		}
	}

	mapPosesArray := []*MapPos{}

	for _, mapPos := range poiMapPoses {

		mapPos.AvgPos = float32(mapPos.TotalPos) / float32(mapPos.Counter)
		mapPos.AvgScore = mapPos.TotalScore / float64(mapPos.Counter)
		mapPosesArray = append(mapPosesArray, mapPos)
	}

	sort.Slice(mapPosesArray, func(i, j int) bool {

		return mapPosesArray[i].AvgPos < mapPosesArray[j].AvgPos
	})

	/*
	for _, poIs := range mapPosesArray {
		fmt.Println(poIs.IndexedText.Id,  poIs)
	}

	 */


	preparedPOIs := []*PreparedDestination{}

	for i, mapPos := range mapPosesArray {

		var preparedDestination = m.PrepareDestinationFromIndexedText(mapPos.IndexedText)

		if preparedDestination == nil {
			continue
		}

		preparedDestination.Score = float32(mapPos.AvgScore) + float32(len(mapPosesArray)-i) * 0.1 * float32(mapPos.Counter)

		preparedPOIs = append(preparedPOIs, preparedDestination)
	}

	sort.Slice(preparedPOIs, func(i, j int) bool {
		return preparedPOIs[i].Score > preparedPOIs[j].Score
	})

	/*
	for _, poIs := range preparedPOIs {
		fmt.Println(poIs)
	}*/

	return preparedPOIs
}
