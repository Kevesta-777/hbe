package utils

import "fmt"

func CheckHeaderNames(searchedHeaderNames []string, indexedHeaderNames map[string]int) []string {

	missingHeaders := []string{}

	for _, name := range searchedHeaderNames {

		if _, ok := indexedHeaderNames[name]; !ok {
			missingHeaders = append(missingHeaders, name)
		}
	}

	return missingHeaders
}

func GetIndexedHeaderNames(rows [][]string) map[string]int {

	indexedHeaders := map[string]int{}

	for i, row := range rows {
		if i == 0 {
			for j, column := range row {
				if _, ok := indexedHeaders[column]; !ok {
					indexedHeaders[column] = j
				}
			}
		}
		break
	}

	return indexedHeaders
}

func GetIndexByHeaderName(name string, rows [][]string) int {
	var index int
	for i, row := range rows {
		if i == 0 {
			for j, colCell := range row {
				if colCell == name {
					index = j
				}
			}
		} else {
			break
		}
	}
	return index
}

func GetExcelIndex(columnIndex string, rowIndex int) string {
	return fmt.Sprintf("%s%d", columnIndex, rowIndex)
}
