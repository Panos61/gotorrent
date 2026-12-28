package bencode

import "fmt"

func ExtractRawValue(idx int, key string, data []byte) (int, int, error) {
	if idx < 0 || idx >= len(data) || data[idx] != 'd' {
		return 0, 0, fmt.Errorf("d not found")
	}

	idx++
	for idx < len(data) && data[idx] != 'e' {
		decodedKey, startIdx, err := decodeString(data, idx)
		if err != nil {
			return 0, 0, err
		}

		_, endIdx, err := Decode(data, startIdx)
		if err != nil {
			return 0, 0, err
		}

		idx = endIdx
		if decodedKey == key {
			return startIdx, endIdx, nil
		}
	}

	if idx >= len(data) {
		return 0, 0, fmt.Errorf("unterminated dictionary")
	}

	return 0, 0, fmt.Errorf("key %q not found", key)
}
