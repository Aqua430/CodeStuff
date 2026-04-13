package binarysearch

func LinearSearch(list []int, item int) int {
	for i, v := range list {
		if v == item {
			return i
		}
	}
	return -1
}
