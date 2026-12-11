package main

import "fmt"

func countingSort(arr []int, a, b int) {
	counts := make([]int, b-a+1)
	for _, x := range arr {
		counts[x-a]++
	}
	insertIndex := 0
	for i, count := range counts {
		for j := 0; j < count; j++ {
			arr[insertIndex] = a + i
			insertIndex++
		}
	}
}

func main() {
	arr := []int{4, 2, 2, 8, 3, 3, 1}
	countingSort(arr, 1, 8)
	fmt.Print(arr)
}
