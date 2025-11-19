package repository

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"roomres/api/model"

	"github.com/jinzhu/gorm"
)

type ContentitemRepository struct {
	BaseRepository
}

func NewContentitemRepository(db *gorm.DB) *ContentitemRepository {
	rep := &ContentitemRepository{}
	rep.Db = db
	return rep
}

func (m *ContentitemRepository) FindContentitems(searchItem *model.ContentitemSearch) (contentitems []*model.Contentitem, count int, err error) {
	db := m.GetConnection()
	query := &bytes.Buffer{}
	newContentitems := []*model.Contentitem{}
	queryStr := searchItem.Query

	res := db.Model(&model.Contentitem{})

	whereStr := ""
	var args []interface{}

	queryInt, err := strconv.ParseInt(queryStr, 10, 64)

	if err == nil {
		query.WriteString("id = ? or content_type_id = ?")
		args = append(args, queryInt)
		args = append(args, queryInt)
	} else {
		if queryStr != "" {
			query.WriteString("UPPER(item_name) like ?")
			args = append(args, "%"+strings.ToUpper(queryStr)+"%")
		} else {
			query.WriteString("1=1")
		}
	}

	whereStr = fmt.Sprintf("%s", query.String())

	err = res.Where(whereStr, args...).Count(&count).Error

	if err == nil {
		if count > 0 {
			err = res.Order("id").Where(whereStr, args...).Find(&contentitems).Error
		} else {
			if queryStr != "" {
				query = &bytes.Buffer{}
				args = []interface{}{}
				query.WriteString("to_tsvector('english', id || ' ' ||  content_type_id || ' ' ||  item_name) @@ to_tsquery('english', ?)")
				whereStr = fmt.Sprintf("%s", query.String())

				err = res.Where(whereStr, queryStr).Count(&count).Error
				if count > 0 && err == nil {
					err = res.Order("id").Where(whereStr, queryStr).Find(&contentitems).Error
				}
			} else {
				return nil, 0, nil
			}
		}
	}

	for _, contentitem := range contentitems {
		faq := &model.FaqInfo{}
		policy := &model.PolicyInfo{}
		tc := &model.TCInfo{}
		if contentitem.ContentTypeId == 1 {
			json.Unmarshal([]byte(contentitem.ItemValue), &faq)
			contentitem.FaqInfo = faq
		} else if contentitem.ContentTypeId == 3 {
			json.Unmarshal([]byte(contentitem.ItemValue), &policy)
			contentitem.PolicyInfo = policy
		} else {
			json.Unmarshal([]byte(contentitem.ItemValue), &tc)
			contentitem.TCInfo = tc
		}

		newContentitems = append(newContentitems, contentitem)
		contentitem.ItemValue = ""
	}

	return newContentitems, count, nil
}

func (m *ContentitemRepository) Find(id int) (contentitem *model.Contentitem, err error) {
	db := m.GetConnection()
	newContentitem := &model.Contentitem{}
	c := &model.Contentitem{}
	err = db.First(c, id).Error

	faq := &model.FaqInfo{}
	policy := &model.PolicyInfo{}
	tc := &model.TCInfo{}

	newContentitem.Id = c.Id
	newContentitem.ContentTypeId = c.ContentTypeId
	newContentitem.ItemName = c.ItemName

	if c.ContentTypeId == 1 {
		json.Unmarshal([]byte(c.ItemValue), &faq)
		newContentitem.FaqInfo = faq
	} else if c.ContentTypeId == 3 {
		json.Unmarshal([]byte(c.ItemValue), &policy)
		newContentitem.PolicyInfo = policy
	} else {
		json.Unmarshal([]byte(c.ItemValue), &tc)
		newContentitem.TCInfo = tc
	}

	return newContentitem, err
}

func (m *ContentitemRepository) ContentitemJsonExport(searchItem *model.ContentitemReportRequest) (jsonData []byte, err error) {
	db := m.GetConnection()

	id := searchItem.Id
	contentTypeId := searchItem.ContentTypeId

	c := &model.Contentitem{}
	err = db.First(c, id).Error

	faq := &model.FaqInfo{}
	policy := &model.PolicyInfo{}
	tc := &model.TCInfo{}

	if contentTypeId == 1 {
		json.Unmarshal([]byte(c.ItemValue), &faq)
		jsonData, err = json.MarshalIndent(faq, "", "    ")
	} else if contentTypeId == 3 {
		json.Unmarshal([]byte(c.ItemValue), &policy)
		jsonData, err = json.MarshalIndent(policy, "", "    ")
	} else {
		json.Unmarshal([]byte(c.ItemValue), &tc)
		jsonData, err = json.MarshalIndent(tc, "", "    ")
	}

	return jsonData, err
}

func (m *ContentitemRepository) Create(contentitem *model.ContentitemForWrite) (err error) {
	db := m.GetConnection()
	fmt.Println("contentitem.ItemValue", contentitem.ItemValue)
	// contentitem.ItemValue, _ = url.QueryUnescape(contentitem.ItemValue)
	// fmt.Println("contentitem.ItemValue2", contentitem.ItemValue)
	db.Table("contentitem").Create(contentitem)
	return
}

func (m *ContentitemRepository) Update(contentitem *model.Contentitem) (err error) {
	db := m.GetConnection()
	err = db.Save(contentitem).Error
	err = nil
	return
}

func (m *ContentitemRepository) Delete(id int) (err error) {
	db := m.GetConnection()
	u := &model.Contentitem{}
	err = db.First(u, id).Error
	err = db.Delete(u).Error
	return
}
