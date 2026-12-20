package codec_test

import (
	"web-decoder/codec"
	"slices"
	"testing"
)

func TestCheckInputString(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"Normal string", "[5 #][5 -_]-[5 #]", "nil"},
		{"Empty string", "", "string is empty"},
		{"Nested string", "[5 #][5 -_]-[[5 #]]", "string contains nested brackets"},
		{"Unclosed brackets", "[5 #][5 -_-[5 #]", "string contains nested brackets"},
		{"Unclosed brackets at the end", "[5 #][5 -_]-[5 #", "string contains unclosed brackets"},
		{"']' is outside of group", "[5 #][5 -_]-]5 #]", "unexpected ']'"},
		{"No space separator", "[5#][5 -_]-[5#]", "nil"},
		{"Empty group", "[5 #]-[]", "nil"},
		{"Only space in group", "[ ][ ]-[]", "nil"},
	}

	for _, tc := range tests {
		got := codec.CheckInputString(tc.input)

		if tc.want == "nil" {
			if got != nil {
				t.Errorf("%s: got - %s, want - %s", tc.name, got, tc.want)
			}
		} else {
			if got.Error() != tc.want {
				t.Errorf("%s: got - %s, want - %s", tc.name, got, tc.want)
			}
		}
	}
}

func TestSplitParts(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []codec.Part
	}{
		{
			"Normal string, one group", "[5 #]", []codec.Part{{Value: "5 #", InBrackets: true}},
		},
		{
			"Normal string", "[5 #][5 -_]-[5 #]",
			[]codec.Part{
				{Value: "5 #", InBrackets: true},
				{Value: "5 -_", InBrackets: true},
				{Value: "-", InBrackets: false},
				{Value: "5 #", InBrackets: true},
			},
		},
		{
			"No space separator", "[5#][5 -_]-[5#]",
			[]codec.Part{
				{Value: "5#", InBrackets: true},
				{Value: "5 -_", InBrackets: true},
				{Value: "-", InBrackets: false},
				{Value: "5#", InBrackets: true},
			},
		},
		{
			"Empty group", "[5 #]-[]",
			[]codec.Part{
				{Value: "5 #", InBrackets: true},
				{Value: "-", InBrackets: false},
			},
		},
		{
			"Only space in group", "[ ][ ]-[]",
			[]codec.Part{
				{Value: " ", InBrackets: true},
				{Value: " ", InBrackets: true},
				{Value: "-", InBrackets: false},
			},
		},
	}

	for _, tc := range tests {
		got := codec.SplitParts(tc.input)

		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: got - %v, want - %v", tc.name, got, tc.want)
		}
	}
}
