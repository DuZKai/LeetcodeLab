# Agent Task Templates

Use these templates when creating tasks in CodeTraceLab.

## 1) Bug Fix - Two Sum

- Title: Fix Two Sum edge cases
- Type: `BUG_FIX`
- Input context: `TwoSum should support duplicate values and no-solution fallback.`
- Expected output: `Return correct index pairs and stable behavior for no-match case.`
- Acceptance rules: `go test ./problems/twosum -count=1`

## 2) Feature Enhancement - Valid Parentheses

- Title: Add detailed validation helper for invalid tokens
- Type: `FEATURE_ENHANCEMENT`
- Input context: `Need utility that identifies first invalid rune position.`
- Expected output: `Add helper without breaking existing IsValid behavior.`
- Acceptance rules: `go test ./problems/validparentheses -count=1`

## 3) Zero to One - Binary Search Variant

- Title: Implement lower_bound and upper_bound
- Type: `ZERO_TO_ONE`
- Input context: `Need APIs for first >= target and first > target.`
- Expected output: `Functions with full unit tests.`
- Acceptance rules: `go test ./problems/binarysearch -count=1`

