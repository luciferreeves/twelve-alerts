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
	}

	if parameters.Has("ma_type") {
		average := strings.ToUpper(parameters.Get("ma_type"))
		if !slices.Contains([]string{"SMA", "EMA", "WMA"}, average) {
			return errors.New(InvalidAverage)
		}

		parameters.Set("ma_type", average)
	}

	return nil
}

type settings struct {
	Period    int
	Fast      int
	Slow      int
	Signal    int
	Deviation float64
}

func readSettings(parameters url.Values) (settings, error) {
	var periods settings

	fields := map[string]*int{
		"time_period":   &periods.Period,
		"fast_period":   &periods.Fast,
		"slow_period":   &periods.Slow,
		"signal_period": &periods.Signal,
	}

	for name, destination := range fields {
		if parameters.Has(name) {
			value, parseError := strconv.Atoi(parameters.Get(name))
			if parseError != nil || value < 1 || value > math.MaxInt/2 {
				return settings{}, fmt.Errorf(InvalidPeriod, name)
			}

			*destination = value
		}
	}

	if parameters.Has("sd") {
		value, parseError := strconv.ParseFloat(parameters.Get("sd"), 64)
		if parseError != nil || value <= 0 || math.IsInf(value, 0) || math.IsNaN(value) {
			return settings{}, errors.New(InvalidDeviation)
		}

		periods.Deviation = value
	}

	if periods.Fast > periods.Slow {
		periods.Fast, periods.Slow = periods.Slow, periods.Fast
	}

	return periods, nil
}
