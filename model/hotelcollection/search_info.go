package hotelcollection

type SearchInfo struct {
	Container *SearchInfoContainer `json:"c"`
}

type SearchInfoContainer struct {
	StatsItems []*SearchInfoStats `json:"si"`
}

func (m *SearchInfoContainer) Find(profileId int) *SearchInfoStats {

	for _, item := range m.StatsItems {

		if item.ProfileId == profileId {

			return item
		}
	}

	return nil
}

type SearchInfoStats struct {
	ProfileId int `json:"pId"`

	NumTimesBooked         int     `json:"numTb"`
	Revenue                float64 `json:"rev"`
	NumAgentsBooked        int     `json:"numAb"`
	NumTimesDraftConfirmed int     `json:"numTdc"`
	NumTimesDraftAll       int     `json:"numTda"`
}
