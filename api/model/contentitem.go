package model

type Contentitem struct {
	Id            int         `json:"id"`
	ContentTypeId int         `json:"contentTypeId" gorm:"column:content_type_id"`
	ItemName      string      `json:"itemName" gorm:"column:item_name"`
	ItemValue     string      `json:"itemValue" gorm:"column:item_value"`
	FaqInfo       *FaqInfo    `json:"FaqInfo" gorm:"-"`
	PolicyInfo    *PolicyInfo `json:"PolicyInfo" gorm:"-"`
	TCInfo        *TCInfo     `json:"TCInfo" gorm:"-"`
}

type ContentitemForWrite struct {
	Id            int    `json:"id,omitempty"`
	ContentTypeId int    `json:"contentTypeId,omitempty" gorm:"column:content_type_id"`
	ItemName      string `json:"itemName,omitempty" gorm:"column:item_name"`
	ItemValue     string `json:"itemValue,omitempty" gorm:"column:item_value"`
}

type ContentitemReportRequest struct {
	ContentTypeId int `json:"contentTypeId"`
	Id            int `json:"id"`
}

func (Contentitem) TableName() string {
	return "contentitem"
}

type ContentitemPage struct {
	Total        int            `json:"total"`
	Contentitems []*Contentitem `json:"contentitems"`
}

type ContentitemSearch struct {
	Query string `json:"query"`
}

// FaqInfo
type FaqInfo struct {
	Faq []*Faq `json:"faq"`
}

// PolicyInfo
type PolicyInfo struct {
	Policy []*Policy `json:"privacy_policy"`
}

// TCInfo
type TCInfo struct {
	TC []*TC `json:"tc"`
}

// Faq
type Faq struct {
	Header   string     `json:"header"`
	FaqItems []*FaqItem `json:"items"`
}

type FaqItem struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// Policy
type Policy struct {
	Title       string        `json:"title"`
	PolicyItems []*PolicyItem `json:"items"`
}

type PolicyItem struct {
	Msg     string     `json:"msg,omitempty"`
	List    []*ListMsg `json:"list,omitempty"`
	NumList []*ListMsg `json:"num_list,omitempty"`
	Link    *LinkItem  `json:"link,omitempty"`
}

type ListMsg struct {
	Msg string `json:"msg"`
}

// Terms and Conditions
type TC struct {
	Title   string    `json:"title"`
	TCItems []*TCItem `json:"items"`
}

type TCItem struct {
	Msg     string     `json:"msg,omitempty"`
	List    []*ListMsg `json:"list,omitempty"`
	NumList []*ListMsg `json:"num_list,omitempty"`
	Link    *LinkItem  `json:"link,omitempty"`
}

// LinkItem
type LinkItem struct {
	To      string `json:"to"`
	Display string `json:"display"`
}
