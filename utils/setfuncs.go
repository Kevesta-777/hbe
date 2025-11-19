package utils

func SetFuncIn(value interface{}, params []interface{}) bool {

	for _, param := range params {
		if param == value {
			return true
		}
	}

	return false
}

type SetContainer struct {
	Items []*SetItem
}

type SetItem struct {
	Elements []string
}

func RemoveEmptySets(setContainer *SetContainer) *SetContainer {

	result := &SetContainer{Items: []*SetItem{}}

	for _, item := range setContainer.Items {

		if len(item.Elements) > 0 {

			result.Items = append(result.Items, item)
		}
	}

	return result
}

func GetElementIndex(setContainer *SetContainer) map[string]int {

	elementIndex := map[string]int{}

	for _, item := range setContainer.Items {

		for _, element := range item.Elements {

			if _, ok := elementIndex[element]; !ok {
				elementIndex[element] = 1
			} else {
				elementIndex[element]++
			}
		}
	}

	return elementIndex
}

func CalculateSetIntersection(setContainer *SetContainer) *SetItem {

	result := &SetItem{Elements: []string{}}

	elementIndex := GetElementIndex(setContainer)

	for element, count := range elementIndex {

		if count == len(setContainer.Items) {

			result.Elements = append(result.Elements, element)
		}
	}

	return result
}

func CalculateSetUnion(setContainer *SetContainer) *SetItem {

	result := &SetItem{Elements: []string{}}

	elementIndex := GetElementIndex(setContainer)

	for element, count := range elementIndex {

		if count > 0 {

			result.Elements = append(result.Elements, element)
		}
	}

	return result
}