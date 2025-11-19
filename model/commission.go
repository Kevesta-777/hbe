package model

import "time"

type Commission struct {
	ProviderId         int       `json:"providerId,omitempty"`
	ProfileId          int       `json:"profileId,omitempty"`
	AffiliateProfileId int       `json:"affiliateProfileId,omitempty"`
	CountryCode        string    `json:"countryCode,omitempty"`
	AgencyId           int       `json:"agencyId,omitempty"`
	BaseMargin         float32   `json:"baseMargin,omitempty"`
	UserMargin         float32   `json:"userMargin,omitempty"`
	UserShare          float32   `json:"userShare,omitempty"`
	RRShare            float32   `json:"rrShare,omitempty"`
	CreatedAt          time.Time `json:"createdAt,omitempty"`
	UpdatedAt          time.Time `json:"updatedAt,omitempty"`

	Profilename     string `json:"profilename,omitempty" gorm:"column:-"`
	Agencyname      string `json:"agencyname,omitempty" gorm:"column:-"`
	Providername    string `json:"providername,omitempty" gorm:"column:-"`
	AffilateProfile string `json:"affilateprofile,omitempty" gorm:"column:-"`
}

// CommissionPage struct
type CommissionPage struct {
	Total          int           `json:"total"`
	Offset         int           `json:"offset"`
	PageSize       int           `json:"pageSize"`
	CommissionList []*Commission `json:"commissionList"`
}

// FilterList struct
type FilterList struct {
	AgencyId           int `json:"agencyId"`
	ProviderId         int `json:"providerId"`
	ProfileId          int `json:"profileId"`
	AffiliateProfileId int `json:"affiliateProfileId"`
}

type CommissionSearch struct {
	Query      string      `json:"query"`
	Limit      int         `json:"limit"`
	Offset     int         `json:"offset"`
	FilterList *FilterList `json:"filterList"`
}
