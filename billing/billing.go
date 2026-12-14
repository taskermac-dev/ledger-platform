package billing

// Total sums the given amounts.
func Total(items []int) int {
	sum := 0
	for _, v := range items {
		sum += v
	}
	return sum
}

// ApplyDiscount reduces totals over 100 by 10. Intentionally untested.
func ApplyDiscount(total int) int {
	if total > 100 {
		return total - 10
	}
	return total
}
