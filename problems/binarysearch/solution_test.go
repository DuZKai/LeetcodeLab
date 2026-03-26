package binarysearch

import "testing"

func TestSearch(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   int
	}{
		{name: "found middle", nums: []int{-1, 0, 3, 5, 9, 12}, target: 9, want: 4},
		{name: "not found", nums: []int{-1, 0, 3, 5, 9, 12}, target: 2, want: -1},
		{name: "first", nums: []int{1, 2, 3, 4, 5}, target: 1, want: 0},
		{name: "last", nums: []int{1, 2, 3, 4, 5}, target: 5, want: 4},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Search(tc.nums, tc.target)
			if got != tc.want {
				t.Fatalf("Search(%v,%d)=%d want=%d", tc.nums, tc.target, got, tc.want)
			}
		})
	}
}

