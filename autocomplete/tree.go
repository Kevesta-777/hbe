package autocomplete

import "fmt"

type ITreePosValue interface {
	Check(value interface{}) bool
}

type TreePos struct {
	Positions []*TreePos

	Values []ITreePosValue
}

func New(numPositions int) *TreePos {
	return &TreePos{Positions: make([]*TreePos, numPositions)}
}

func (m *TreePos) WalkTree(analyse func(treePos *TreePos)) {
	analyse(m)
	for _, pos := range m.Positions {
		if pos != nil {
			pos.WalkTree(analyse)
		}
	}
}

func (m *TreePos) Walk() {

	if len(m.Values) > 0 {
		fmt.Printf("walk values %v \n", m.Values)
	}

	for i := 0; i < len(m.Positions); i++ {

		if nextPos := m.Positions[i]; nextPos != nil {

			fmt.Printf("walk %d \n", i)

			nextPos.Walk()
		}
	}
}

func (m *TreePos) CollectItems() []ITreePosValue {

	items := []ITreePosValue{}

	collectFunc := func(treePos *TreePos) {

		items = append(items, treePos.Values...)
	}

	m.WalkTree(collectFunc)

	return items
}

func (m *TreePos) FindPos(positions []int) *TreePos {

	currentPos := m

	for i, posIndex := range positions {

		if currentPos.Positions[posIndex] != nil {

			currentPos = currentPos.Positions[posIndex]
		} else {

			return currentPos
		}

		if i == len(positions)-1 {
			//fmt.Printf("found 2 %v \n", currentPos.Values)

			return currentPos
		}
	}

	return m
}
