package action

import (
	"roomres/model"
)

func (m *DashboardAction) GetContentBlock(request *model.ContentBlockRequest) *model.ContentBlockResponse {

	response := &model.ContentBlockResponse{
		ContentBlockItems: []*model.ContentBlockItem{},
	}

	contentBlockItems := m.ContentblockRepository.GetContentBlockItemsForDashboard(request.AffiliateProfileId, request.ProfileId, request.ContentblockItemType)

	for _, contentBlockItem := range contentBlockItems {
		response.ContentBlockItems = append(response.ContentBlockItems, &model.ContentBlockItem{
			ContentBlockId:           contentBlockItem.ContentblockId,
			ContentBlockItemId:       contentBlockItem.Id,
			ContentBlockAdId:         contentBlockItem.ContentblockAdId,
			ImageUrl:                 contentBlockItem.ImageUrl,
			DestinationUrl:           contentBlockItem.DestinationUrl,
			Title:                    contentBlockItem.Title,
			Message:                  contentBlockItem.Message,
			AdType:                   contentBlockItem.AdType,
			OrderIndex:               contentBlockItem.OrderIndex,
			ContentblockItemTypeName: contentBlockItem.ContentblockItemTypeName,
		})
	}

	return response

}
