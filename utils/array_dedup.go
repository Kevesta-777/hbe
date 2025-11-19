package utils

func RemoveDuplicates[T any](items []*T, keyGenerator func(item *T) string) []*T {

	itemsIndexed := map[string]*T{}

	for _, item := range items {

		key := keyGenerator(item)

		if _, ok := itemsIndexed[key]; ok {
			continue
		}

		itemsIndexed[key] = item
	}

	itemsDeduped := []*T{}

	for _, item := range itemsIndexed {
		itemsDeduped = append(itemsDeduped, item)
	}

	return itemsDeduped
}

func RemoveDuplicatesWithKeyVariator[T any](
	items []*T,
	keyGenerator func(item *T) string,
	keyVariator func(item *T) []string,
	emptyVariatorKey string,
	better func(itemA *T, itemB *T) bool) []*T {

	itemsIndexed := map[string][]*T{}

	for _, item := range items {

		keys := keyVariator(item)

		for _, key := range keys {

			if key == emptyVariatorKey {
				continue
			}

			if _, ok := itemsIndexed[key]; !ok {

				itemsIndexed[key] = []*T{item}
			} else {

				itemsIndexed[key] = append(itemsIndexed[key], item)
			}
		}
	}

	itemsIndexedDeduped := map[string]*T{}

	for _, items := range itemsIndexed {

		var bestItem *T

		if len(items) == 1 {
			bestItem = items[0]
		} else {
			bestItem = findBestItem(items, better)
		}

		key := keyGenerator(bestItem)

		if _, ok := itemsIndexedDeduped[key]; ok {

			if better(bestItem, itemsIndexedDeduped[key]) {
				itemsIndexedDeduped[key] = bestItem
			}

			continue
		}

		itemsIndexedDeduped[key] = bestItem
	}

	itemsDeduped := []*T{}

	for _, item := range itemsIndexedDeduped {
		itemsDeduped = append(itemsDeduped, item)
	}

	return itemsDeduped
}

func findBestItem[T any](items []*T, better func(itemA *T, itemB *T) bool) *T {

	bestItem := items[0]

	for i := 1; i < len(items); i++ {

		if better(items[i], bestItem) {
			bestItem = items[i]
		}
	}

	return bestItem
}
