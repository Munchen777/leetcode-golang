package main

func countNegatives(grid [][]int) int {
	var result int
	N, M := len(grid), len(grid[0])

	for i := N - 1; i >= 0; i-- {
		for j := M - 1; j >= 0; j-- {
			if grid[i][j] < 0 {
				result++
			}
		}
	}
	return result
}

func main() {
	countNegatives([][]int{
		{4, 3, 2, -1},
		{3, 2, 1, -1},
		{1, 1, -1, -2},
		{-1, -1, -2, -3},
	})
}
