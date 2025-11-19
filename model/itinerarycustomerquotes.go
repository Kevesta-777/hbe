package model

type RequestItineraryCustomerQuotes struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	Query      string `json:"query"`
	Limit      int    `json:"limit"`
	Offset     int    `json:"offset"`
	SearchType int    `json:"searchType"`
}

type ResponseItineraryCustomerQuotes struct {
	Quotes       []*ItineraryQuoteSearchResponse `json:"quotes"`
	TotalCount   int                             `json:"totalCount"`
	Offset       int                             `json:"offset"`
	ItemsPerPage int                             `json:"itemsPerPage"`

	SocialNetworkSetting *SocialNetworkSetting `json:"socialNetworkSetting"`
}

type ItineraryQuoteSearchResponse struct {
	Id               int     `json:"id"`
	Guid             string  `json:"guid"`
	CustomerLikes    int     `json:"customerLikes"`
	CustomerViews    int     `json:"customerViews"`
	ItineraryId      int     `json:"itineraryId"`
	ItineraryCode    string  `json:"itineraryCode"`
	ItineraryName    string  `json:"itineraryName"`
	CustomerName     string  `json:"customerName"`
	Total            float32 `json:"total"`
	TotalPriceQuoted string  `json:"totalPriceQuoted"`
	EditInputs       string  `json:"editInputs"`
	AgencyName       string  `json:"agencyName"`
	PackageName      string  `json:"packageName"`
	ItineraryStatus  string  `json:"itineraryStatus"`
}

type RequestUpdateQuota struct {
	AgencyId   int    `json:"agencyId"`
	UserId     int    `json:"userId"`
	QuotaId    int    `json:"quotaId"`
	AgencyLogo string `json:"agencyLogo"`
}
