package codec

import (
	"errors"
	"regexp"
)

type Part struct {
	Value      string
	InBrackets bool
}

// Splits decoded string by the groups
// Returns value and if the value was in brackets
// [5 a]bb[5 c] became
// - 5 a, true
// - bb, false
// - 5 c, true
func SplitParts(input string) []Part {
	splitBy := regexp.MustCompile(`\[([^\]]+)\]|([^\[\]]+)`)
	matches := splitBy.FindAllStringSubmatch(input, -1)

	parts := make([]Part, 0, len(matches))
	for _, m := range matches {
		if m[1] != "" {
			parts = append(parts, Part{Value: m[1], InBrackets: true})
		} else {
			parts = append(parts, Part{Value: m[2], InBrackets: false})
		}
	}
	return parts
}

// Checks if input string is valid
// It check only that string is not empty and that brackets are balanced and not nested
func CheckInputString(input string) error {
	if input == "" {
		return errors.New("string is empty")
	}

	inBrackets := false
	for _, v := range input {
		switch v {
		case '[':
			if inBrackets {
				return errors.New("string contains nested brackets")
			} else {
				inBrackets = true
			}
		case ']':
			if inBrackets {
				inBrackets = false
			} else {
				return errors.New("unexpected ']'")
			}
		}
	}

	if inBrackets {
		return errors.New("string contains unclosed brackets")
	}
	return nil
}
