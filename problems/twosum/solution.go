package twosum

// TwoSum returns indices of two numbers adding up to target.
// If no solution exists, it returns an empty slice.
func TwoSum(nums []int, target int) []int {
	seen := make(map[int]int, len(nums))
	for i, value := range nums {
		need := target - value
		if j, ok := seen[need]; ok {
			return []int{j, i}
		}
		seen[value] = i
	}
	return []int{}
}

