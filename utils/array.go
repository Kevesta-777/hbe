package utils

import (
	"strconv"
	"strings"
)

func DistinctStrings(items []string) []string {

	distinctStrings := map[string]string{}

	for _, item := range items {
		distinctStrings[item] = item
	}

	distinctArray := []string{}

	for _, value := range distinctStrings {
		distinctArray = append(distinctArray, value)
	}

	return distinctArray
}

func SplitIntoInts(values string, separator string) []int {

	intValues := []int{}

	for _, value := range strings.Split(values, separator) {

		intValue, err := strconv.Atoi(value)

		if err == nil {
			intValues = append(intValues, intValue)
		}
	}

	return intValues
}
