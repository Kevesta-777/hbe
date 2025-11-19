package utils

import (
	"sort"
	"strconv"
	"strings"
)

const (
	StrategyGroup_Separator = "-"
)

func EncodeStrategyGroups(ids []int) string {

	sort.Ints(ids)

	idsStr := []string{}
	for _, value := range ids {
		if value == 0 {
			continue
		}
		idsStr = append(idsStr, strconv.Itoa(value))
	}

	return strings.Join(idsStr, StrategyGroup_Separator)
}

func DecodeStrategyGroups(value string) []int {

	idsStr := strings.Split(value, StrategyGroup_Separator)

	ids := []int{}

	for _, idStr := range idsStr {

		id, err := strconv.Atoi(idStr)

		if err == nil {
			ids = append(ids, id)
		}
	}

	return ids
}
