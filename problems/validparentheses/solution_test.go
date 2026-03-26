package validparentheses

import "testing"

func TestIsValid(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{input: "()", want: true},
		{input: "()[]{}", want: true},
		{input: "(]", want: false},
		{input: "([)]", want: false},
		{input: "{[]}", want: true},
		{input: "", want: true},
		{input: "abc", want: false},
	}

	for _, tc := range tests {
		got := IsValid(tc.input)
		if got != tc.want {
			t.Fatalf("IsValid(%q)=%v want=%v", tc.input, got, tc.want)
		}
	}
}

