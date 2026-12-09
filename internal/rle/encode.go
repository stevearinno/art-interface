package rle

import (
	"errors"
	"strconv"
	"strings"
)

// Encodes a full plain art text into a run length encoded text
func Encode(input string, opt bool) (string, error) {
	if len(input) == 0 {
		return "", nil
	}

	if strings.ContainsAny(input, "[]") {
		return input, errors.New("illegal char inside bracket")
	}

	if len(input) == 1 {
		return input, nil
	}

	var result strings.Builder

	for i := 0; i < len(input); {
		if i+1 < len(input) && input[i] == input[i+1] {
			singleChar, endI := encode1Char(input, i)

			if opt {
				decodedChar, _ := parseGroup(singleChar)
				if len(singleChar) <= len(decodedChar) {
					result.WriteString(singleChar)
				} else {
					result.WriteString(decodedChar)
				}

			} else {
				result.WriteString(singleChar)
			}

			i = endI + 1
			continue
		}

		if i+3 < len(input) {
			doubleChar, endI := encode2Chars(input, i)
			if strings.Contains(doubleChar, "[") {

				if opt {
					decodedChar, _ := parseGroup(doubleChar)
					if len(doubleChar) <= len(decodedChar) {
						result.WriteString(doubleChar)
					} else {
						result.WriteString(decodedChar)
					}

				} else {
					result.WriteString(doubleChar)
				}
				i = endI + 1
				continue
			}
		}

		result.WriteByte(input[i])
		i++
	}

	return result.String(), nil
}

func encode1Char(input string, startPos int) (string, int) {
	endPos := startPos
	char := input[startPos]
	charCount := 1

	for i := startPos + 1; i < len(input); i++ {
		if input[i] == char {
			charCount++
			endPos = i
			continue
		}
		break
	}

	if charCount < 2 {
		return "", startPos
	}

	var result strings.Builder
	var numBuf [20]byte
	result.WriteByte('[')
	result.Write(strconv.AppendInt(numBuf[:0], int64(charCount), 10))
	result.WriteByte(' ')
	result.WriteByte(char)
	result.WriteByte(']')
	return result.String(), endPos
}

func encode2Chars(input string, startPos int) (string, int) {
	endPos := startPos + 1
	str := input[startPos : startPos+2]
	strCount := 1

	for i := startPos + 2; i+1 < len(input); i += 2 {
		if input[i:i+2] == str {
			strCount++
			endPos = i + 1
			continue
		}
		if input[i] == str[1] {
			strCount--
			endPos = i - 3
		}

		break
	}

	if strCount < 2 {
		return "", startPos
	}

	var result strings.Builder
	var numBuf [20]byte
	result.WriteByte('[')
	result.Write(strconv.AppendInt(numBuf[:0], int64(strCount), 10))
	result.WriteByte(' ')
	result.WriteString(str)
	result.WriteByte(']')
	return result.String(), endPos
}
