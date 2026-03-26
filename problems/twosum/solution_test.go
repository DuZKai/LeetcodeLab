package twosum

import "testing"

func TestTwoSum(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   []int
	}{
		{name: "basic", nums: []int{2, 7, 11, 15}, target: 9, want: []int{0, 1}},
		{name: "duplicate", nums: []int{3, 3}, target: 6, want: []int{0, 1}},
		{name: "negative", nums: []int{-1, -2, -3, -4, -5}, target: -8, want: []int{2, 4}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := TwoSum(tc.nums, tc.target)
			if len(got) != len(tc.want) {
				t.Fatalf("len(got)=%d len(want)=%d got=%v", len(got), len(tc.want), got)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("got=%v want=%v", got, tc.want)
				}
			}
		})
	}
}

func TestTwoSumNoMatch(t *testing.T) {
	got := TwoSum([]int{1, 2, 3}, 100)
	if len(got) != 0 {
		t.Fatalf("expected empty result, got=%v", got)
	}
}

