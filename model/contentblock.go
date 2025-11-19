package model

import "time"

type Contentblock struct {
	Id                 int       `json:"id,omitempty"`
	ProfileId          int       `json:"profileId,omitempty"`
	AffiliateProfileId int       `json:"affiliateProfileId,omitempty"`
	ImageUrl           string    `json:"imageUrl"`
	DestinationUrl     string    `json:"destinationUrl"`
	Title              string    `json:"title"`
	OrderIndex         int       `json:"orderIndex"`
	CreatedAt          time.Time `json:"createdAt,omitempty"`
	UpdatedAt          time.Time `json:"updatedAt,omitempty"`

	Profilename       string              `json:"profilename,omitempty" gorm:"column:-"`
	AffilateProfile   string              `json:"affilateprofile,omitempty" gorm:"column:-"`
	NumBlocks         string              `json:"numBlocks"`
	ContentblockItems []*ContentblockItem `json:"items"`
}

// ContentblockPage struct
type ContentblockPage struct {
	Total            int             `json:"total"`
	Offset           int             `json:"offset"`
	PageSize         int             `json:"pageSize"`
	ContentblockList []*Contentblock `json:"contentblockList"`
}

// ContentblockFilter struct
type ContentblockFilter struct {
	ProfileId          int `json:"profileId"`
	AffiliateProfileId int `json:"affiliateProfileId"`
}

type ContentblockSearch struct {
	Query  string              `json:"query"`
	Limit  int                 `json:"limit"`
	Offset int                 `json:"offset"`
	Filter *ContentblockFilter `json:"filter"`
}

type ContentblockItem struct {
	Id                   int       `json:"id,omitempty"`
	ContentblockId       int       `json:"contentblockId,omitempty"`
	ContentblockAdId     int       `json:"contentblockAdId,omitempty"`
	ContentblockItemType int       `json:"contentblockitemType,omitempty"`
	ImageUrl             string    `json:"imageUrl"`
	DestinationUrl       string    `json:"destinationUrl"`
	Title                string    `json:"title"`
	OrderIndex           int       `json:"orderIndex"`
	CreatedAt            time.Time `json:"createdAt,omitempty"`
	UpdatedAt            time.Time `json:"updatedAt,omitempty"`

	AdTitle                  string `json:"adTitle"`
	AdMessage                string `json:"adMessage"`
	AdImageUrl               string `json:"adImageUrl"`
	AdDestinationUrl         string `json:"adDestinationUrl"`
	ContentblockItemTypeName string `json:"contentblockitemTypeName"`
}

// ContentblockAdFilter struct
type ContentblockAdFilter struct {
	AdType int    `adType:"title"`
	Title  string `json:"title"`
}

type ContentblockAdSearch struct {
	Query  string                `json:"query"`
	Limit  int                   `json:"limit"`
	Offset int                   `json:"offset"`
	Filter *ContentblockAdFilter `json:"filter"`
}

type ContentblockAd struct {
	Id             int       `json:"id,omitempty"`
	ImageUrl       string    `json:"imageUrl"`
	DestinationUrl string    `json:"destinationUrl"`
	Title          string    `json:"title"`
	Message        string    `json:"message"`
	AdType         int       `json:"adType"`
	CreatedAt      time.Time `json:"createdAt,omitempty"`
	UpdatedAt      time.Time `json:"updatedAt,omitempty"`
}

// ContentblockAdPage struct
type ContentblockAdPage struct {
	Total              int               `json:"total"`
	Offset             int               `json:"offset"`
	PageSize           int               `json:"pageSize"`
	ContentblockAdList []*ContentblockAd `json:"contentblockAdList"`
}

type ContentblockIsExist struct {
	Id                 int `json:"id"`
	ProfileId          int `json:"profileId"`
	AffiliateProfileId int `json:"affiliateProfileId"`
}

type ContentblockAdReportRequest struct {
	ContentblockAdId int `json:"contentblockAdId"`
}

type ContentblockAdReport struct {
	UserId        int    `json:"userId"`
	EventTypeId   int    `json:"eventTypeId"`
	UserFirstname string `json:"userFirstname"`
	UserLastname  string `json:"userLastname"`
	Counts        int    `json:"counts"`
}

// contentblockitem type
type ContentblockItemType struct {
	Id        int    `json:"id,omitempty"`
	Name      string `json:"name"`
	AdType    int    `json:"adType"`
	SortIndex int    `json:"sortIndex"`
}
type ContentblockItemTypeFilter struct {
	AdType int `json:"adType"`
}

type ContentblockItemTypeSearch struct {
	Query  string                      `json:"query"`
	Limit  int                         `json:"limit"`
	Offset int                         `json:"offset"`
	Filter *ContentblockItemTypeFilter `json:"filter"`
}
