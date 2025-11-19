package autocomplete

import "strings"

type IndexedText struct {
	Id int64

	StateEnum       int
	CityEnum        int
	CountryEnum     int
	AirportCodeEnum int
	AirportNameEnum int
	DestinationEnum int
	TypeEnum        int

	NumOfHotels int
	Lat         float32
	Lon         float32

	HotelId int

	Items []*IndexedTextItem

	RelatedInfo *RelatedAutocompleteInfo
}

func NewIndexText(textValue string, destinationTokenTmp map[string]int, destinationToken map[int]string, rankingInfo map[string]int) *IndexedText {

	indexedText := &IndexedText{Items: []*IndexedTextItem{}}

	items := strings.Split(textValue, " ")

	for _, item := range items {

		itemValues := strings.Split(item, ":")

		if len(itemValues) != 2 || itemValues[1] == "" {
			return nil
		}

		indexedTextItem := &IndexedTextItem{
			IndexedText: indexedText,
		}

		var (
			id int
			ok bool
		)

		value1 := strings.Replace(itemValues[0], "'", "", -1)

		if id, ok = destinationTokenTmp[value1]; !ok {

			id = len(destinationTokenTmp) + 1
			destinationTokenTmp[value1] = id
			destinationToken[id] = value1
		}

		indexedTextItem.ValueEnum = id

		value2 := itemValues[1]

		if id, ok = rankingInfo[value2]; !ok {

			id = len(rankingInfo) + 1
			rankingInfo[value2] = id
		}

		indexedTextItem.RankingInfoEnum = id

		indexedText.Items = append(indexedText.Items, indexedTextItem)
	}

	return indexedText
}

type IndexedTextItem struct {
	IndexedText *IndexedText

	ValueEnum       int
	RankingInfoEnum int

	//Value       string
	//RankingInfo string
}

func (m *IndexedTextItem) Check(value interface{}) bool {
	return true //value.(string) == m.Value
}
