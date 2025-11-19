package attraction

import (
	"roomres/model"
	"strings"
)

func (m *AttractionAction) CheckLanguages(languages []*model.Language) bool {

	if len(languages) == 0 {
		return true
	}

	for _, language := range languages {

		if strings.ToUpper(language.Code) == "ENG" {
			return true
		}
	}

	return false
}

func (m *AttractionAction) CheckAttractionName(rateName string) bool {

	for _, language := range nonEnLanguages {

		if strings.Contains(rateName, language) {

			return false
		}
	}

	return true
}

var (
	nonEnLanguages = []string{
		//"English",
		"Chinese",
		"Hindi",
		"Spanish",
		"French",
		"Arabic",
		"Bengali",
		"Russian",
		"Portuguese",
		"Indonesian",
		"Urdu",
		"German",
		"Japanese",
		"Swahili",
		"Telugu",
		"Marathi",
		"Tamil",
		"Turkish",
		"Korean",
		"Vietnamese",
		"Italian",
		"Thai",
		"Javanese",
		"Gujarati",
		"Persian",
		"Punjabi",
		"Polish",
		"Yoruba",
		"Sindhi",
		"Igbo",
		"Sinhala",
		"Azerbaijani",
		"Oromo",
		"Maithili",
		"Uzbek",
		"Amharic",
		"Fula",
		"Kurdish",
		"Malayalam",
		"Yoruba",
		"Igbo",
		"Malagasy",
		"Romanian",
		"Dutch",
		"Yiddish",
		"Nepali",
		"Sudanese",
		"Gan",
		"Sundanese",
		"Northern Uzbek",
		"Rundi",
		"Haitian Creole",
	}
)
