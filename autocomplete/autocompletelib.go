package autocomplete

import (
	"fmt"
	repository "roomres/repository"
	roomresutils "roomres/utils"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/agnivade/levenshtein"
	. "github.com/ahmetb/go-linq"
)

const (
	DestType_Areas             string = "Areas"
	DestType_Cities            string = "Cities"
	DestType_Neighborhoods     string = "Neighborhoods"
	DestType_CityNeighbors     string = "CityNeighbors"
	DestType_High_Level_Region string = "High Level Region"
	DestType_Country           string = "Country"
	DestType_Province_State    string = "Province (State)"
	DestType_POI               string = "POI"
	DestType_Airports          string = "Airports"
	DestType_Hotels            string = "Hotels"
	DestType_Landmarks         string = "Landmarks"
	DestType_Stations          string = "Stations"

	DisplayType_CitiesAreas string = "Cities/Areas"
	DisplayType_Airports    string = "Airports"
	DisplayType_Hotels      string = "Hotels"
	DisplayType_Landmarks   string = "Landmarks"
	DisplayType_POI         string = "Point Of Interests"
	DisplayType_Stations    string = "Stations"
)

const (
	maxLevels    int = 5
	maxPositions int = 20
)

type CacheItem struct {
	Items []*FoundDestination
}

type SingleLetterHotel struct {
	Autocomplete *repository.AutocompleteRegion
	Destination  *IndexedText
}

type AutocompleteManager struct {
	RepositoryFactory *repository.RepositoryFactory

	IndexedDestinations *TreePos
	Destinations        []*IndexedText

	DestinationsByRegionIdDictTmp map[int64][]*IndexedText
	SingleLetterHotelsTmp         []*SingleLetterHotel

	AllKeywordsDictTmp map[string]int
	AllKeywordsDict    map[int]string

	Countries map[string]*repository.Country

	CachedItems map[string]*CacheItem

	DestTypeAreasEnum           int
	DestTypeCitiesEnum          int
	DestTypeNeighborhoodsEnum   int
	DestTypeCityNeighborsEnum   int
	DestTypeHighLevelRegionEnum int
	DestTypeCountryEnum         int
	DestTypeProvinceStateEnum   int
	DestTypePOIEnum             int
	DestTypeAirportsEnum        int
	DestTypeHotelsEnum          int
	DestTypeLandmarksEnum       int
	DestTypeStationsEnum        int

	NumDisplayTypeResults map[string]int

	NumCityResults     int
	NumAirportResults  int
	NumHotelResults    int
	NumLandmarkResults int
}

func NewAutocompletes(countries []*repository.Country, repositoryFactory *repository.RepositoryFactory) *AutocompleteManager {

	autocompleteManager := &AutocompleteManager{

		RepositoryFactory: repositoryFactory,

		IndexedDestinations: New(maxPositions),
		Destinations:        []*IndexedText{},

		DestinationsByRegionIdDictTmp: nil,

		AllKeywordsDictTmp: nil,
		AllKeywordsDict:    map[int]string{},

		Countries: map[string]*repository.Country{},

		CachedItems: map[string]*CacheItem{},

		NumDisplayTypeResults: map[string]int{
			DisplayType_CitiesAreas: 6,
			DisplayType_Airports:    5,
			DisplayType_Hotels:      3,
			DisplayType_Landmarks:   3,
			DisplayType_POI:         6,
			DisplayType_Stations:    3,
		},
	}

	for _, country := range countries {
		autocompleteManager.Countries[country.Name] = country
	}

	return autocompleteManager
}

func (m *AutocompleteManager) StartLoading() {

	m.AllKeywordsDictTmp = map[string]int{}
	m.DestinationsByRegionIdDictTmp = map[int64][]*IndexedText{}
	m.SingleLetterHotelsTmp = []*SingleLetterHotel{}
}

func (m *AutocompleteManager) FinishLoading() {

	m.DestinationsByRegionIdDictTmp = nil

	m.AllKeywordsDict = make(map[int]string, len(m.AllKeywordsDictTmp))
	roomresutils.SwapKeyValue(m.AllKeywordsDictTmp, m.AllKeywordsDict)

	m.DestTypeAreasEnum = m.AllKeywordsDictTmp[DestType_Areas]
	m.DestTypeCitiesEnum = m.AllKeywordsDictTmp[DestType_Cities]
	m.DestTypeNeighborhoodsEnum = m.AllKeywordsDictTmp[DestType_Neighborhoods]
	m.DestTypeCityNeighborsEnum = m.AllKeywordsDictTmp[DestType_CityNeighbors]
	m.DestTypeHighLevelRegionEnum = m.AllKeywordsDictTmp[DestType_High_Level_Region]
	m.DestTypeCountryEnum = m.AllKeywordsDictTmp[DestType_Country]
	m.DestTypeProvinceStateEnum = m.AllKeywordsDictTmp[DestType_Province_State]
	m.DestTypePOIEnum = m.AllKeywordsDictTmp[DestType_POI]
	m.DestTypeAirportsEnum = m.AllKeywordsDictTmp[DestType_Airports]
	m.DestTypeHotelsEnum = m.AllKeywordsDictTmp[DestType_Hotels]
	m.DestTypeLandmarksEnum = m.AllKeywordsDictTmp[DestType_Landmarks]
	m.DestTypeStationsEnum = m.AllKeywordsDictTmp[DestType_Stations]

	m.AllKeywordsDictTmp = nil

	fmt.Printf("m.AllKeywordsDict Populated %s \n", len(m.AllKeywordsDict))

	m.PopulateCache()

	m.SingleLetterHotelsTmp = nil
}

func (m *AutocompleteManager) PopulateCache() {

	//stats := map[int]int{}

	//func(treePos *TreePos)

	keywordsToCache := []string{"ho", "hot", "hote", "hotel"}

	for _, keyword := range keywordsToCache {

		cacheItem := &CacheItem{}

		cacheItem.Items = m.FindDestinations(keyword, 1)

		m.CachedItems[fmt.Sprintf("%s-%d", keyword, 1)] = cacheItem
	}

	for _, item := range m.SingleLetterHotelsTmp {

		cacheItem := &CacheItem{}

		cacheItem.Items = []*FoundDestination{{IndexedText: item.Destination, Items: item.Destination.Items}}

		m.CachedItems[fmt.Sprintf("%s-%d", m.PrepareSingleLetterHotelSearchKeyword(item.Autocomplete.Destination), 1)] = cacheItem
		m.CachedItems[fmt.Sprintf("%s-%d", m.PrepareSingleLetterHotelSearchKeyword(fmt.Sprintf("%s hotel", item.Autocomplete.Destination)), 1)] = cacheItem
	}

}

func (m *AutocompleteManager) AddAutocomplete(autocomplete *repository.Autocomplete) {

	if autocomplete.FreeTextIndexEnglish == "" || autocomplete.EanHotelCount == 0 {
		return
	}

	indexedText := m.AddDestination(autocomplete.FreeTextIndexEnglish)

	if indexedText == nil {
		return
	}

	indexedText.Id = autocomplete.Id
	indexedText.NumOfHotels = autocomplete.EanHotelCount
	indexedText.Lat = autocomplete.Latitude
	indexedText.Lon = autocomplete.Longitude

	addKeyword := func(keyword string) int {

		var (
			id int
			ok bool
		)

		if id, ok = m.AllKeywordsDictTmp[keyword]; !ok {
			id = len(m.AllKeywordsDictTmp) + 1
			m.AllKeywordsDictTmp[keyword] = id
		}

		return id
	}

	indexedText.StateEnum = addKeyword(autocomplete.State)
	indexedText.CityEnum = addKeyword(autocomplete.City)
	indexedText.CountryEnum = addKeyword(autocomplete.Country)
	indexedText.DestinationEnum = addKeyword(autocomplete.Destination)
	indexedText.AirportCodeEnum = addKeyword(autocomplete.AirportCode)
	indexedText.AirportNameEnum = addKeyword(autocomplete.AirportName)
	indexedText.TypeEnum = addKeyword(autocomplete.Type)

	if autocomplete.Type == DestType_Hotels {

		hotelId, err := strconv.Atoi(autocomplete.HotelIdsList)

		if err == nil {
			indexedText.HotelId = hotelId
		}
	}
}

func (m *AutocompleteManager) AddDestination(destinationText string) *IndexedText {

	destination := NewIndexText(destinationText, m.AllKeywordsDictTmp, m.AllKeywordsDict, m.AllKeywordsDictTmp)

	if destination == nil {
		return nil
	}

	for _, item := range destination.Items {
		m.InsertDestinationItem(item)
	}

	m.Destinations = append(m.Destinations, destination)

	return destination
}

func (m *AutocompleteManager) InsertDestinationItem(item *IndexedTextItem) {

	currentTreePos := m.IndexedDestinations
	currentLevel := 1

	value := m.AllKeywordsDict[item.ValueEnum]

	//fmt.Printf("%v \n", item)
	//fmt.Printf("%s \n", value)

	for i := 0; i < len(value); i++ {

		posIndex := int(value[i]) % maxPositions

		if nextTreePos := currentTreePos.Positions[posIndex]; nextTreePos == nil {

			nextTreePos = New(maxPositions)
			currentTreePos.Positions[posIndex] = nextTreePos
		}

		//fmt.Printf("next level %s  %d\n", item.Value, posIndex)

		currentTreePos = currentTreePos.Positions[posIndex]
		currentLevel++

		if currentLevel >= maxLevels || i == len(value)-1 {
			currentTreePos.Values = append(currentTreePos.Values, item)

			//fmt.Printf("value %v \n", item)

			break
		}
	}
}

func tsRankCd(tokens []string, tokenRanks []string, queryItems []string) float64 {

	//fmt.Printf("tokens: %v \n", tokens)
	//fmt.Printf("tokenRanks: %v \n", tokenRanks)
	//fmt.Printf("queryItems: %v \n", queryItems)

	rankWeightConsts := []float64{1, 0.4, 0.2, 0.1}

	var rankValue float64 = 0.0

	foundIndexes := []int{}

	for i, _ := range queryItems {

		var foundIndex int = -1

		for j, _ := range tokens {

			queryItem := queryItems[i]
			token := tokens[j]

			if len(queryItem) <= len(token) && token[:len(queryItem)] == queryItem {
				foundIndex = j
				foundIndexes = append(foundIndexes, foundIndex)
			}
		}

		if foundIndex < 0 {
			return 0.0
		}
	}

	//fmt.Printf("foundIndexes: %v \n", foundIndexes)

	counter := 0

	for _, index := range foundIndexes {

		rankValueLocal := 0.0

		ranks := parseRanks(tokenRanks[index])

		for _, rank := range ranks {

			rankValueLocal += rankWeightConsts[rank.Weight] / (rankWeightConsts[rank.Weight] + 1.0)

			//counter++
		}
		counter++

		rankValue += rankValueLocal
	}

	rankValue /= float64(counter)

	return rankValue
}

func parseRanks(rankString string) []*Rank {

	ranks := []*Rank{}

	for _, item := range strings.Split(rankString, ",") {

		item = strings.Trim(item, " ")

		pos, err := strconv.Atoi(item[:len(item)-1])

		if err != nil {
			panic("Wrong rank " + item)
		}

		rank := &Rank{
			Pos:    pos,
			Weight: getWeightIndex(item[len(item)-1 : len(item)]),
		}

		ranks = append(ranks, rank)
	}

	return ranks
}

func getWeightIndex(weight string) int {

	switch strings.ToUpper(weight) {
	case "A":
		return 0
	case "B":
		return 1
	case "C":
		return 2
	case "D":
		return 3
	default:
		panic("not recognized Weight")
	}
}

type Rank struct {
	Pos    int
	Weight int
}

func (m *AutocompleteManager) MultiWordSearch(search string) []*FoundDestination {

	highVolumeWords := map[string]int{"ho": 0, "hot": 0, "hote": 0, "hotel": 0}

	searchWords := strings.Split(search, " ")

	uniqueSearchWords := map[string]int{}

	normalSearchKeywords := []string{}
	highVolumeSearchWords := []string{}

	for _, searchWord := range searchWords {

		searchWord = strings.Trim(searchWord, " ")

		if len(searchWord) < 2 {
			continue
		}

		if _, ok := uniqueSearchWords[searchWord]; !ok {
			uniqueSearchWords[searchWord] = 0
		}
		uniqueSearchWords[searchWord]++

		if _, ok := highVolumeWords[searchWord]; ok {
			highVolumeSearchWords = append(highVolumeSearchWords, searchWord)
		} else {
			normalSearchKeywords = append(normalSearchKeywords, searchWord)
		}
	}

	/*containsLongWords := false
	for word, _ := range uniqueSearchWords {
		if len(word) > 1 {
			containsLongWords = true
			break
		}
	}

	if !containsLongWords {
		return []*FoundDestination{}
	}*/

	From(normalSearchKeywords).Sort(func(i interface{}, j interface{}) bool {
		return len(i.(string)) > len(j.(string))
	}).ToSlice(&normalSearchKeywords)

	finalDestinationsIndex := map[int64]*struct {
		Dests   []*FoundDestination
		Counter int
	}{}

	findKeywords := func(keywordIndex int, searchWordLocal string, numOfInstancesLocal int) {

		//t1 := time.Now()

		destinations := m.FindDestinations(searchWordLocal, numOfInstancesLocal)

		//t2 := time.Now()

		//fmt.Printf("ms %s %d %f \n", searchWordLocal, len(destinations), t2.Sub(t1).Seconds())

		for _, destination := range destinations {

			if counter, ok := finalDestinationsIndex[destination.IndexedText.Id]; ok {
				counter.Counter++
				counter.Dests = append(counter.Dests, destination)
			} else {

				if keywordIndex > 0 {
					continue
				}

				finalDestinationsIndex[destination.IndexedText.Id] = &struct {
					Dests   []*FoundDestination
					Counter int
				}{
					Dests:   []*FoundDestination{destination},
					Counter: 1,
				}
			}
		}

	}

	for i, keyword := range normalSearchKeywords {

		numOfInstances := uniqueSearchWords[keyword]

		findKeywords(i, keyword, numOfInstances)
	}

	for i, keyword := range highVolumeSearchWords {

		numOfInstances := uniqueSearchWords[keyword]

		findKeywords(i+len(normalSearchKeywords), keyword, numOfInstances)
	}

	finalDestinations := []*FoundDestination{}

	for _, counter := range finalDestinationsIndex {

		if counter.Counter == len(uniqueSearchWords) {

			dest := counter.Dests[0]

			for i := 1; i < len(counter.Dests); i++ {

				dest.Items = append(dest.Items, counter.Dests[i].Items...)
			}

			From(dest.Items).DistinctBy(func(arg1 interface{}) interface{} {
				item := arg1.(*IndexedTextItem)
				return fmt.Sprintf("%d-%d", item.RankingInfoEnum, item.ValueEnum)
			}).ToSlice(&dest.Items)

			finalDestinations = append(finalDestinations, dest)
		}
	}

	return finalDestinations
}

func (m *AutocompleteManager) MultiWordSearch_slow(search string) []*FoundDestination {

	searchWords := strings.Split(search, " ")

	uniqueSearchWords := map[string]int{}

	for _, searchWord := range searchWords {

		searchWord = strings.Trim(searchWord, " ")

		if len(searchWord) < 2 {
			continue
		}

		if _, ok := uniqueSearchWords[searchWord]; !ok {
			uniqueSearchWords[searchWord] = 0
		}
		uniqueSearchWords[searchWord]++
	}

	finalDestinationsIndex := map[int64]*struct {
		Dests   []*FoundDestination
		Counter int
	}{}

	var (
		wg   sync.WaitGroup
		lock sync.RWMutex
	)

	for searchWord, numOfInstances := range uniqueSearchWords {

		wg.Add(1)

		go func(searchWordLocal string, numOfInstancesLocal int) {
			defer wg.Done()

			t1 := time.Now()

			destinations := m.FindDestinations(searchWordLocal, numOfInstancesLocal)

			t2 := time.Now()

			fmt.Printf("ms %s %d %f \n", searchWordLocal, len(destinations), t2.Sub(t1).Seconds())

			lock.Lock()

			for _, destination := range destinations {

				if counter, ok := finalDestinationsIndex[destination.IndexedText.Id]; ok {
					counter.Counter++
					counter.Dests = append(counter.Dests, destination)
				} else {
					finalDestinationsIndex[destination.IndexedText.Id] = &struct {
						Dests   []*FoundDestination
						Counter int
					}{
						Dests:   []*FoundDestination{destination},
						Counter: 1,
					}
				}
			}

			lock.Unlock()
		}(searchWord, numOfInstances)
	}

	wg.Wait()

	finalDestinations := []*FoundDestination{}

	for _, counter := range finalDestinationsIndex {

		if counter.Counter == len(uniqueSearchWords) {

			dest := counter.Dests[0]

			for i := 1; i < len(counter.Dests); i++ {

				combined := append(dest.Items, counter.Dests[i].Items...)

				var result []*IndexedTextItem

				From(combined).DistinctBy(func(arg1 interface{}) interface{} {
					item := arg1.(*IndexedTextItem)
					return fmt.Sprintf("%d-%d", item.RankingInfoEnum, item.ValueEnum)
				}).ToSlice(&result)

				dest.Items = result
			}

			finalDestinations = append(finalDestinations, dest)
		}
	}

	return finalDestinations
}

type FoundDestination struct {
	IndexedText *IndexedText
	Items       []*IndexedTextItem

	TsRankCd    float64
	Score       float64
	Levenshtein int

	Prepared *PreparedDestination
}

type PreparedDestination struct {
	Id            int64   `json:"id"`
	English       string  `json:"destination"`
	Latitude      float32 `json:"latitude"`
	Longitude     float32 `json:"longitude"`
	EanHotelCount int     `json:"num_hotels"`
	DisplayType   string  `json:"category"`
	Levenshtein   int     `json:"levenshtein"`
	Score         float32 `json:"score"`
}

func (m *AutocompleteManager) FindDestinations(searchWord string, instances int) []*FoundDestination {

	if cacheItem, ok := m.CachedItems[fmt.Sprintf("%s-%d", searchWord, instances)]; ok {
		return cacheItem.Items
	}

	items := m.FindAllDestinationItems(searchWord, instances)

	destinationsUnique := map[int64]*FoundDestination{}
	destinations := []*FoundDestination{}

	for _, item := range items {
		if _, ok := destinationsUnique[item.IndexedText.Id]; !ok {
			destinationsUnique[item.IndexedText.Id] = &FoundDestination{IndexedText: item.IndexedText, Items: []*IndexedTextItem{}}
			destinations = append(destinations, destinationsUnique[item.IndexedText.Id])
		}

		destinationsUnique[item.IndexedText.Id].Items = append(destinationsUnique[item.IndexedText.Id].Items, item)
	}

	return destinations
}

func (m *AutocompleteManager) FindAllDestinationItems(searchWord string, instances int) []*IndexedTextItem {

	positions := make([]int, len(searchWord))

	for i := 0; i < len(positions); i++ {
		positions[i] = int(searchWord[i]) % maxPositions
	}

	pos := m.IndexedDestinations.FindPos(positions)
	items := pos.CollectItems()

	textItems := []*IndexedTextItem{}

	var (
		value          string
		valueEnum      int = 0
		instancesCount map[int64]int
	)

	if instances > 1 {
		instancesCount = map[int64]int{}
	}

	for _, item := range items {

		textItem := item.(*IndexedTextItem)

		if instances > 1 {
			if counter, ok := instancesCount[textItem.IndexedText.Id]; !ok {
				instancesCount[textItem.IndexedText.Id] = 0
			} else {
				if counter >= instances {
					continue
				}
			}
		}

		if textItem.ValueEnum != valueEnum {
			valueEnum = textItem.ValueEnum
			value = m.AllKeywordsDict[valueEnum]
		}

		if len(searchWord) <= len(value) && value[:len(searchWord)] == searchWord {

			if instances > 1 {
				instancesCount[textItem.IndexedText.Id]++
			}

			if instances == 1 || instancesCount[textItem.IndexedText.Id] == instances {
				textItems = append(textItems, item.(*IndexedTextItem))
			}
		}
	}

	return textItems
}

func (m *AutocompleteManager) CalculateScore(searchText, originalSearchText string, destination *FoundDestination) float64 {

	var score float64 = 0.0

	countryName := m.AllKeywordsDict[destination.IndexedText.CountryEnum]
	destinationText := m.AllKeywordsDict[destination.IndexedText.DestinationEnum]
	//city := m.AllKeywordsDict[destination.IndexedText.CityEnum]
	//airportCode := m.AirportCodeDict[destination.IndexedText.AirportCodeEnum]
	//state := m.CountryDict[destination.IndexedText.StateEnum]
	//destinationType := m.CountryDict[int(destination.IndexedText.TypeEnum)]

	//country := m.Countries[countryName]
	//countryCode := ""

	//if country != nil {
	//	countryCode = country.Code
	//}

	searchMatch := m.CheckSearchMatch(searchText, originalSearchText, destination)

	searchText = strings.ToLower(searchText)

	switch destination.IndexedText.TypeEnum {

	case m.DestTypeAreasEnum,
		m.DestTypeCitiesEnum,
		m.DestTypeCityNeighborsEnum,
		m.DestTypeNeighborhoodsEnum,
		m.DestTypeHighLevelRegionEnum,
		m.DestTypeCountryEnum,
		m.DestTypePOIEnum,
		m.DestTypeProvinceStateEnum:

		score = destination.TsRankCd

		if destination.IndexedText.TypeEnum == m.DestTypeCitiesEnum {

			score += float64(destination.IndexedText.NumOfHotels) / 200.0
		} else {

			score += float64(destination.IndexedText.NumOfHotels) / 100.0
		}

		score += float64(100-destination.Levenshtein) / 200.0

		if countryName == "Australia" {

			score += destination.TsRankCd*1.0 + 5.0
		}

		if destination.IndexedText.TypeEnum == m.DestTypeCountryEnum ||
			destination.IndexedText.TypeEnum == m.DestTypeHighLevelRegionEnum {

			score += 0.2
		}

		if destination.IndexedText.TypeEnum == m.DestTypeAreasEnum {

			score += 0.2
		}

	case m.DestTypeAirportsEnum:

		score = destination.TsRankCd

		score += float64(destination.IndexedText.NumOfHotels) / 300.0

		score += float64(100-destination.Levenshtein) / 200.0

		if searchText == strings.ToLower(fmt.Sprintf("%s %s", destinationText, "airport")) {

			score += 1.0
		}

		if countryName == "Australia" {
			score += 1.0
		}

	case m.DestTypeStationsEnum:

		score = destination.TsRankCd

		score += float64(destination.IndexedText.NumOfHotels) / 100.0

		score += float64(100-destination.Levenshtein) / 200.0

		if countryName == "Australia" {
			score += 1.0
		}

	case m.DestTypeHotelsEnum:

		score = destination.TsRankCd

		score += float64(100-destination.Levenshtein) / 200.0

		if countryName == "Australia" {
			score += 1.0
		}

	case m.DestTypeLandmarksEnum:

		score = destination.TsRankCd

		score += float64(destination.IndexedText.NumOfHotels) / 100.0

		score += float64(100-destination.Levenshtein) / 200.0

		if countryName == "Australia" {
			score += 1.0
		}

	default:
		panic("Wrong Destination Type")
	}

	if !searchMatch {
		//fmt.Printf("no match correction %d / %.5f / %.5f \n", destination.IndexedText.Id, score, score-100)
		score -= 100
	}

	return score
}

func GetStateAuStateAbbr(state string) string {

	stateLower := strings.ToLower(state)

	if strings.Contains(stateLower, strings.ToLower("New South Wales")) {
		return "NSW"
	} else if strings.Contains(stateLower, strings.ToLower("Queensland")) {
		return "QLD"
	} else if strings.Contains(stateLower, strings.ToLower("Victoria")) {
		return "VIC"
	} else if strings.Contains(stateLower, strings.ToLower("Western Australia")) {
		return "WA"
	} else if strings.Contains(stateLower, strings.ToLower("South Australia")) {
		return "SA"
	} else if strings.Contains(stateLower, strings.ToLower("Australian Capital Territory")) {
		return "ACT"
	} else if strings.Contains(stateLower, strings.ToLower("Tasmania")) {
		return "TAS"
	} else if strings.Contains(stateLower, strings.ToLower("Northern Territory")) {
		return "NT"
	}

	return state
}

func (m *AutocompleteManager) ApplyExceptions(adjustedSearchText, originalSearchText string) string {

	if strings.ToLower(adjustedSearchText) == "toki" && strings.ToLower(originalSearchText) == "toky" {
		return "toky"
	}

	if adjustedSearchText == "" || originalSearchText == "" {
		return adjustedSearchText
	}

	if strings.ToLower(adjustedSearchText[len(adjustedSearchText)-1:]) == "i" && strings.ToLower(originalSearchText[len(originalSearchText)-1:]) == "y" {
		return adjustedSearchText[:len(adjustedSearchText)-1] + "y"
	}

	return adjustedSearchText
}

func (m *AutocompleteManager) AdjustSearchText(searchText string, postgresAdjustment bool) string {

	searchText = roomresutils.MultiReplaceAll(
		strings.Trim(searchText, " "),
		[]string{"&", ",", ".", "-", "(", ")"},
		[]string{" ", " ", " ", " ", " ", " "},
	)

	searchText = strings.Trim(roomresutils.ReplaceRepeat(searchText, "  ", " "), " ")

	originalText := searchText

	searchText = strings.Replace(searchText, " ", ":*&", -1)
	searchText += ":*"

	autocompleteRepository := m.RepositoryFactory.CreateAutocompleteRepository()

	adjustedSearchText := searchText

	if postgresAdjustment {
		adjustedSearchText = autocompleteRepository.ToTsQuery("english", searchText)
	}

	adjustedSearchText = roomresutils.MultiReplaceAll(
		adjustedSearchText,
		[]string{"'", ":*", "&"},
		[]string{" ", " ", " "},
	)

	adjustedSearchText = roomresutils.ReplaceRepeat(adjustedSearchText, "  ", " ")

	return m.ApplyExceptions(strings.Trim(adjustedSearchText, " "), originalText)
}

func (m *AutocompleteManager) ListHotelAutocompletes(autocompleteId int64, searchText string, numHotels int) []*PreparedDestination {

	//t1 := time.Now()

	hotelIds := map[int]byte{}

	var wg sync.WaitGroup

	wg.Add(1)

	go func(autocompleteId int64) {

		defer wg.Done()

		autocompleteRepository := m.RepositoryFactory.CreateAutocompleteRepository()

		autocomplete := autocompleteRepository.Get(autocompleteId)

		for _, hotelId := range autocomplete.GetHotelIds() {
			hotelIdInt, err := strconv.Atoi(hotelId)
			if err == nil {
				if _, ok := hotelIds[hotelIdInt]; !ok {
					hotelIds[hotelIdInt] = 0
				}
			}
		}
	}(autocompleteId)

	foundDestinations := m.ListFoundDestinations(searchText)

	wg.Wait()

	if numHotels == 0 {
		numHotels = m.NumDisplayTypeResults[DisplayType_Hotels]
	}

	uniquePreparedDestinations := map[string]*PreparedDestination{}

	destinations := []*PreparedDestination{}

	for _, destination := range foundDestinations {

		if destination.IndexedText.TypeEnum != m.DestTypeHotelsEnum {
			continue
		}

		if _, ok := hotelIds[destination.IndexedText.HotelId]; !ok {
			continue
		}

		preparedDestination := m.PrepareDestination(destination)

		if len(destinations) == numHotels {
			continue
		}

		key := fmt.Sprintf("%s", strings.ToLower(preparedDestination.English))

		if _, ok := uniquePreparedDestinations[key]; !ok {
			uniquePreparedDestinations[key] = preparedDestination

			destinations = append(destinations, preparedDestination)
		}
	}

	//t2 := time.Now()

	//fmt.Printf("ListHotelAutocompletes %f \n", t2.Sub(t1).Seconds())

	return destinations
}

func (m *AutocompleteManager) DisplayTypeEnum(autocomplete *IndexedText) int {
	switch autocomplete.TypeEnum {
	case m.DestTypeAreasEnum,
		m.DestTypeCitiesEnum,
		m.DestTypeNeighborhoodsEnum,
		m.DestTypeCityNeighborsEnum,
		m.DestTypeHighLevelRegionEnum,
		m.DestTypeCountryEnum,
		m.DestTypePOIEnum,
		m.DestTypeProvinceStateEnum:
		return 1
	case m.DestTypeAirportsEnum, m.DestTypeStationsEnum:
		return 2
	case m.DestTypeHotelsEnum:
		return 3
	case m.DestTypeLandmarksEnum:
		return 4
	default:
		return 5
	}
}

func (m *AutocompleteManager) PrepareSingleLetterHotelSearchKeyword(searchText string) string {

	searchText = strings.Trim(roomresutils.ReplaceRepeat(searchText, "  ", " "), " ")
	searchText = roomresutils.MultiReplace(searchText, " ", "#")

	return strings.ToLower(searchText)
}

func (m *AutocompleteManager) MultiWordSearchSingleLetterHotels(searchText string) []*FoundDestination {

	searchText = m.PrepareSingleLetterHotelSearchKeyword(searchText)

	var singleLetter = false

	for _, item := range strings.Split(searchText, "#") {
		if len(item) == 1 {
			singleLetter = true
			break
		}
	}

	if singleLetter {
		return m.MultiWordSearch(searchText)
	}

	return []*FoundDestination{}
}

func (m *AutocompleteManager) ListFoundDestinations(searchText string) []*FoundDestination {

	//t1 := time.Now()

	foundDestinations := m.MultiWordSearchSingleLetterHotels(searchText)

	//fmt.Printf("original:  %s\n", searchText)
	originalSearchText := m.AdjustSearchText(searchText, false)
	searchText = m.AdjustSearchText(searchText, true)
	//fmt.Printf("after:  %s\n", searchText)

	if len(foundDestinations) == 0 {

		foundDestinations = m.MultiWordSearch(searchText)
	}

	for _, destination := range foundDestinations {

		queryItems := strings.Split(searchText, " ")
		tokens := []string{}
		tokenRanks := []string{}

		for _, item := range destination.Items {

			tokens = append(tokens, m.AllKeywordsDict[item.ValueEnum])
			tokenRanks = append(tokenRanks, m.AllKeywordsDict[item.RankingInfoEnum])
		}

		destination.TsRankCd = tsRankCd(tokens, tokenRanks, queryItems)
		destination.Levenshtein = levenshtein.ComputeDistance(
			searchText,
			fmt.Sprintf("%s %s", m.AllKeywordsDict[destination.IndexedText.DestinationEnum], m.AllKeywordsDict[destination.IndexedText.CityEnum]),
		)
		destination.Score = m.CalculateScore(searchText, originalSearchText, destination)
	}

	From(foundDestinations).Sort(func(i interface{}, j interface{}) bool {

		destA := i.(*FoundDestination)
		destB := j.(*FoundDestination)

		if destA.Score == destB.Score {

			if destA.IndexedText.NumOfHotels == destB.IndexedText.NumOfHotels {

				return destA.Levenshtein < destB.Levenshtein

			} else {

				return destA.IndexedText.NumOfHotels > destB.IndexedText.NumOfHotels
			}
		} else {

			return destA.Score > destB.Score
		}

	}).ToSlice(&foundDestinations)

	//t2 := time.Now()

	//fmt.Printf("ListFoundDestinations %f \n", t2.Sub(t1).Seconds())

	return foundDestinations
}

func (m *AutocompleteManager) ListAutocompletes(searchText string, numberRecords map[string]int) []*PreparedDestination {

	foundDestinations := m.ListFoundDestinations(searchText)

	numberRecordsLocal := map[string]int{}

	for recordType, defaultNum := range m.NumDisplayTypeResults {

		numberRecordsLocal[recordType] = defaultNum

		if numberRecords != nil {
			if num, ok := numberRecords[recordType]; ok {
				numberRecordsLocal[recordType] = num
			}
		}
	}

	uniquePreparedDestinations := map[string]*PreparedDestination{}

	destinationsPerDisplayType := map[string]*struct{ Dests []*PreparedDestination }{}

	displayedFoundDestinations := []*FoundDestination{}

	for _, destination := range foundDestinations {

		preparedDestination := m.PrepareDestination(destination)

		if _, ok := destinationsPerDisplayType[preparedDestination.DisplayType]; !ok {

			destinationsPerDisplayType[preparedDestination.DisplayType] = &struct{ Dests []*PreparedDestination }{Dests: []*PreparedDestination{}}
		}

		if len(destinationsPerDisplayType[preparedDestination.DisplayType].Dests) == numberRecordsLocal[preparedDestination.DisplayType] {
			continue
		}

		key := fmt.Sprintf("%s-%s", preparedDestination.DisplayType, strings.ToLower(preparedDestination.English))

		if _, ok := uniquePreparedDestinations[key]; !ok {
			uniquePreparedDestinations[key] = preparedDestination

			destinationsPerDisplayType[preparedDestination.DisplayType].Dests = append(destinationsPerDisplayType[preparedDestination.DisplayType].Dests, preparedDestination)

			displayedFoundDestinations = append(displayedFoundDestinations, destination)
		}
	}

	preparedDestinations := []*PreparedDestination{}

	if dests, ok := destinationsPerDisplayType[DisplayType_CitiesAreas]; ok {
		preparedDestinations = append(preparedDestinations, dests.Dests...)
	}

	{
		airportDests := []*PreparedDestination{}
		if dests, ok := destinationsPerDisplayType[DisplayType_Airports]; ok {
			airportDests = append(airportDests, dests.Dests...)
		}

		stationDests := []*PreparedDestination{}
		if dests, ok := destinationsPerDisplayType[DisplayType_Stations]; ok {
			stationDests = append(stationDests, dests.Dests...)
		}

		airportsToAllocate := 2
		maxAirports := m.NumDisplayTypeResults[DisplayType_Airports]

		if len(stationDests) < maxAirports-airportsToAllocate {
			airportsToAllocate = maxAirports - len(stationDests)
		}

		allocatedRecs := 0
		for _, dest := range airportDests {

			if airportsToAllocate > allocatedRecs {

				preparedDestinations = append(preparedDestinations, dest)
				allocatedRecs++
			}
		}

		for _, dest := range stationDests {

			if allocatedRecs < maxAirports {

				dest.DisplayType = DisplayType_Airports
				preparedDestinations = append(preparedDestinations, dest)
				allocatedRecs++
			}
		}
	}

	if dests, ok := destinationsPerDisplayType[DisplayType_Hotels]; ok {
		preparedDestinations = append(preparedDestinations, dests.Dests...)
	}

	if dests, ok := destinationsPerDisplayType[DisplayType_Landmarks]; ok {
		preparedDestinations = append(preparedDestinations, dests.Dests...)
	}

	producedPOis := m.ProducePOIs(displayedFoundDestinations)

	if len(producedPOis) > 0 {

		if numPOIsToDisplay, ok := numberRecordsLocal[DisplayType_POI]; ok {

			if len(producedPOis) > numPOIsToDisplay {
				producedPOis = producedPOis[:numPOIsToDisplay]
			}
		}

		destinationsPerDisplayType[DisplayType_POI] = &struct{ Dests []*PreparedDestination }{Dests: producedPOis}
	}

	if dests, ok := destinationsPerDisplayType[DisplayType_POI]; ok {
		preparedDestinations = append(preparedDestinations, dests.Dests...)
	}

	return preparedDestinations
}
