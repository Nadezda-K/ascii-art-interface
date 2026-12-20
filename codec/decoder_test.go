package codec_test

import (
	"web-decoder/codec"
	"testing"
)

func TestParseGroup(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantInt int
		wantStr string
		wantErr string
	}{
		{"Normal string", "5 #", 5, "#", "nil"},
		{"Empty string", "", 0, "", "Error\n<count> and <string> aren't separated by a single space"},
		{"Only whitespace", " ", 0, "", "Error\n<count> is not a number"},
		{"10 whitespaces", "10  ", 10, " ", "nil"},
		{"Not a number", "k 2", 0, "2", "Error\n<count> is not a number"},
		{"Negative count", "-5 #", -5, "#", "Error\n<count> should be 0 or more"},
		{"Zero count", "0 #", 0, "#", "nil"},
	}

	for _, tc := range tests {
		gotInt, gotStr, gotErr := codec.ParseGroup(tc.input)

		if tc.wantErr == "nil" {
			if gotErr != nil || gotInt != tc.wantInt || gotStr != tc.wantStr {
				t.Errorf("%s: \ngot - %d:%s, \nwant - %d:%s",
					tc.name, gotInt, gotStr, tc.wantInt, tc.wantStr)
			}
		} else {
			if gotErr.Error() != tc.wantErr || gotInt != tc.wantInt || gotStr != tc.wantStr {
				t.Errorf("%s: \ngot - %d:%s:%s, \nwant - %d:%s:%s",
					tc.name, gotInt, gotStr, gotErr.Error(), tc.wantInt, tc.wantStr, tc.wantErr)
			}
		}
	}
}

func TestPrintGroup(t *testing.T) {
	tests := []struct {
		name  string
		input codec.Part
		want  string
	}{
		{"Normal group in bracket", codec.Part{Value: "5 #", InBrackets: true}, "#####"},
		{"Normal group in bracket", codec.Part{Value: "5 -_", InBrackets: true}, "-_-_-_-_-_"},
		{"Normal group not in bracket", codec.Part{Value: "5 -_", InBrackets: false}, "5 -_"},
		{"Normal group not in bracket", codec.Part{Value: "5 #", InBrackets: false}, "5 #"},
		{"Malformed group in bracket", codec.Part{Value: "5#", InBrackets: true}, "5 #"},
	}

	for _, tc := range tests {
		gotStr, gotErr := codec.PrintGroup(tc.input)
		if gotErr == nil {
			if gotStr != tc.want {
				t.Errorf("%s: got - %v, want - %v", tc.name, gotStr, tc.want)
			}
		}
	}
}

func TestDecode(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"Normal string", "[5 #][5 -_]-[5 #]", "#####-_-_-_-_-_-#####"},
		{"Empty string", "", ""},
		{"Nested string", "[5 #][5 -_]-[[5 #]]", ""},
		{"No space separator", "[5#][5 -_]-[5#]", ""},
		{"Empty group", "[5 #]-[]", "#####-"},
		{"Only space in group", "[ ][ ]-[]", ""},
	}

	for _, tc := range tests {
		gotStr, gotErr := codec.Decode(tc.input)
		if gotErr == nil {
			if gotStr != tc.want {
				t.Errorf("%s: got - %v, want - %v", tc.name, gotStr, tc.want)
			}
		}
	}
}
