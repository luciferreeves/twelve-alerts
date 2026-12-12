package indicators

import (
	"errors"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

func parseParameters(arguments map[string]any) (url.Values, error) {
	parameters := make(url.Values)

	for key, value := range arguments {
		switch strings.ToLower(key) {
		case "name", "interval", "output":
			continue
		case "apikey", "symbol", "format", "outputsize", "order", "start_date", "end_date", "timezone":
			return nil, fmt.Errorf(ReservedParameter, key)
		}

		switch value.(type) {
		case string, float64, bool:
			parameters.Set(key, fmt.Sprint(value))
		default:
			return nil, fmt.Errorf(InvalidParameter, key)
		}
	}

	return parameters, nil
}

func prepareStream(name string, parameters url.Values) error {
	values, supported := defaults[name]
	if !supported {
		return fmt.Errorf(UnknownStream, name)
	}

	for key := range parameters {
		if _, known := values[key]; !known && key != "series_type" {
			return fmt.Errorf(UnknownParameter, name, key)
		}
	}

	if !parameters.Has("series_type") {
		parameters.Set("series_type", "close")
	}

	if !slices.Contains([]string{"open", "high", "low", "close"}, parameters.Get("series_type")) {
		return errors.New(InvalidSeries)
	}

	for key, fallback := range values {
		if !parameters.Has(key) {
			parameters.Set(key, fallback)
		}

		if validationError := validateParameter(key, parameters); validationError != nil {
			return validationError
		}
	}

	return nil
}

func validateParameter(key string, parameters url.Values) error {
	value := parameters.Get(key)

	switch key {
	case "sd":
		deviation, parseError := strconv.ParseFloat(value, 64)
		if parseError != nil || deviation <= 0 || math.IsInf(deviation, 0) || math.IsNaN(deviation) {
			return errors.New(InvalidDeviation)
		}
	case "ma_type":
		average := strings.ToUpper(value)
		if !slices.Contains([]string{"SMA", "EMA", "WMA"}, average) {
			return errors.New(InvalidAverage)
		}
		parameters.Set(key, average)
	default:
		period, parseError := strconv.Atoi(value)
		if parseError != nil || period < 1 {
			return fmt.Errorf(InvalidPeriod, key)
		}
	}

	return nil
}
