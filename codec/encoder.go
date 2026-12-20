package codec

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

// Transforms given string to a set of patterns
// aaaaabbccccc -> [5 a]bb[5 c]
func Encode(input string) (string, error) {
	if strings.ContainsAny(input, "[]") {
		return "", errors.New("input for encoding cannot contain '[' or ']'")
	}

	var output string
	runesStr := []rune(input)
	strLength := len(runesStr)

	// go by each chareacter:
	for i := 0; i < strLength; {
		bestLength := 0
		bestCount := 1

		//goint through all patterns (going by length)
		for length := 1; length < ((strLength-i)/2 + 1); length++ {
			pattern := runesStr[i : i+length]
			count := 1
			pos := i + length

			for pos+length <= strLength && slices.Equal(runesStr[pos:pos+length], pattern) {
				count++
				pos += length
			}

			// comparing with bestLength and bestCount
			if count > 1 && (length*count) > (bestLength*bestCount) {
				bestCount = count
				bestLength = length
			}
		}

		if bestCount > 1 {
			//pattern := string(runesStr[i : i+bestLength])
			// if (4 + len(pattern)) >= bestLength*bestCount {
			// 	output = output + string(runesStr[i:i+bestLength*bestCount])
			pattern := runesStr[i : i+bestLength]
			if (4 + len(pattern)) >= bestLength*bestCount {
				output = output + string(runesStr[i:i+bestLength*bestCount])
			} else {
				output = output + "[" + strconv.Itoa(bestCount) + " " + string(pattern) + "]"
			}
			// jamping to the postion after repeating count was found
			i += bestLength * bestCount
		} else {
			output = output + string(runesStr[i:i+1])
			i += 1
		}
	}
	return output, nil
}
