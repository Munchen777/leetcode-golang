package main

func partition(data []int, low, high int) int {
    pivot := data[high]
    i := low

    for j := low; j < high; j++ {
        if data[j] < pivot {
            data[i], data[j] = data[j], data[i]
            i++
        }
    }

    data[i], data[high] = data[high], data[i]
    return i
}

func QuickSort(data []int, low, high int) {
    if low < high {
        p := partition(data, low, high)
        QuickSort(data, low, p-1)
        QuickSort(data, p+1, high)
    }
}

func findMin(nums []int) int {
    if sort.IntsAreSorted(nums) {
        return nums[0]
    }

    QuickSort(nums, 0, len(nums) -1)
    return nums[0]
}

func main() {
  fmt.Println(findMin([]int{4, 5, 6, 7, 0, 1, 2}))
}
