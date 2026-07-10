package resp

import (
	"bytes"
	"fmt"
	"strconv"
)

func ParseRESP(data []byte) ([]string, error) {
	if data[0] != '*' || len(data) == 0 {
		return nil, fmt.Errorf("не RESP массив")
	}
	pos := bytes.Index(data, []byte("\r\n"))
	if pos == -1 {
		return nil, fmt.Errorf("не найден разделитель")
	}
	countStr := string(data[1:pos])
	count, err := strconv.Atoi(countStr)
	if err != nil {
		return nil, fmt.Errorf("неверное количество: %v", err)
	}
	rest := data[pos+2:]
	result := make([]string, 0, count)
	

	for range count {
		if len(rest) == 0 || rest[0] != '$' {
			return nil, fmt.Errorf("ожидалась bulk-строка")
		}
		pos := bytes.Index(rest, []byte("\r\n"))
		if pos == -1 {
			return nil, fmt.Errorf("не найден разделитель длины")
		}
		lenStr := string(rest[1:pos])
		length, err := strconv.Atoi(lenStr)
		if err != nil {
			return nil, fmt.Errorf("неверная длина: %v", err)
		}

		rest = rest[pos+2:]

		if len(rest) < length+2 {
			return nil, fmt.Errorf("недостаточно данных для строки длиной %d", length)
		}

		value := string(rest[:length])
		result = append(result, value)

		rest = rest[length+2:]
	}

	return result, nil
}

func FormatBulkString(s string) string {
	return fmt.Sprintf("$%d\r\n%s\r\n", len(s), s)
}
