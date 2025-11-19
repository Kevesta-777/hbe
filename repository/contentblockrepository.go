package repository

import (
	"bytes"
	"fmt"
	"roomres/utils"
	"time"
)

var SQL_STR_FOR_CONTENTBLOCK string = `
select t1.*, t2.count as num_blocks, aff.name as affilateprofile 
from contentblock t1
left join (select contentblock_id, count(contentblock_id) from contentblockitem group by contentblock_id) t2 on t1.id = t2.contentblock_id 
left join affiliate_profile aff on aff.id = t1.affiliate_profile_id
where
`
var SQL_STR_FOR_CONTENTBLOCK_COUNTER string = `
select count(*) as counter
from contentblock t1
left join (select contentblock_id, count(contentblock_id) from contentblockitem group by contentblock_id) t2 on t1.id = t2.contentblock_id 
left join affiliate_profile aff on aff.id = t1.affiliate_profile_id
where
`

var SQL_STR_FOR_CONTENTBLOCKAD string = `
select t1.*
from contentblockad t1
where
`
var SQL_STR_FOR_CONTENTBLOCKAD_COUNTER string = `
select count(*) as counter
from contentblockad t1
where
`
var SQL_STR_FOR_CONTENTBLOCK_ITEMTYPES string = `
select t1.*
from contentblockitemtype t1
where
`

type Contentblock struct {
	Id                 int       `gorm:"column:id"`
	ProfileId          int       `gorm:"column:profile_id"`
	AffiliateProfileId int       `gorm:"column:affiliate_profile_id"`
	ImageUrl           string    `gorm:"column:image_url"`
	DestinationUrl     string    `gorm:"column:destination_url"`
	Title              string    `gorm:"column:title"`
	OrderIndex         int       `gorm:"column:order_index"`
	CreatedAt          time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt          time.Time `json:"updatedAt" gorm:"column:updated_at"`

	Profilename     string `gorm:"column:profilename"`
	AffilateProfile string `gorm:"column:affilateprofile"`
	NumBlocks       string `gorm:"column:num_blocks"`
}

type ContentblockForWrite struct {
	Id                 int       `gorm:"primary_key;column:id"`
	ProfileId          int       `gorm:"column:profile_id"`
	AffiliateProfileId int       `gorm:"column:affiliate_profile_id"`
	CreatedAt          time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt          time.Time `json:"updatedAt" gorm:"column:updated_at"`
}

func (m *Contentblock) TableName() string {
	return "contentblock"
}

func (m *ContentblockForWrite) TableName() string {
	return "contentblock"
}

type ContentblockItem struct {
	Id                   int       `gorm:"primary_key;column:id"`
	ContentblockId       int       `gorm:"column:contentblock_id"`
	ContentblockAdId     int       `gorm:"column:contentblockad_id"`
	ContentblockItemType int       `gorm:"column:contentblockitem_type"`
	ImageUrl             string    `gorm:"column:image_url"`
	DestinationUrl       string    `gorm:"column:destination_url"`
	Title                string    `gorm:"column:title"`
	Message              string    `gorm:"column:message"`
	AdType               int       `gorm:"column:ad_type"`
	OrderIndex           int       `gorm:"column:order_index"`
	CreatedAt            time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt            time.Time `json:"updatedAt" gorm:"column:updated_at"`

	AdTitle                  string `gorm:"column:ad_title"`
	AdMessage                string `gorm:"column:ad_message"`
	AdImageUrl               string `gorm:"column:ad_image_url"`
	AdDestinationUrl         string `gorm:"column:ad_destination_url"`
	ContentblockItemTypeName string `gorm:"column:contentblockitem_type_name"`
}

type ContentblockItemForWrite struct {
	Id                   int `gorm:"primary_key;column:id"`
	ContentblockId       int `gorm:"column:contentblock_id"`
	ContentblockAdId     int `gorm:"column:contentblockad_id"`
	ContentblockItemType int `gorm:"column:contentblockitem_type"`
	// ImageUrl         string    `gorm:"column:image_url"`
	// DestinationUrl   string    `gorm:"column:destination_url"`
	// Title            string    `gorm:"column:title"`
	OrderIndex int       `gorm:"column:order_index"`
	CreatedAt  time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt  time.Time `json:"updatedAt" gorm:"column:updated_at"`
}

func (m *ContentblockItem) TableName() string {
	return "contentblockitem"
}

func (m *ContentblockItemForWrite) TableName() string {
	return "contentblockitem"
}

type ContentblockAd struct {
	Id             int       `gorm:"primary_key;column:id"`
	ImageUrl       string    `gorm:"column:image_url"`
	DestinationUrl string    `gorm:"column:destination_url"`
	Title          string    `gorm:"column:title"`
	Message        string    `gorm:"column:message"`
	AdType         int       `gorm:"column:ad_type"`
	CreatedAt      time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt      time.Time `json:"updatedAt" gorm:"column:updated_at"`
}

func (m *ContentblockAd) TableName() string {
	return "contentblockad"
}

type ContentblockAdReport struct {
	UserId        int    `gorm:"column:user_id"`
	EventTypeId   int    `gorm:"column:event_type_id"`
	UserFirstname string `gorm:"column:user_firstname"`
	UserLastname  string `gorm:"column:user_lastname"`
	Counts        int    `gorm:"column:counts"`
}

func (m *ContentblockAdReport) TableName() string {
	return "usereventracker"
}

type ContentblockItemType struct {
	Id        int    `gorm:"primary_key;column:id"`
	Name      string `gorm:"column:name"`
	AdType    int    `gorm:"column:ad_type"`
	SortIndex int    `gorm:"column:sort_index"`
}

func (m *ContentblockItemType) TableName() string {
	return "contentblockitemtype"
}

type IContentblockRepository interface {
	List(limit, offset, profileId, affiliateProfileId int) ([]*Contentblock, int, error)
	Get(id int) *Contentblock
	GetItems(contentblockId int) []*ContentblockItem
	Create(contentblock *Contentblock) *Contentblock
	Update(contentblock *Contentblock) *Contentblock
	Delete(id int) error
	ContentblockIsExist(id, profileId, affiliateProfileId int) bool
	GetContentblockItem(id int) *ContentblockItem
	CreateContentblockItem(contentblock *ContentblockItem) *ContentblockItem
	UpdateContentblockItem(contentblock *ContentblockItem) *ContentblockItem
	DeleteContentblockItem(id int) error

	ListAd(limit, offset int, title string, adType int) ([]*ContentblockAd, int, error)
	GetAd(id int) *ContentblockAd
	CreateAd(contentblockAd *ContentblockAd) *ContentblockAd
	UpdateAd(contentblockAd *ContentblockAd) *ContentblockAd
	DeleteAd(id int) error

	GetContentBlockItemsForDashboard(affiliateProfileId, profileId, contentblockItemType int) []*ContentblockItem
	GetContentblockAdReport(id int) []*ContentblockAdReport

	ListItemType(limit, offset, adType int) ([]*ContentblockItemType, error)
}

type ContentblockRepository struct {
	BaseRepository
}

func NewContentblockRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ContentblockRepository {

	rep := &ContentblockRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ContentblockRepository) List(limit, offset, profileId, affiliateProfileId int) ([]*Contentblock, int, error) {

	db := m.GetConnection()

	var contentblocks, new_contentblocks []*Contentblock

	var count SingleCounter
	var query bytes.Buffer
	var args []interface{}
	var queryText, countText string
	var err error

	if profileId > 0 {
		query.WriteString("t1.profile_id = ?")
		args = append(args, profileId)
	} else {
		query.WriteString("1=1")
	}

	if affiliateProfileId > 0 {
		query.WriteString(" and ")
		query.WriteString("t1.affiliate_profile_id = ?")
		args = append(args, affiliateProfileId)
	}

	queryText = fmt.Sprintf("%s %s", SQL_STR_FOR_CONTENTBLOCK, query.String())
	countText = fmt.Sprintf("%s %s", SQL_STR_FOR_CONTENTBLOCK_COUNTER, query.String())

	db.Raw(countText, args...).Find(&count)

	db.Limit(limit).Offset(offset).Order("t1.updated_at desc").Raw(queryText, args...).Find(&contentblocks)

	for _, contentblock := range contentblocks {
		contentblock.CreatedAt = utils.GetLocalCompanyTime(contentblock.CreatedAt)
		contentblock.UpdatedAt = utils.GetLocalCompanyTime(contentblock.UpdatedAt)
		new_contentblocks = append(new_contentblocks, contentblock)
	}

	return new_contentblocks, count.Counter, err
}

func (m *ContentblockRepository) Get(id int) *Contentblock {
	ormDb := m.GetConnection()

	contentblock := &Contentblock{}

	notFound := ormDb.Raw(`
	select c.*, aff.name as affilateprofile
	from contentblock c left join affiliate_profile aff on aff.id = c.affiliate_profile_id
	where c.id = ?`, id).Scan(contentblock).RecordNotFound()

	if notFound {
		return nil
	} else {
		return contentblock
	}
}

func (m *ContentblockRepository) Create(contentblock *Contentblock) *Contentblock {

	ormDb := m.GetConnection()

	cb := &ContentblockForWrite{
		ProfileId:          contentblock.ProfileId,
		AffiliateProfileId: contentblock.AffiliateProfileId,
		CreatedAt:          contentblock.CreatedAt,
		UpdatedAt:          contentblock.UpdatedAt,
	}

	ormDb.Model(ContentblockForWrite{}).Create(&cb)

	if contentblock.Title != "" && contentblock.ImageUrl != "" && contentblock.DestinationUrl != "" {
		cbi := &ContentblockItem{
			ContentblockId: cb.Id,
			// ImageUrl:       contentblock.ImageUrl,
			// DestinationUrl: contentblock.DestinationUrl,
			// Title:          contentblock.Title,
			OrderIndex: contentblock.OrderIndex,
			CreatedAt:  contentblock.CreatedAt,
			UpdatedAt:  contentblock.UpdatedAt,
		}

		ormDb.Model(ContentblockItem{}).Create(&cbi)
	}

	newContentblock := m.Get(cb.Id)
	return newContentblock
}

func (m *ContentblockRepository) Update(contentblock *Contentblock) *Contentblock {

	ormDb := m.GetConnection()

	cb := &ContentblockForWrite{
		Id:                 contentblock.Id,
		ProfileId:          contentblock.ProfileId,
		AffiliateProfileId: contentblock.AffiliateProfileId,
		CreatedAt:          contentblock.CreatedAt,
		UpdatedAt:          contentblock.UpdatedAt,
	}

	ormDb.Model(ContentblockForWrite{}).Save(&cb)

	return m.Get(cb.Id)
}

func (m *ContentblockRepository) Delete(id int) (err error) {
	db := m.GetConnection()
	u := &Contentblock{}
	err = db.First(u, id).Error
	err = db.Delete(u).Error
	return
}

func (m *ContentblockRepository) ContentblockIsExist(id, profileId, affiliateProfileId int) bool {
	db := m.GetConnection()

	var err error
	u := &Contentblock{}
	if id == 0 {
		err = db.Where(`profile_id = ?
		and affiliate_profile_id = ?`, profileId, affiliateProfileId).First(u).Error
		if err != nil {
			return false
		} else {
			return true
		}
	} else {
		err = db.Where(`id != ? and profile_id = ?
		and affiliate_profile_id = ?`, id, profileId, affiliateProfileId).First(u).Error
		if err != nil {
			return false
		}
	}

	return true
}

func (m *ContentblockRepository) GetItems(contentblockId int) []*ContentblockItem {
	ormDb := m.GetConnection()

	items := []*ContentblockItem{}

	ormDb.Order("order_index asc").Raw(`
		select t1.*, ad.title as ad_title, ad.message as ad_message, ad.image_url as ad_image_url, ad.destination_url as ad_destination_url, ct.name as contentblockitem_type_name
		from contentblockitem t1
		left join contentblockad ad on ad.id = t1.contentblockad_id left join contentblockitemtype ct on ct.id = t1.contentblockitem_type where t1.contentblock_id = ?
	`, contentblockId).Find(&items)

	return items
}

func (m *ContentblockRepository) GetContentblockItem(id int) *ContentblockItem {
	ormDb := m.GetConnection()

	item := &ContentblockItem{}

	notFound := ormDb.Raw(`
	select t1.*, ad.title as ad_title, ad.message as ad_message, ad.image_url as ad_image_url, ad.destination_url as ad_destination_url, ct.name as contentblockitem_type_name
	from contentblockitem t1
	left join contentblockad ad on ad.id = t1.contentblockad_id left join contentblockitemtype ct on ct.id = t1.contentblockitem_type where t1.id = ?`, id).Scan(item).RecordNotFound()

	if notFound {
		return nil
	} else {
		return item
	}
}

func (m *ContentblockRepository) CreateContentblockItem(contentblock *ContentblockItem) *ContentblockItem {
	ormDb := m.GetConnection()

	it := &ContentblockItemForWrite{
		ContentblockId:       contentblock.ContentblockId,
		ContentblockAdId:     contentblock.ContentblockAdId,
		ContentblockItemType: contentblock.ContentblockItemType,
		// ImageUrl:         contentblock.ImageUrl,
		// DestinationUrl:   contentblock.DestinationUrl,
		// Title:            contentblock.Title,
		OrderIndex: contentblock.OrderIndex,
		CreatedAt:  contentblock.CreatedAt,
		UpdatedAt:  contentblock.UpdatedAt,
	}

	ormDb.Model(ContentblockItemForWrite{}).Create(&it)

	newContentblock := m.GetContentblockItem(it.Id)
	return newContentblock
}

func (m *ContentblockRepository) UpdateContentblockItem(item *ContentblockItem) *ContentblockItem {
	ormDb := m.GetConnection()

	it := &ContentblockItemForWrite{
		Id:                   item.Id,
		ContentblockId:       item.ContentblockId,
		ContentblockAdId:     item.ContentblockAdId,
		ContentblockItemType: item.ContentblockItemType,
		// ImageUrl:         item.ImageUrl,
		// DestinationUrl:   item.DestinationUrl,
		// Title:            item.Title,
		OrderIndex: item.OrderIndex,
		CreatedAt:  item.CreatedAt,
		UpdatedAt:  item.UpdatedAt,
	}

	ormDb.Model(ContentblockItemForWrite{}).Save(&it)

	newContentblock := m.GetContentblockItem(it.Id)

	return newContentblock
}

func (m *ContentblockRepository) DeleteContentblockItem(id int) (err error) {
	db := m.GetConnection()
	u := &ContentblockItem{}
	err = db.First(u, id).Error
	err = db.Delete(u).Error
	return
}

func (m *ContentblockRepository) GetContentBlockItemsForDashboard(affiliateProfileId, profileId, contentblockItemType int) []*ContentblockItem {
	ormDb := m.GetConnection()
	var contentBlock *Contentblock = &Contentblock{}
	contentBlockItems := []*ContentblockItem{}

	//fmt.Println("affiliateProfileId, profileId", affiliateProfileId, profileId)

	if ormDb.Where("profile_id=? and affiliate_profile_id=?", profileId, affiliateProfileId).First(contentBlock).RecordNotFound() {
		ormDb.Where("profile_id=? and affiliate_profile_id=0", profileId).First(contentBlock)
	}

	fmt.Println("affiliateProfileId, profileId", contentBlock)
	if contentBlock != nil && contentBlock.Id > 0 {
		ormDb.Raw(`
			select t1.id, t1.contentblock_id, t1.contentblockad_id, t2.image_url, t2.destination_url, t2.title, t2.message, t2.ad_type, t3.name as contentblockitem_type_name
			from contentblockitem t1, contentblockad t2, contentblockitemtype t3
			where t1.contentblock_id = ? and t1.contentblockad_id=t2.id and t1.contentblockitem_type=t3.id and t1.contentblockitem_type=?
			order by t1.order_index limit 2
		`, contentBlock.Id, contentblockItemType).Find(&contentBlockItems)
	}

	return contentBlockItems
}

func (m *ContentblockRepository) ListAd(limit, offset int, title string, adType int) ([]*ContentblockAd, int, error) {

	db := m.GetConnection()

	var contentblockAds, new_contentblockAds []*ContentblockAd

	var count SingleCounter
	var query bytes.Buffer
	var args []interface{}
	var queryText, countText string
	var err error

	if len(title) > 0 {
		query.WriteString("t1.title like ?")
		args = append(args, "%"+title+"%")
	} else {
		query.WriteString("1=1")
	}

	if adType > 0 {
		query.WriteString(" and ")
		query.WriteString("t1.ad_type = ?")
		args = append(args, adType)
	}

	queryText = fmt.Sprintf("%s %s", SQL_STR_FOR_CONTENTBLOCKAD, query.String())
	countText = fmt.Sprintf("%s %s", SQL_STR_FOR_CONTENTBLOCKAD_COUNTER, query.String())

	db.Raw(countText, args...).Find(&count)

	db.Limit(limit).Offset(offset).Order("t1.updated_at desc").Raw(queryText, args...).Find(&contentblockAds)

	for _, contentblockAd := range contentblockAds {
		contentblockAd.CreatedAt = utils.GetLocalCompanyTime(contentblockAd.CreatedAt)
		contentblockAd.UpdatedAt = utils.GetLocalCompanyTime(contentblockAd.UpdatedAt)
		new_contentblockAds = append(new_contentblockAds, contentblockAd)
	}

	return new_contentblockAds, count.Counter, err
}

func (m *ContentblockRepository) GetAd(id int) *ContentblockAd {
	ormDb := m.GetConnection()

	contentblockAd := &ContentblockAd{}

	notFound := ormDb.Raw(`
	select c.*
	from contentblockad c
	where c.id = ?`, id).Scan(contentblockAd).RecordNotFound()

	if notFound {
		return nil
	} else {
		return contentblockAd
	}
}

func (m *ContentblockRepository) GetContentblockAdReport(id int) []*ContentblockAdReport {
	ormDb := m.GetConnection()

	reports := []*ContentblockAdReport{}

	ormDb.Raw(`
	select user_id, event_type_id, users.firstname as user_firstname, users.lastname as user_lastname, counts
 from (select user_id, event_type_id, count(*) counts 
	   from usereventracker 
	   where object_id=? and event_type_id in (1,2)
	   group by user_id, event_type_id
	  ) usereventracker
 left join users on users.id = usereventracker.user_id
	order by counts desc
`, id).Find(&reports)

	return reports
}

func (m *ContentblockRepository) CreateAd(contentblockAd *ContentblockAd) *ContentblockAd {

	ormDb := m.GetConnection()

	ormDb.Model(ContentblockAd{}).Create(&contentblockAd)

	newContentblockAd := m.GetAd(contentblockAd.Id)
	return newContentblockAd
}

func (m *ContentblockRepository) UpdateAd(contentblockAd *ContentblockAd) *ContentblockAd {

	ormDb := m.GetConnection()
	ormDb.Model(ContentblockAd{}).Save(&contentblockAd)

	return m.GetAd(contentblockAd.Id)
}

func (m *ContentblockRepository) DeleteAd(id int) (err error) {
	db := m.GetConnection()
	u := &ContentblockAd{}
	err = db.First(u, id).Error
	err = db.Delete(u).Error
	return
}

func (m *ContentblockRepository) ListItemType(limit, offset, adType int) ([]*ContentblockItemType, error) {
	db := m.GetConnection()

	var contentblockitemtypes []*ContentblockItemType

	var query bytes.Buffer
	var args []interface{}
	var queryText string
	var err error

	if adType > 0 {
		query.WriteString("t1.ad_type = ?")
		args = append(args, adType)
	} else {
		query.WriteString("1=1")
	}

	queryText = fmt.Sprintf("%s %s order by t1.sort_index", SQL_STR_FOR_CONTENTBLOCK_ITEMTYPES, query.String())

	err = db.Limit(limit).Offset(offset).Raw(queryText, args...).Find(&contentblockitemtypes).Error

	return contentblockitemtypes, err
}
