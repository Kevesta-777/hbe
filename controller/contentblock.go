package controller

import (
	"roomres/action"
	"roomres/model"
	"roomres/rrcontext"
)

type ContentblockController struct {
	Context *rrcontext.Context

	ContentblockAction *action.ContentblockAction
}

func NewContentblockController(context *rrcontext.Context) *ContentblockController {
	return &ContentblockController{
		Context: context,

		ContentblockAction: action.NewContentblockAction(context),
	}
}

func (m *ContentblockController) GetContentblocks(searchItem *model.ContentblockSearch) *JsonResponse {

	contentblocks, totalCount, err := m.ContentblockAction.GetContentblocks(searchItem)

	if err == nil {
		return &JsonResponse{
			Body: &model.ContentblockPage{
				Total:            totalCount,
				Offset:           searchItem.Offset,
				PageSize:         searchItem.Limit,
				ContentblockList: contentblocks,
			},
			Error: nil,
		}
	} else {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

}

func (m *ContentblockController) GetContentblock(contentblock *model.Contentblock) *JsonResponse {

	contentblock = m.ContentblockAction.GetContentblock(contentblock)

	return &JsonResponse{
		Body: contentblock,
	}
}

func (m *ContentblockController) CreateContentblock(contentblock *model.Contentblock) *JsonResponse {

	res := m.ContentblockAction.CreateContentblock(contentblock)

	return &JsonResponse{
		Body: res,
	}
}

func (m *ContentblockController) UpdateContentblock(contentblock *model.Contentblock) *JsonResponse {

	contentblock = m.ContentblockAction.UpdateContentblock(contentblock)

	return &JsonResponse{
		Body: contentblock,
	}
}

func (m *ContentblockController) DeleteContentblock(id int) error {

	err := m.ContentblockAction.DeleteContentblock(id)

	return err
}

func (m *ContentblockController) ContentblockIsExist(req *model.ContentblockIsExist) *JsonResponse {

	res := m.ContentblockAction.ContentblockIsExist(req)

	return &JsonResponse{
		Body: res,
	}
}

func (m *ContentblockController) GetContentblockAds(searchItem *model.ContentblockAdSearch) *JsonResponse {

	contentblockAds, totalCount, err := m.ContentblockAction.GetContentblockAds(searchItem)

	if err == nil {
		return &JsonResponse{
			Body: &model.ContentblockAdPage{
				Total:              totalCount,
				Offset:             searchItem.Offset,
				PageSize:           searchItem.Limit,
				ContentblockAdList: contentblockAds,
			},
			Error: nil,
		}
	} else {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

}

func (m *ContentblockController) GetContentblockAd(contentblockAd *model.ContentblockAd) *JsonResponse {

	contentblockAd = m.ContentblockAction.GetContentblockAd(contentblockAd)

	return &JsonResponse{
		Body: contentblockAd,
	}
}

func (m *ContentblockController) GetContentblockAdReport(request *model.ContentblockAdReportRequest) *JsonResponse {

	report := m.ContentblockAction.GetContentblockAdReport(request)

	return &JsonResponse{
		Body: report,
	}
}

func (m *ContentblockController) CreateContentblockAd(contentblockAd *model.ContentblockAd) *JsonResponse {

	res := m.ContentblockAction.CreateContentblockAd(contentblockAd)

	return &JsonResponse{
		Body: res,
	}
}

func (m *ContentblockController) UpdateContentblockAd(contentblockAd *model.ContentblockAd) *JsonResponse {

	contentblockAd = m.ContentblockAction.UpdateContentblockAd(contentblockAd)

	return &JsonResponse{
		Body: contentblockAd,
	}
}

func (m *ContentblockController) DeleteContentblockAd(id int) error {

	err := m.ContentblockAction.DeleteContentblockAd(id)

	return err
}

func (m *ContentblockController) GetContentblockItem(id int) *JsonResponse {

	res := m.ContentblockAction.GetContentblockItem(id)

	return &JsonResponse{
		Body: res,
	}
}

func (m *ContentblockController) CreateContentblockItem(contentblock *model.ContentblockItem) *JsonResponse {

	res := m.ContentblockAction.CreateContentblockItem(contentblock)

	return &JsonResponse{
		Body: res,
	}
}

func (m *ContentblockController) UpdateContentblockItem(contentblock *model.ContentblockItem) *JsonResponse {

	res := m.ContentblockAction.UpdateContentblockItem(contentblock)

	return &JsonResponse{
		Body: res,
	}
}

func (m *ContentblockController) DeleteContentblockItem(id int) error {

	err := m.ContentblockAction.DeleteContentblockItem(id)

	return err
}

func (m *ContentblockController) GetContentblockItemTypes(searchItem *model.ContentblockItemTypeSearch) *JsonResponse {

	contentblockitemtypes, err := m.ContentblockAction.GetContentblockItemTypes(searchItem)

	if err == nil {
		return &JsonResponse{
			Body:  contentblockitemtypes,
			Error: nil,
		}
	} else {
		return &JsonResponse{
			Error: &JsonResponseError{Message: "Operation is not allowed"},
		}
	}

}
