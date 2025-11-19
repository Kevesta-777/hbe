package autocomplete

import (
	"math"
	"strconv"
	"strings"

	. "github.com/ahmetb/go-linq"
)

func tsRankCd_new(tokens []string, tokenRanks []string, queryItems []string) float64 {

	//fmt.Printf("tokens: %v \n", tokens)
	//fmt.Printf("tokenRanks: %v \n", tokenRanks)
	//fmt.Printf("queryItems: %v \n", queryItems)

	const basicRank float64 = 0.0909091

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

	var rankLevel int = math.MaxInt32

	ranks := make([][]*Rank, len(foundIndexes))
	words := []*Word{}

	for i, index := range foundIndexes {

		ranks[i] = parseRanks(tokenRanks[index])

		if len(ranks[i]) > rankLevel {
			rankLevel = len(ranks[i])
		}

		for _, rank := range ranks[i] {

			word := &Word{
				WordIndex: rank.Pos,
				ItemIndex: index,
			}
			words = append(words, word)
		}
	}

	if rankLevel == 0 {
		return 0.0
	}

	From(words).Sort(func(i interface{}, j interface{}) bool {
		return i.(*Word).WordIndex < j.(*Word).WordIndex
	}).ToSlice(&words)

	counter := 0

	for i, word := range words {

		if i < len(words)-1 {

			d := words[i+1].WordIndex

			if word.WordIndex < d+1 {
				counter += d - word.WordIndex - 1
			}
		}
	}

	rankValue := basicRank * float64(rankLevel) / (1.0 + basicRank*float64(rankLevel) + float64(counter))

	return rankValue
}

type Word struct {
	WordIndex int
	ItemIndex int
}

func parseRanks_new(rankString string) []*Rank {

	ranks := []*Rank{}

	for _, item := range strings.Split(rankString, ",") {

		item = strings.Trim(item, " ")

		pos, err := strconv.Atoi(item)

		if err != nil {
			panic("Wrong rank " + item)
		}

		rank := &Rank{
			Pos:    pos,
			Weight: 0,
		}

		ranks = append(ranks, rank)
	}

	return ranks
}
