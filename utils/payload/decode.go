package payload

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

func Decode[T any](input io.Reader) (T, error) {
	var value T
	decoder := json.NewDecoder(input)
	decoder.DisallowUnknownFields()

	if decodeError := decoder.Decode(&value); decodeError != nil {
		return value, fmt.Errorf("invalid JSON: %w", decodeError)
	}

	if decoder.Decode(new(json.RawMessage)) != io.EOF {
		return value, errors.New("send one JSON object")
	}

	return value, nil
}
