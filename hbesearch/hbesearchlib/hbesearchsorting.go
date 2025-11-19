package hbesearchlib

import (
	"encoding/json"
	"fmt"
	"os"
)

const (
	DefaultRoomResAffiliateProfileId int = 1
)

type ProfileSortingWeight struct {
	ProfileId          int `json:"ProfileId"`
	AffiliateProfileId int `json:"AffiliateProfileId"`

	TripAdvisorRating              float32 `json:"TripAdvisorRating"`
	NetOtaRateDiff                 float32 `json:"NetOtaRateDiff"`
	NetOtaRateDiffPercentage       float32 `json:"NetOtaRateDiffPercentage"`
	NetOtaCommissionDiff           float32 `json:"NetOtaCommissionDiff"`
	NetOtaCommissionDiffPercentage float32 `json:"NetOtaCommissionDiffPercentage"`
	NetPkgRateDiffPercentage       float32 `json:"NetPkgRateDiffPercentage"`
}

type ProfileSortingWeightItems struct {
	Items []*ProfileSortingWeight `json:"Items"`
}

type SortingWeights struct {
	//ProfileSortingWeights map[int]*ProfileSortingWeight

	WeightItems []*ProfileSortingWeight
}

func (m *SortingWeights) GetItem(profileId, affiliateProfileId int) *ProfileSortingWeight {

	for _, v := range m.WeightItems {

		if v.ProfileId == profileId && v.AffiliateProfileId == affiliateProfileId {
			return v
		}
	}

	return nil
}

func (m *SortingWeights) GetItemUseDefaultRoomRes(profileId, affiliateProfileId int) *ProfileSortingWeight {

	return m.GetItemUseDefault(profileId, affiliateProfileId, DefaultRoomResAffiliateProfileId)
}


func (m *SortingWeights) GetItemUseDefault(profileId, affiliateProfileId, defaultAffiliateProfileId int) *ProfileSortingWeight {

	item := m.GetItem(profileId, affiliateProfileId)

	if item == nil {
		item = m.GetItem(profileId, defaultAffiliateProfileId)
	}

	//fmt.Printf("GetItemUseDefault :  %v %d %d %d \n", *item, profileId, affiliateProfileId, defaultAffiliateProfileId)

	return item
}

func NewProfileSortingWeightsDefault() *ProfileSortingWeight {
	return &ProfileSortingWeight{
		TripAdvisorRating:              1,
		NetOtaRateDiff:                 1,
		NetOtaRateDiffPercentage:       1,
		NetOtaCommissionDiff:           1,
		NetOtaCommissionDiffPercentage: 1,
	}
}

func NewSortingWeights() *SortingWeights {
	return &SortingWeights{
		/*ProfileSortingWeights: map[int]*ProfileSortingWeight{
			1: NewProfileSortingWeightsDefault(),
		},*/
	}
}

func NewSortingWeightsWithDefaults() *SortingWeights {

	sortingWeights := NewSortingWeights()

	var weightItems ProfileSortingWeightItems

	err := json.Unmarshal([]byte(os.Getenv("HBE_SORTING_WEIGHTS_JSON")), &weightItems)

	if err != nil {
		panic(err)
	}

	fmt.Printf("weightItems :  %v \n", weightItems)

	sortingWeights.WeightItems = weightItems.Items

	return sortingWeights
}

/*
func NewSortingWeightsWithDefaults_Old() *SortingWeights {

	sortingWeights := NewSortingWeights()

	for _, weight := range strings.Split(os.Getenv("HBE_SORTING_WEIGHTS"), "|") {

		nameValue := strings.Split(weight, ":")

		if len(nameValue) < 3 {
			panic("Wrong HBE_SORTING_WEIGHTS supplied.")
		}

		profileId, err1 := strconv.Atoi(nameValue[0])
		if err1 != nil {
			panic(err1)
		}

		name := nameValue[1]

		value, err2 := strconv.Atoi(nameValue[2])
		if err2 != nil {
			panic(err2)
		}

		if _, ok := sortingWeights.ProfileSortingWeights[profileId]; !ok {
			sortingWeights.ProfileSortingWeights[profileId] = NewProfileSortingWeightsDefault()
		}

		switch strings.ToUpper(name) {
		case "TRIPADVISORRATING":
			sortingWeights.ProfileSortingWeights[profileId].TripAdvisorRating = float32(value)
		case "NETOTARATEDIFF":
			sortingWeights.ProfileSortingWeights[profileId].NetOtaRateDiff = float32(value)
		case "NETOTARATEDIFFPERCENTAGE":
			sortingWeights.ProfileSortingWeights[profileId].NetOtaRateDiffPercentage = float32(value)
		case "NETOTACOMMISSIONDIFF":
			sortingWeights.ProfileSortingWeights[profileId].NetOtaCommissionDiff = float32(value)
		case "NETOTACOMMISSIONDIFFPERCENTAGE":
			sortingWeights.ProfileSortingWeights[profileId].NetOtaCommissionDiffPercentage = float32(value)
		case "NETPKGRATEDIFFPERCENTAGE":
			sortingWeights.ProfileSortingWeights[profileId].NetPkgRateDiffPercentage = float32(value)
		}
	}

	return sortingWeights
}
*/