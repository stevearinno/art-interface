package rle

import (
	"errors"
	"strconv"
	"strings"
)

// Decodes the run length encoded text into a full plain art text
func Decode(input string) (string, error) {

	result := ""

	if strings.Count(input, "[") != strings.Count(input, "]") {
		return result, errors.New("unbalanced amout of brackets")
	}

	for strings.Contains(input, "[") && strings.Contains(input, "]") {

		idxOpenBr := strings.Index(input, "[")
		idxCloseBr := strings.Index(input, "]")

		if idxCloseBr < idxOpenBr {
			return input, errors.New("wrong place for close bracket")
		} else {

			if idxOpenBr == 0 {
				groupPart, err := parseGroup(input[idxOpenBr : idxCloseBr+1])
				if err != nil {
					return result, err
				}
				result += groupPart
				input = input[idxCloseBr+1:]

			} else {
				result += string(input[0])
				input = input[1:]

			}

		}

	}

	result += input
	return result, nil

}

func parseGroup(raw string) (string, error) {

	raw = raw[1 : len(raw)-1]
	trimmedRaw := strings.TrimSpace(raw)
	if trimmedRaw == "" {
		return raw, errors.New("empty group")
	}
	if strings.Contains(raw, "[") {
		return raw, errors.New("illegal char inside bracket")
	}

	if raw[len(raw)-1] == ' ' && strings.Count(raw, " ") == 1 {
		return raw, errors.New("missing string")
	}

	if raw[0] == ' ' && strings.Count(raw, " ") == 1 {
		return raw, errors.New("missing count")
	}

	idxSpace := strings.Index(raw, " ")
	if idxSpace <= 0 {
		return raw, errors.New("missing space separator")
	}

	count, err := strconv.Atoi(raw[:idxSpace])
	if err != nil || count < 0 {
		return raw, errors.New("invalid count")
	}
	str := raw[idxSpace+1:]

	return strings.Repeat(str, count), nil

}
