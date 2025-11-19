package utils

import (
	"errors"
	"fmt"
)

type ITabularWriter interface {
	Write(record []string) error
	Flush()
}

type TableWriter struct {
	TableWriter  ITabularWriter
	Headers      map[string]int
	Current      []string
	CurrentIndex int
	DefaultValue string
}

func NewTableWriter(headers []string, defaultValue string, tabularWriter ITabularWriter) (*TableWriter, error) {

	tableWriter := &TableWriter{
		TableWriter:  tabularWriter,
		CurrentIndex: -1,
		DefaultValue: defaultValue,
		Headers: map[string]int{},
	}

	for i, header := range headers {
		tableWriter.Headers[header] = i
		tableWriter.Current = append(tableWriter.Current, header)
	}

	err := tableWriter.WriteCurrent()

	if err != nil {
		return nil, err
	}

	tableWriter.Flush()

	return tableWriter, nil
}

func (m *TableWriter) SetCurrentValue(columnName, value string) error {

	if index, ok := m.Headers[columnName]; ok {
		m.Current[index] = value

		return nil
	}

	return errors.New(fmt.Sprint("column ", columnName, " not found."))
}

func (m *TableWriter) WriteCurrent() error {

	err := m.TableWriter.Write(m.Current)

	if err == nil {
		for i := range m.Current {
			m.Current[i] = m.DefaultValue
		}
		m.CurrentIndex++
	}

	return err
}

func (m *TableWriter) Flush() {
	m.TableWriter.Flush()
}
