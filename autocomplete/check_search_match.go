package autocomplete

import (
	"fmt"
	"strings"
)

func (m *AutocompleteManager) CheckSearchMatch(searchText, originalSearchText string, destination *FoundDestination) bool {

	searchText = strings.ToLower(searchText)
	originalSearchText = strings.ToLower(originalSearchText)

	searchTextItems := strings.Split(searchText, " ")
	originalSearchTextItems := strings.Split(originalSearchText, " ")

	if len(searchTextItems) != len(originalSearchTextItems) {
		fmt.Printf("does not match [%s] <-> [%s] \n", searchText, originalSearchText)
		return true
	}

	for _, item := range destination.Items {

		for i, textItem := range originalSearchTextItems {

			if keyword, ok := m.AllKeywordsDict[item.ValueEnum]; ok {

				if keyword == textItem && keyword != searchTextItems[i] {

					//fmt.Printf("match [%s] <-> [%s] / %s \n", searchText, originalSearchText,  keyword)

					return true
				}
			}
		}
	}

	return false
}
