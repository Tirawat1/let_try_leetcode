func next(n int) int {
	sum := 0
	for n > 0 {
		d := n % 10
		sum += d * d
		n /= 10
	}
	return sum
}
func isHappy(n int) bool {
	seen := map[int]bool{}
	for n != 1 {
		if seen[n] {
			return false
		}
		seen[n] = true
		n = next(n)
	}
	return true

}