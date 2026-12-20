package codec

import (
	"errors"
	"strconv"
	"strings"
)

// Transfoms encoded string to string with all pattern repetitions
// [5 a]bb[5 c] -> aaaaabbccccc
func Decode(input string) (string, error) {
	err := CheckInputString(input)
	if err != nil {
		return "", err
	}

	var output strings.Builder

	parts := SplitParts(input)
	for _, v := range parts {
		get, err := PrintGroup(v)
		if err != nil {
			return "", err
		}
		output.WriteString(get)
	}
	return output.String(), nil
}

// Repeats pattern and return string
func PrintGroup(v Part) (string, error) {
	var output strings.Builder
	if v.InBrackets {
		nbr, pattern, err := ParseGroup(v.Value)
		if err != nil {
			return "", err
		}

		for i := 0; i < nbr; i++ {
			output.WriteString(pattern)
		}
	} else {
		output.WriteString(v.Value)
	}
	return output.String(), nil
}

// Pasre value of the group, returns pattern and count of repetitions
func ParseGroup(group string) (int, string, error) {
	ok := strings.Contains(group, " ")
	if !ok {
		return 0, "", errors.New("Error\n<count> and <string> aren't separated by a single space")
	}

	nbr, pattern, _ := strings.Cut(group, " ")
	nbrInt, err := strconv.Atoi(nbr)
	if err != nil {
		return 0, pattern, errors.New("Error\n<count> is not a number")
	}
	if nbrInt < 0 {
		return nbrInt, pattern, errors.New("Error\n<count> should be 0 or more")
	}
	return nbrInt, pattern, nil
}
