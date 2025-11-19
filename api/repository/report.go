package repository

import (
	"fmt"

	"github.com/jinzhu/gorm"
	. "roomres/api/model"
)

type ReportRepository struct {
	BaseRepository
}

func NewReportRepository(db *gorm.DB) *ReportRepository {
	rep := &ReportRepository{}
	rep.Db = db
	return rep
}

func (m *ReportRepository) FindReports(query string) (reports []*Report, err error) {
	db := m.GetConnection()
	err = db.Order("id DESC").Where("status = 1 and name like ?", "%"+query+"%").Find(&reports).Error
	return
}

func (m *ReportRepository) Find(id int) (report *Report, err error) {
	db := m.GetConnection()
	u := &Report{}
	err = db.First(u, id).Error
	return u, err
}

func (m *ReportRepository) Execute(query string) (results [][]string, err error) {
	db := m.GetConnection()

	rows, err := db.Raw(query).Rows()
	if err != nil {
		fmt.Println("Failed to run query", err)
		return
	}

	cols, err := rows.Columns()
	if err != nil {
		fmt.Println("Failed to get columns", err)
		return
	}

	for rows.Next() {
		// Create a slice of interface{}'s to represent each column,
		// and a second slice to contain pointers to each item in the columns slice.
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i, _ := range columns {
			columnPointers[i] = &columns[i]
		}

		// Scan the result into the column pointers...
		if err := rows.Scan(columnPointers...); err != nil {
			return nil, err
		}

		// Create our map, and retrieve the value for each column from the pointers slice,
		// storing it in the map with the name of the column as the key.
		m := []string{}
		for i, _ := range cols {
			val := columnPointers[i].(*interface{})
			m = append(m, convertString(*val))
		}

		// Outputs: map[columnName:value columnName2:value2 columnName3:value3 ...]
		results = append(results, m)
	}

	return results, nil
}

func (m *ReportRepository) Create(report *Report) (err error) {
	db := m.GetConnection()
	err = db.Create(report).Error
	return
}

func (m *ReportRepository) Update(report *Report) (err error) {
	db := m.GetConnection()
	err = db.Save(report).Error
	return
}

func (m *ReportRepository) Delete(id int) (err error) {
	db := m.GetConnection()
	u := &Report{}
	err = db.First(u, id).Error
	err = db.Delete(u).Error
	return
}

func convertString(data interface{}) string {

	switch data.(type) {
	case nil:
		return "null" // here v has type interface{}
	case int:
		return fmt.Sprintf("%d", data.(int))
	case int8:
		return fmt.Sprintf("%d", data.(int8))
	case int16:
		return fmt.Sprintf("%d", data.(int16))
	case int32:
		return fmt.Sprintf("%d", data.(int32))
	case int64:
		return fmt.Sprintf("%d", data.(int64))
	case uint:
		return fmt.Sprintf("%d", data.(uint))
	case uint8:
		return fmt.Sprintf("%d", data.(uint8))
	case uint16:
		return fmt.Sprintf("%d", data.(uint16))
	case uint32:
		return fmt.Sprintf("%d", data.(uint32))
	case uint64:
		return fmt.Sprintf("%d", data.(uint64))
	case float32:
		return fmt.Sprintf("%f", data.(float32))
	case float64:
		return fmt.Sprintf("%f", data.(float64))
	case bool:
		return fmt.Sprintf("%b", data.(bool))
	case string:
		return data.(string)
	case []byte:
		return fmt.Sprintf("%s", string(data.([]byte)))
	default:
		return fmt.Sprintf("%v", data)
	}
}
