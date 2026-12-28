package bencode

import (
	"bytes"
	"fmt"
	"strconv"
)

func Decode(data []byte, idx int) (any, int, error) {
	if idx < 0 || idx >= len(data) {
		return nil, 0, fmt.Errorf("unexpected end of data at index %d", idx)
	}

	switch {
	// Check if integer
	case data[idx] == 'i':
		return decodeInt(data, idx)
		// Check if string
	case data[idx] >= '0' && data[idx] <= '9':
		return decodeString(data, idx)
		// Check if list
	case data[idx] == 'l':
		return decodeList(data, idx)
	// Check if dictionary
	case data[idx] == 'd':
		return decodeDictionary(data, idx)
	}

	return nil, idx, fmt.Errorf("unknown type at index %d", idx)
}

func decodeInt(data []byte, idx int) (any, int, error) {
	idx++
	start := idx

	for idx < len(data) && data[idx] != 'e' {
		idx++
	}

	if idx >= len(data) {
		return nil, 0, fmt.Errorf("no terminator")
	}

	val := string(data[start:idx])
	n, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return nil, 0, err
	}

	switch {
	case val == "-0":
		return nil, 0, fmt.Errorf("leading zero: %q", val)
	case len(val) > 1 && val[0] == '0':
		return nil, 0, fmt.Errorf("leading zero: %q", val)
	case len(val) > 2 && val[0] == '-' && val[1] == '0':
		return nil, 0, fmt.Errorf("leading zero: %q", val)
	}

	return n, idx + 1, nil
}

func decodeString(data []byte, idx int) (any, int, error) {
	// IndexByte counts from idx and returns -1 when there is no colon, so check
	// it before turning it into a position in data.
	offset := bytes.IndexByte(data[idx:], ':')
	if offset <= 0 {
		return nil, 0, fmt.Errorf("missing string length prefix or colon")
	}
	colonIdx := idx + offset

	length, err := strconv.Atoi(string(data[idx:colonIdx]))
	if err != nil {
		return nil, 0, fmt.Errorf("invalid string length: %w", err)
	}

	if length < 0 {
		return nil, 0, fmt.Errorf("negative length: %d", length)
	}

	// Compare against what is left instead of computing the end first: adding a
	// huge length to an index would overflow.
	start := colonIdx + 1
	remaining := len(data) - start
	if length > remaining {
		return nil, 0, fmt.Errorf("unexpected EOF: need %d bytes, have %d", length, remaining)
	}

	consumed := start + length
	result := string(data[start:consumed])

	return result, consumed, nil
}

func decodeList(data []byte, idx int) (any, int, error) {
	idx++
	var result []any

	for idx < len(data) && data[idx] != 'e' {
		decoded, newIdx, err := Decode(data, idx)
		if err != nil {
			return nil, idx, err
		}

		result = append(result, decoded)
		idx = newIdx
	}

	if idx >= len(data) {
		return nil, 0, fmt.Errorf("unterminated list")
	}

	return result, idx + 1, nil
}

func decodeDictionary(data []byte, idx int) (any, int, error) {
	idx++
	result := make(map[string]any)

	for idx < len(data) && data[idx] != 'e' {
		key, newIdx, err := decodeString(data, idx)
		if err != nil {
			return nil, 0, err
		}

		value, newIdx1, err := Decode(data, newIdx)
		if err != nil {
			return nil, 0, err
		}

		result[key.(string)] = value
		idx = newIdx1
	}

	if idx >= len(data) {
		return nil, 0, fmt.Errorf("unterminated dictionary")
	}

	return result, idx + 1, nil
}
