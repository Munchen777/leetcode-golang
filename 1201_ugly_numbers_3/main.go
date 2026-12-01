func gcd(a, b int) int {
	if b == 0 {
		return a
	}
	return gcd(b, a%b)
}

func lcm(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	res := (a / gcd(a, b)) * b
	if res < 0 {
		return -res
	}
	return res
}

func isFeasible(x, a, b, c, ab, bc, ac, abc, n int) bool {
    count := (x/a) + (x/b) + (x/c) - (x/ab) - (x/bc) - (x/ac) + (x/abc)
    return count >= n
}

func nthUglyNumber(n int, a int, b int, c int) int {
    ab := lcm(a, b)
    bc := lcm(b, c)
    ac := lcm(a, c)
    abc := lcm(ab, c)

	left, right := 1, 2 * int(math.Pow(10, 9))
    index := -1

	for left <= right {
        mid := (left + right) / 2
        if isFeasible(mid, a, b, c, ab, bc, ac, abc, n) {
            index = mid
            right = mid - 1
        } else {
            left = mid + 1
        }
	}

    return index
}
