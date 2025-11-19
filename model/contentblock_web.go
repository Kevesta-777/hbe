package model

type ContentBlockRequest struct {
	AgencyId             int `json:"agencyId"`
	UserId               int `json:"userId"`
	AffiliateProfileId   int `json:"affiliateProfileId"`
	ContentblockItemType int `json:"contentblockItemType"`
	ProfileId            int `json:"profileId"`
}

type ContentBlockResponse struct {
	ContentBlockItems []*ContentBlockItem `json:"contentBlockItems"`
}

type ContentBlockItem struct {
	ContentBlockId           int    `json:"contentBlockId"`
	ContentBlockItemId       int    `json:"contentBlockItemId"`
	ContentBlockAdId         int    `json:"contentBlockAdId"`
	ImageUrl                 string `json:"imageUrl"`
	DestinationUrl           string `json:"destinationUrl"`
	Title                    string `json:"title"`
	Message                  string `json:"message"`
	OrderIndex               int    `json:"orderIndex"`
	AdType                   int    `json:"adType"`
	ContentblockItemTypeName string `json:"contentblockitemTypeName"`
}
