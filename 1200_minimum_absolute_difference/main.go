package main

import (
	"math"
	"sort"
)

func minimumAbsDifference(arr []int) [][]int {
	var result [][]int

	// 1, 2, 3, 4
	sort.Ints(arr)

	minDiff := int(math.Abs(float64(arr[0] - arr[1])))

	for i := 0; i+1 < len(arr); i++ {
		currDiff := int(math.Abs(float64(arr[i] - arr[i+1])))
		if currDiff < minDiff {
			minDiff = currDiff
		}
	}

	for i := 0; i+1 < len(arr); i++ {
		currDiff := int(math.Abs(float64(arr[i] - arr[i+1])))
		if currDiff == minDiff {
			temp := []int{arr[i], arr[i+1]}
			sort.Ints(temp)
			result = append(result, temp)
		}
	}
	return result
}

func main() {
	minimumAbsDifference([]int{
		4, 2, 1, 3,
	})
}
