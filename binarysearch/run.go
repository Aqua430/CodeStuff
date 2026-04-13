package main

import (
	search "binarysearch/search"
	"fmt"
)

func main() {
	list := []int{9, 2, 3, 5, 4, 3, 2, 6, 7}
	index := search.BinarySearch(list, 7)
	fmt.Println("Индекс элемента 7: ", index)
}
