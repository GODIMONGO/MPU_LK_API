package mpulk

import (
	"bytes"
	"encoding/json"
	"strconv"
)

// FlexString — строка, устойчивая к причудам legacy PHP-API: одно и то же поле
// сервер может вернуть строкой ("2026-01-01"), булевым false (вместо пустой
// строки), числом или null. FlexString корректно декодирует все эти варианты в
// строку (false/null → ""). Базовый тип — string, поэтому значение можно
// печатать, сравнивать и приводить через string(v) как обычную строку.
type FlexString string

// UnmarshalJSON реализует json.Unmarshaler.
func (s *FlexString) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	switch {
	case len(data) == 0 || string(data) == "null":
		*s = ""
		return nil
	case data[0] == '"':
		var str string
		if err := json.Unmarshal(data, &str); err != nil {
			return err
		}
		*s = FlexString(str)
		return nil
	case string(data) == "true":
		*s = "true"
		return nil
	case string(data) == "false":
		*s = ""
		return nil
	default:
		// число или иной скаляр — сохраняем как есть.
		*s = FlexString(data)
		return nil
	}
}

// MarshalJSON сериализует FlexString как обычную JSON-строку.
func (s FlexString) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(s))
}

// String возвращает строковое значение.
func (s FlexString) String() string { return string(s) }

// Int пытается разобрать значение как целое; при неудаче возвращает 0, false.
func (s FlexString) Int() (int, bool) {
	n, err := strconv.Atoi(string(s))
	if err != nil {
		return 0, false
	}
	return n, true
}
