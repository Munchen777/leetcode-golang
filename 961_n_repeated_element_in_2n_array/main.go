package main

func repeatedNTimes(nums []int) int {
    N := len(nums) / 2
    result := 2

    counter := make(map[int]int)
    for _, num := range nums {
        if _, found := counter[num]; !found {
            counter[num] = 1
            continue
        }
        counter[num]++
        if counter[num] == N {
            result = num
            break
        }
    }
    
    return result
}

func main() {
	repeatedNTimes([]int{1, 2, 3, 3})
}
