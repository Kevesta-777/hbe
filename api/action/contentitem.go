package action

import (
	"encoding/json"

	. "roomres/api/model"
	"roomres/api/repository"

	"github.com/jinzhu/gorm"
	"github.com/labstack/echo"
)

type ContentitemAction struct {
	Context               echo.Context
	ContentitemRepository *repository.ContentitemRepository
}

func NewContentitemAction(context echo.Context) *ContentitemAction {
	return &ContentitemAction{
		Context:               context,
		ContentitemRepository: repository.NewContentitemRepository(context.Get("db").(*gorm.DB)),
	}
}

func (m *ContentitemAction) GetContentitems(searchItem *ContentitemSearch) (contentitems []*Contentitem, totalCount int, err error) {

	contentitems, totalCount, err = m.ContentitemRepository.FindContentitems(searchItem)
	return
}

func (m *ContentitemAction) GetContentitem(id int) (*Contentitem, error) {
	return m.ContentitemRepository.Find(id)
}

func (m *ContentitemAction) ContentitemJsonExport(searchItem *ContentitemReportRequest) ([]byte, error) {
	return m.ContentitemRepository.ContentitemJsonExport(searchItem)
}

func (m *ContentitemAction) CreateContentitem(contentitem *ContentitemForWrite) error {
	return m.ContentitemRepository.Create(contentitem)
}

func (m *ContentitemAction) UpdateContentitem(contentitem *Contentitem) error {
	var err error
	var itemValue []byte

	oldContentitem, err := m.GetContentitem(contentitem.Id)

	if err != nil {
		return err
	}

	oldContentitem.ItemName = contentitem.ItemName

	if contentitem.ContentTypeId == 1 {
		itemValue, err = json.Marshal(contentitem.FaqInfo)
	} else if contentitem.ContentTypeId == 3 {
		itemValue, err = json.Marshal(contentitem.PolicyInfo)
	} else {
		itemValue, err = json.Marshal(contentitem.TCInfo)
	}

	if err != nil {
		return err
	} else {
		oldContentitem.ItemValue = string(itemValue)
	}

	return m.ContentitemRepository.Update(oldContentitem)
}

func (m *ContentitemAction) DeleteContentitem(id int) error {
	return m.ContentitemRepository.Delete(id)
}
