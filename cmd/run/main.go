package main

import (
	"fmt"

	"LeetcodeLab/problems/binarysearch"
	"LeetcodeLab/problems/twosum"
	"LeetcodeLab/problems/validparentheses"
)

func main() {
	indices := twosum.TwoSum([]int{2, 7, 11, 15}, 9)
	fmt.Printf("TwoSum([2,7,11,15],9) => %v\n", indices)

	fmt.Printf("IsValid(\"()[]{}\") => %v\n", validparentheses.IsValid("()[]{}"))
	fmt.Printf("IsValid(\"(]\") => %v\n", validparentheses.IsValid("(]"))

	idx := binarysearch.Search([]int{-1, 0, 3, 5, 9, 12}, 9)
	fmt.Printf("Search([-1,0,3,5,9,12],9) => %d\n", idx)
}
