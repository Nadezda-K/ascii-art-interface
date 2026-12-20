package codec_test

import (
	"web-decoder/codec"
	"testing"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"Normal string", "abcabc", "abcabc"},
		{"Normal string", "abcabcabcabc", "[4 abc]"},
		{"Normal string", "abcabcabcabc          abcabcabcabc", "[4 abc][10  ][4 abc]"},
		{"Normal string", "aaabbbbbccdddddddddddd", "aaabbbbbcc[12 d]"},
		{"Normal string", "xyz", "xyz"},
		{"Empty string", "", ""},
	}

	for _, tc := range tests {
		gotStr, _ := codec.Encode(tc.input)
		if gotStr != tc.want {
			t.Errorf("%s: got - %v, want - %v", tc.name, gotStr, tc.want)
		}
	}
}
