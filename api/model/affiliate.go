package model

type Affiliate struct {
	Id   int    `json:"id"`
	Name string `json:"name" gorm:"column:name"`
}

type AffiliatePage struct {
	Total         int          `json:"total"`
	AffiliateList []*Affiliate `json:"affiliateList"`
}

func (Affiliate) TableName() string {
	return "affiliate_profile"
}
