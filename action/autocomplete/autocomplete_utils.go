package autocomplete

import (
	"fmt"
	"roomres/utils"
	"strings"
)

func (m *AutocompleteAction) ApplyExceptions(adjustedSearchText, originalSearchText string) string {

	/*if strings.ToLower(adjustedSearchText) == "toki" && strings.ToLower(originalSearchText) == "toky" {
		return "toky"
	}*/

	if adjustedSearchText == "" || originalSearchText == "" {
		return adjustedSearchText
	}

	if strings.ToLower(adjustedSearchText[len(adjustedSearchText)-1:]) == "i" && strings.ToLower(originalSearchText[len(originalSearchText)-1:]) == "y" {
		//return adjustedSearchText[:len(adjustedSearchText)-1] + "y"
		return adjustedSearchText[:len(adjustedSearchText)-1]
	}

	return adjustedSearchText
}


func (m *AutocompleteAction) AdjustSearchText(searchText string) string {

	searchText = utils.MultiReplaceAll(
		strings.Trim(searchText, " "),
		[]string{"&", ",", ".", "-", "(", ")"},
		[]string{" ", " ", " ", " ", " ", " "},
	)

	searchText = strings.Trim(utils.ReplaceRepeat(searchText, "  ", " "), " ")

	originalText := searchText

	searchText = strings.Replace(searchText, " ", ":*&", -1)
	searchText += ":*"

	adjustedSearchText := m.AutocompleteRepository.ToTsQuery("english", searchText)

	adjustedSearchText = utils.MultiReplaceAll(
		adjustedSearchText,
		[]string{"'", ":*", "&"},
		[]string{" ", " ", " "},
	)

	adjustedSearchText = strings.Trim(utils.ReplaceRepeat(adjustedSearchText, "  ", " "), " ")

	adjustedSearchTextItems := strings.Split(adjustedSearchText, " ")
	originalTextItems := strings.Split(originalText, " ")

	for k := range adjustedSearchTextItems {

		if len(originalTextItems) > k {

			adjustedSearchTextItems[k] = m.ApplyExceptions(adjustedSearchTextItems[k], originalTextItems[k])

			fmt.Println(adjustedSearchTextItems, originalTextItems)
		}

	}

	adjustedSearchTextWithExceptions := strings.Join(adjustedSearchTextItems, " ")

	fmt.Println(adjustedSearchTextWithExceptions)

	return adjustedSearchTextWithExceptions
}

