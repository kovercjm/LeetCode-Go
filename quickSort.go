package main

import "fmt"

func quickSort(array []int) {
	if len(array) <= 1 {
		return
	}
	pivot, i, j := array[0], 1, len(array)
	for i < j {
		for array[i] <= pivot && i < j {
			i++
		}
		for array[j] >= pivot && i < j {
			j--
		}
		array[i], array[j] = array[j], array[i]
	}
	array[0], array[i] = array[i], array[0]
	quickSort(array[:i-1])
	quickSort(array[i+1:])
}

func main() {
	array := []int{3, 2, 1, 5, 6, 4}
	quickSort(array)
	fmt.Println(array)
}
