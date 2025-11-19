package restel

type RestelSettings struct {
	BaseEndPoint      string `json:"BaseEndPoint"`
	UserCode          string `json:"UserCode"`
	UserPassword      string `json:"UserPassword"`
	Client            string `json:"Client"`
	AccessCode        string `json:"AccessCode"`
	AgencyAffiliation string `json:"AgencyAffiliation"`
	AgencyUserCode    string `json:"AgencyUserCode"`

	HotelsPerBatch  int `json:"HotelsPerBatch"`
	NumberOfThreads int `json:"NumberOfThreads"`
	SmartTimeout    int `json:"SmartTimeout"`

	ProfileCurrency  string `json:"ProfileCurrency"`
	ProfileCountry   string `json:"ProfileCountry"`
	GuestNationality string `json:"GuestNationality"`
}
