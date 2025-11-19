package utils

import "strings"

type ITabularReader interface {
	Read() (record []string, err error)
}

type TableReader struct {
	HeaderIndex   int
	TabularReader ITabularReader
	Headers       map[string]int
	Current       []string
	CurrentIndex  int
}

func NewTableReader(headerIndex int, tabularReader ITabularReader) *TableReader {

	return &TableReader{
		HeaderIndex:   headerIndex,
		TabularReader: tabularReader,
		CurrentIndex:  -1,
	}
}

func (m *TableReader) Read() bool {

	var fields []string
	var err error

	for m.CurrentIndex < m.HeaderIndex {

		fields, err = m.TabularReader.Read()

		if err != nil {
			return false
		}

		m.CurrentIndex++

		if m.CurrentIndex == m.HeaderIndex {
			m.Headers = map[string]int{}

			for i, field := range fields {
				m.Headers[strings.ToUpper(field)] = i
			}
		}
	}

	fields, err = m.TabularReader.Read()

	if err != nil {
		return false
	}

	m.CurrentIndex++

	m.Current = fields

	return true
}

func (m *TableReader) GetValue(name string) string {

	index, ok := m.Headers[strings.ToUpper(name)]

	if !ok {
		panic("Wrong field name : " + name)
	}

	return m.Current[index]
}

func (m *TableReader) CheckValue(name string) (string, bool) {

	index, ok := m.Headers[strings.ToUpper(name)]

	if !ok {
		//panic("Wrong field name : " + name)
		return "", false
	}

	return m.Current[index], true
}

func (m *TableReader) CheckCurrentRecord() bool {

	return len(m.Headers) == len(m.Current)
}
