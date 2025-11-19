package repository

import (
	"errors"
	"fmt"
)

type GenericReport struct {
	Columns []string

	Rows [][]interface{}
}

type IReportRepository interface {
	GetReport(sqlStatement string) *GenericReport
	GetReportRowBased(sqlStatement string, callback func(genericReport *GenericReport, rowIndex int, row []interface{})) error
}

type ReportRepository struct {
	BaseRepository
}

func NewReportRepository(repositoryConnectionSettings *RepositoryConnectionSettings) *ReportRepository {

	rep := &ReportRepository{}

	rep.RepositoryConnectionSettings = repositoryConnectionSettings

	return rep
}

func (m *ReportRepository) GetReport(sqlStatement string) *GenericReport {

	ormDb := m.GetConnection()

	report := &GenericReport{Rows: [][]interface{}{}}

	rows, err := ormDb.Raw(sqlStatement).Rows()
	if err != nil {
		fmt.Println("Failed to run query", err)
		return nil
	}

	report.Columns, err = rows.Columns()
	if err != nil {
		fmt.Println("Failed to get columns", err)
		return nil
	}

	for rows.Next() {
		// Create a slice of interface{}'s to represent each column,
		// and a second slice to contain pointers to each item in the columns slice.
		columns := make([]interface{}, len(report.Columns))
		columnPointers := make([]interface{}, len(report.Columns))
		for i, _ := range columns {
			columnPointers[i] = &columns[i]
		}

		// Scan the result into the column pointers...
		if err := rows.Scan(columnPointers...); err != nil {
			fmt.Println("Failed to run query", err)
			return nil
		}

		// Create our map, and retrieve the value for each column from the pointers slice,
		// storing it in the map with the name of the column as the key.
		m := []interface{}{}
		for i, _ := range report.Columns {
			m = append(m, *columnPointers[i].(*interface{}))
		}

		report.Rows = append(report.Rows, m)
	}

	return report
}

func (m *ReportRepository) GetReportRowBased(sqlStatement string, callback func(genericReport *GenericReport, rowIndex int, row []interface{})) error {

	ormDb := m.GetConnection()

	report := &GenericReport{Rows: [][]interface{}{}}

	rows, err := ormDb.Raw(sqlStatement).Rows()
	if err != nil {
		fmt.Println("Failed to run query", err)
		fmt.Println(sqlStatement)
		return errors.New("failed")
	}

	report.Columns, err = rows.Columns()
	if err != nil {
		fmt.Println("Failed to get columns", err)
		fmt.Println(sqlStatement)
		return errors.New("failed")
	}

	rowIndex := 0

	for rows.Next() {
		// Create a slice of interface{}'s to represent each column,
		// and a second slice to contain pointers to each item in the columns slice.
		columns := make([]interface{}, len(report.Columns))
		columnPointers := make([]interface{}, len(report.Columns))
		for i, _ := range columns {
			columnPointers[i] = &columns[i]
		}

		// Scan the result into the column pointers...
		if err := rows.Scan(columnPointers...); err != nil {
			fmt.Println("Failed to run query", err)
			return errors.New("failed")
		}

		// Create our map, and retrieve the value for each column from the pointers slice,
		// storing it in the map with the name of the column as the key.
		m := []interface{}{}
		for i, _ := range report.Columns {
			m = append(m, *columnPointers[i].(*interface{}))
		}

		//report.Rows = append(report.Rows, m)
		callback(report, rowIndex, m)

		rowIndex++
	}

	return nil
}
