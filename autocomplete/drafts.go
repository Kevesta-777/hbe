package autocomplete

import (
	"fmt"
	"strings"
	"time"

	"github.com/agnivade/levenshtein"
	. "github.com/ahmetb/go-linq"
)

func (m *AutocompleteManager) ListFoundDestinations_old(searchText string) []*FoundDestination {

	t1 := time.Now()

	fmt.Printf("original:  %s\n", searchText)
	searchText = m.AdjustSearchText(searchText, true)
	fmt.Printf("after:  %s\n", searchText)

	foundDestinations := m.MultiWordSearch(searchText)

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
		destination.Score = m.CalculateScore(searchText, searchText, destination)
	}

	From(foundDestinations).Sort(func(i interface{}, j interface{}) bool {

		destA := i.(*FoundDestination)
		destB := j.(*FoundDestination)

		return destA.Score > destB.Score

	}).ToSlice(&foundDestinations)

	t2 := time.Now()

	fmt.Printf("ListFoundDestinations %f \n", t2.Sub(t1).Seconds())

	return foundDestinations
}

func (m *AutocompleteManager) CalculateScore_old(searchText string, destination *FoundDestination) float64 {

	var score float64 = 0.0

	countryName := m.AllKeywordsDict[destination.IndexedText.CountryEnum]
	destinationText := m.AllKeywordsDict[destination.IndexedText.DestinationEnum]
	//airportCode := m.AirportCodeDict[destination.IndexedText.AirportCodeEnum]
	//state := m.CountryDict[destination.IndexedText.StateEnum]
	//destinationType := m.CountryDict[int(destination.IndexedText.TypeEnum)]

	country := m.Countries[countryName]
	countryCode := ""

	if country != nil {
		countryCode = country.Code
	}

	searchText = strings.ToLower(searchText)

	switch int(destination.IndexedText.TypeEnum) {

	case m.DestTypeAreasEnum,
		m.DestTypeCitiesEnum,
		m.DestTypeNeighborhoodsEnum,
		m.DestTypeHighLevelRegionEnum,
		m.DestTypeCountryEnum,
		m.DestTypePOIEnum,
		m.DestTypeProvinceStateEnum:

		if searchText == strings.ToLower(destinationText) ||
			searchText == fmt.Sprintf("%s %s", strings.ToLower(destinationText), strings.ToLower(countryName)) ||
			searchText == fmt.Sprintf("%s %s", strings.ToLower(destinationText), strings.ToLower(countryCode)) {

			score = destination.TsRankCd * 4.0

		} else if countryName == "Australia" {

			score = destination.TsRankCd * 2.0

		} else {

			score = destination.TsRankCd
		}

		if int(destination.IndexedText.TypeEnum) == m.DestTypeAreasEnum || int(destination.IndexedText.TypeEnum) == m.DestTypeCountryEnum {
			score += 1.0
		} else if int(destination.IndexedText.TypeEnum) == m.DestTypePOIEnum {
			score -= 1.0
		}

	case m.DestTypeAirportsEnum:

		if countryName == "Australia" {
			score = destination.TsRankCd * 2
		} else {
			score = destination.TsRankCd
		}

	case m.DestTypeHotelsEnum:

		if countryName == "Australia" {
			score = destination.TsRankCd * 2
		} else {
			score = destination.TsRankCd
		}

	case m.DestTypeLandmarksEnum:

		if countryName == "Australia" {
			score = destination.TsRankCd * 2
		} else {
			score = destination.TsRankCd
		}

	default:
		panic("Wrong Destination Type")
	}

	return score
}
