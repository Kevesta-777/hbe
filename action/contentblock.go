package action

import (
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"time"
)

type ContentblockAction struct {
	Context                *rrcontext.Context
	ContentblockRepository repository.IContentblockRepository
}

func NewContentblockAction(context *rrcontext.Context) *ContentblockAction {

	return &ContentblockAction{
		Context: context,

		ContentblockRepository: context.RepositoryFactory.CreateContentblockRepository(),
	}
}

func (m *ContentblockAction) GetContentblocks(searchRequest *model.ContentblockSearch) ([]*model.Contentblock, int, error) {

	contentblocks := []*model.Contentblock{}
	var profileId, affiliateProfileId int
	limit := searchRequest.Limit
	offset := searchRequest.Offset
	filter := searchRequest.Filter
	if filter != nil {
		profileId = filter.ProfileId
		affiliateProfileId = filter.AffiliateProfileId
	}

	res, total, err := m.ContentblockRepository.List(limit, offset, profileId, affiliateProfileId)
	for _, item := range res {
		contentblock := &model.Contentblock{}

		contentblock.Id = item.Id
		contentblock.ProfileId = item.ProfileId
		contentblock.AffiliateProfileId = item.AffiliateProfileId
		contentblock.CreatedAt = item.CreatedAt
		contentblock.UpdatedAt = item.UpdatedAt

		contentblock.AffilateProfile = item.AffilateProfile
		contentblock.NumBlocks = item.NumBlocks

		contentblocks = append(contentblocks, contentblock)
	}

	return contentblocks, total, err
}

func (m *ContentblockAction) GetContentblock(searchRequest *model.Contentblock) *model.Contentblock {

	res := m.ContentblockRepository.Get(searchRequest.Id)

	items := m.ContentblockRepository.GetItems(searchRequest.Id)
	contentblock := &model.Contentblock{}

	contentblock.Id = res.Id
	contentblock.ProfileId = res.ProfileId
	contentblock.AffiliateProfileId = res.AffiliateProfileId
	contentblock.CreatedAt = res.CreatedAt
	contentblock.UpdatedAt = res.UpdatedAt
	contentblock.Profilename = res.Profilename
	contentblock.AffilateProfile = res.AffilateProfile

	if len(items) > 0 {
		for _, item := range items {
			cbi := &model.ContentblockItem{}
			cbi.Id = item.Id
			cbi.ContentblockId = item.ContentblockId
			cbi.ContentblockAdId = item.ContentblockAdId
			cbi.ImageUrl = item.ImageUrl
			cbi.DestinationUrl = item.DestinationUrl
			cbi.Title = item.Title
			cbi.OrderIndex = item.OrderIndex
			cbi.CreatedAt = item.CreatedAt
			cbi.UpdatedAt = item.UpdatedAt
			cbi.AdTitle = item.AdTitle
			cbi.AdMessage = item.AdMessage
			cbi.AdImageUrl = item.AdImageUrl
			cbi.AdDestinationUrl = item.AdDestinationUrl
			cbi.ContentblockItemType = item.ContentblockItemType
			cbi.ContentblockItemTypeName = item.ContentblockItemTypeName
			contentblock.ContentblockItems = append(contentblock.ContentblockItems, cbi)
		}
	} else {
		emptyItems := []*model.ContentblockItem{}
		contentblock.ContentblockItems = emptyItems
	}

	return contentblock
}

func (m *ContentblockAction) CreateContentblock(contentblock *model.Contentblock) *model.Contentblock {

	request := &repository.Contentblock{
		ProfileId:          contentblock.ProfileId,
		AffiliateProfileId: contentblock.AffiliateProfileId,
		ImageUrl:           contentblock.ImageUrl,
		DestinationUrl:     contentblock.DestinationUrl,
		Title:              contentblock.Title,
		OrderIndex:         contentblock.OrderIndex,
		CreatedAt:          time.Now().UTC(),
		UpdatedAt:          time.Now().UTC(),
	}
	res := m.ContentblockRepository.Create(request)

	contentblock1 := &model.Contentblock{}
	contentblock1.Id = res.Id
	contentblock1.ProfileId = res.ProfileId
	contentblock1.AffiliateProfileId = res.AffiliateProfileId
	contentblock1.ImageUrl = res.ImageUrl
	contentblock1.DestinationUrl = res.DestinationUrl
	contentblock1.Title = res.Title
	contentblock1.OrderIndex = res.OrderIndex
	contentblock1.CreatedAt = res.CreatedAt
	contentblock1.UpdatedAt = res.UpdatedAt

	contentblock1.Profilename = res.Profilename
	contentblock1.AffilateProfile = res.AffilateProfile

	return contentblock1
}

func (m *ContentblockAction) UpdateContentblock(contentblock *model.Contentblock) *model.Contentblock {

	request := &repository.Contentblock{
		Id:                 contentblock.Id,
		ProfileId:          contentblock.ProfileId,
		AffiliateProfileId: contentblock.AffiliateProfileId,
		ImageUrl:           contentblock.ImageUrl,
		DestinationUrl:     contentblock.DestinationUrl,
		Title:              contentblock.Title,
		OrderIndex:         contentblock.OrderIndex,
		CreatedAt:          time.Now().UTC(),
		UpdatedAt:          time.Now().UTC(),
	}

	res := m.ContentblockRepository.Update(request)

	items := []*model.ContentblockItem{}
	if len(contentblock.ContentblockItems) > 0 {
		for _, contentblockItem := range contentblock.ContentblockItems {
			item := &model.ContentblockItem{}

			resItem := m.UpdateContentblockItem(contentblockItem)
			item.Id = resItem.Id
			item.ContentblockId = resItem.ContentblockId
			item.ContentblockAdId = resItem.ContentblockAdId
			item.ContentblockItemType = resItem.ContentblockItemType
			item.ContentblockItemTypeName = resItem.ContentblockItemTypeName
			item.ImageUrl = resItem.ImageUrl
			item.DestinationUrl = resItem.DestinationUrl
			item.Title = resItem.Title
			item.OrderIndex = resItem.OrderIndex
			item.CreatedAt = resItem.CreatedAt
			item.UpdatedAt = resItem.UpdatedAt
			item.AdTitle = resItem.AdTitle
			item.AdImageUrl = resItem.AdImageUrl
			item.AdDestinationUrl = resItem.AdDestinationUrl
			items = append(items, item)
		}
	}

	contentblock.Id = res.Id
	contentblock.ProfileId = res.ProfileId
	contentblock.AffiliateProfileId = res.AffiliateProfileId
	contentblock.CreatedAt = res.CreatedAt
	contentblock.UpdatedAt = res.UpdatedAt
	contentblock.Profilename = res.Profilename
	contentblock.AffilateProfile = res.AffilateProfile
	contentblock.ContentblockItems = items

	return contentblock
}

func (m *ContentblockAction) DeleteContentblock(id int) error {
	items := m.ContentblockRepository.GetItems(id)
	for _, item := range items {
		m.DeleteContentblockItem(item.Id)
	}
	return m.ContentblockRepository.Delete(id)
}

func (m *ContentblockAction) ContentblockIsExist(req *model.ContentblockIsExist) bool {
	id := req.Id
	profileId := req.ProfileId
	affiliateProfileId := req.AffiliateProfileId
	res := m.ContentblockRepository.ContentblockIsExist(id, profileId, affiliateProfileId)

	return res
}

func (m *ContentblockAction) CreateContentblockItem(contentblock *model.ContentblockItem) *model.ContentblockItem {

	request := &repository.ContentblockItem{
		ContentblockId:       contentblock.ContentblockId,
		ContentblockAdId:     contentblock.ContentblockAdId,
		ContentblockItemType: contentblock.ContentblockItemType,
		ImageUrl:             contentblock.ImageUrl,
		DestinationUrl:       contentblock.DestinationUrl,
		Title:                contentblock.Title,
		OrderIndex:           contentblock.OrderIndex,
		CreatedAt:            time.Now().UTC(),
		UpdatedAt:            time.Now().UTC(),
	}
	res := m.ContentblockRepository.CreateContentblockItem(request)

	item := &model.ContentblockItem{}
	item.Id = res.Id
	item.ContentblockId = res.ContentblockId
	item.ContentblockAdId = res.ContentblockAdId
	item.ContentblockItemType = res.ContentblockItemType
	item.ContentblockItemTypeName = res.ContentblockItemTypeName
	item.ImageUrl = res.ImageUrl
	item.DestinationUrl = res.DestinationUrl
	item.Title = res.Title
	item.OrderIndex = res.OrderIndex
	item.AdTitle = res.AdTitle
	item.AdImageUrl = res.AdImageUrl
	item.AdDestinationUrl = res.AdDestinationUrl
	item.CreatedAt = res.CreatedAt
	item.UpdatedAt = res.UpdatedAt

	return item
}

func (m *ContentblockAction) UpdateContentblockItem(contentblockItem *model.ContentblockItem) *model.ContentblockItem {

	request := &repository.ContentblockItem{
		Id:                   contentblockItem.Id,
		ContentblockId:       contentblockItem.ContentblockId,
		ContentblockAdId:     contentblockItem.ContentblockAdId,
		ContentblockItemType: contentblockItem.ContentblockItemType,
		ImageUrl:             contentblockItem.ImageUrl,
		DestinationUrl:       contentblockItem.DestinationUrl,
		Title:                contentblockItem.Title,
		OrderIndex:           contentblockItem.OrderIndex,
		CreatedAt:            time.Now().UTC(),
		UpdatedAt:            time.Now().UTC(),
	}
	res := m.ContentblockRepository.UpdateContentblockItem(request)

	item := &model.ContentblockItem{}
	item.Id = res.Id
	item.ContentblockId = res.ContentblockId
	item.ContentblockAdId = res.ContentblockAdId
	item.ContentblockItemType = res.ContentblockItemType
	item.ContentblockItemTypeName = res.ContentblockItemTypeName
	item.ImageUrl = res.ImageUrl
	item.DestinationUrl = res.DestinationUrl
	item.Title = res.Title
	item.OrderIndex = res.OrderIndex
	item.CreatedAt = res.CreatedAt
	item.UpdatedAt = res.UpdatedAt
	item.AdTitle = res.AdTitle
	item.AdImageUrl = res.AdImageUrl
	item.AdDestinationUrl = res.AdDestinationUrl

	return item
}

func (m *ContentblockAction) DeleteContentblockItem(id int) error {
	return m.ContentblockRepository.DeleteContentblockItem(id)
}

func (m *ContentblockAction) GetContentblockItem(id int) *model.ContentblockItem {

	res := m.ContentblockRepository.GetContentblockItem(id)

	item := &model.ContentblockItem{}
	item.Id = res.Id
	item.ContentblockId = res.ContentblockId
	item.ImageUrl = res.ImageUrl
	item.DestinationUrl = res.DestinationUrl
	item.Title = res.Title
	item.OrderIndex = res.OrderIndex
	item.CreatedAt = res.CreatedAt
	item.UpdatedAt = res.UpdatedAt

	return item
}

func (m *ContentblockAction) GetContentblockAds(searchRequest *model.ContentblockAdSearch) ([]*model.ContentblockAd, int, error) {

	contentblockAds := []*model.ContentblockAd{}
	var adType int
	query := searchRequest.Query
	limit := searchRequest.Limit
	offset := searchRequest.Offset
	filter := searchRequest.Filter
	if filter != nil {
		adType = filter.AdType
	}

	res, total, err := m.ContentblockRepository.ListAd(limit, offset, query, adType)
	for _, item := range res {
		contentblockAd := &model.ContentblockAd{}

		contentblockAd.Id = item.Id
		contentblockAd.ImageUrl = item.ImageUrl
		contentblockAd.DestinationUrl = item.DestinationUrl
		contentblockAd.Title = item.Title
		contentblockAd.Message = item.Message
		contentblockAd.AdType = item.AdType
		contentblockAd.CreatedAt = item.CreatedAt
		contentblockAd.UpdatedAt = item.UpdatedAt

		contentblockAds = append(contentblockAds, contentblockAd)
	}

	return contentblockAds, total, err
}

func (m *ContentblockAction) GetContentblockAd(searchRequest *model.ContentblockAd) *model.ContentblockAd {

	res := m.ContentblockRepository.GetAd(searchRequest.Id)

	contentblockAd := &model.ContentblockAd{}

	contentblockAd.Id = res.Id
	contentblockAd.ImageUrl = res.ImageUrl
	contentblockAd.DestinationUrl = res.DestinationUrl
	contentblockAd.Title = res.Title
	contentblockAd.Message = res.Message
	contentblockAd.AdType = res.AdType
	contentblockAd.CreatedAt = res.CreatedAt
	contentblockAd.UpdatedAt = res.UpdatedAt

	return contentblockAd
}

func (m *ContentblockAction) GetContentblockAdReport(request *model.ContentblockAdReportRequest) []*model.ContentblockAdReport {

	reports := m.ContentblockRepository.GetContentblockAdReport(request.ContentblockAdId)

	contentblockAdReports := []*model.ContentblockAdReport{}
	for _, report := range reports {
		contentblockAdReport := &model.ContentblockAdReport{}
		contentblockAdReport.UserId = report.UserId
		contentblockAdReport.EventTypeId = report.EventTypeId
		contentblockAdReport.UserFirstname = report.UserFirstname
		contentblockAdReport.UserLastname = report.UserLastname
		contentblockAdReport.Counts = report.Counts
		contentblockAdReports = append(contentblockAdReports, contentblockAdReport)
	}

	return contentblockAdReports
}

func (m *ContentblockAction) CreateContentblockAd(contentblockAd *model.ContentblockAd) *model.ContentblockAd {

	request := &repository.ContentblockAd{
		Id:             contentblockAd.Id,
		ImageUrl:       contentblockAd.ImageUrl,
		DestinationUrl: contentblockAd.DestinationUrl,
		Title:          contentblockAd.Title,
		Message:        contentblockAd.Message,
		AdType:         contentblockAd.AdType,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}
	res := m.ContentblockRepository.CreateAd(request)

	contentblockAd1 := &model.ContentblockAd{}
	contentblockAd1.Id = res.Id
	contentblockAd1.ImageUrl = res.ImageUrl
	contentblockAd1.DestinationUrl = res.DestinationUrl
	contentblockAd1.Title = res.Title
	contentblockAd1.Message = res.Message
	contentblockAd1.AdType = res.AdType
	contentblockAd1.CreatedAt = res.CreatedAt
	contentblockAd1.UpdatedAt = res.UpdatedAt

	return contentblockAd1
}

func (m *ContentblockAction) UpdateContentblockAd(contentblockAd *model.ContentblockAd) *model.ContentblockAd {

	request := &repository.ContentblockAd{
		Id:             contentblockAd.Id,
		ImageUrl:       contentblockAd.ImageUrl,
		DestinationUrl: contentblockAd.DestinationUrl,
		Title:          contentblockAd.Title,
		Message:        contentblockAd.Message,
		AdType:         contentblockAd.AdType,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}

	res := m.ContentblockRepository.UpdateAd(request)

	contentblockAd.Id = res.Id
	contentblockAd.CreatedAt = res.CreatedAt
	contentblockAd.UpdatedAt = res.UpdatedAt
	contentblockAd.ImageUrl = res.ImageUrl
	contentblockAd.DestinationUrl = res.DestinationUrl
	contentblockAd.Title = res.Title
	contentblockAd.AdType = res.AdType
	contentblockAd.Title = res.Title

	return contentblockAd
}

func (m *ContentblockAction) DeleteContentblockAd(id int) error {

	return m.ContentblockRepository.DeleteAd(id)
}

func (m *ContentblockAction) GetContentblockItemTypes(searchRequest *model.ContentblockItemTypeSearch) ([]*model.ContentblockItemType, error) {

	contentblockitemtypes := []*model.ContentblockItemType{}

	var adType int
	limit := searchRequest.Limit
	offset := searchRequest.Offset
	filter := searchRequest.Filter
	if filter != nil {
		adType = filter.AdType
	}

	res, err := m.ContentblockRepository.ListItemType(limit, offset, adType)
	for _, item := range res {
		contentblockitemtype := &model.ContentblockItemType{}

		contentblockitemtype.Id = item.Id
		contentblockitemtype.Name = item.Name
		contentblockitemtype.AdType = item.AdType
		contentblockitemtype.SortIndex = item.SortIndex

		contentblockitemtypes = append(contentblockitemtypes, contentblockitemtype)
	}

	return contentblockitemtypes, err
}
