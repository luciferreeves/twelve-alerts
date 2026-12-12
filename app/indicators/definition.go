package indicators

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

type Definition struct {
	Key        string
	Name       string
	Interval   string
	Output     string
	Parameters url.Values
	settings   settings
}

var validName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func (definition Definition) Duration() time.Duration {
	return Duration(definition.Interval)
}

func Duration(interval string) time.Duration {
	return intervals[interval]
}

func Parse(raw json.RawMessage) (Definition, error) {
	var arguments map[string]any
	if decodeError := json.Unmarshal(raw, &arguments); decodeError != nil {
		return Definition{}, fmt.Errorf("indicator must be an object: %w", decodeError)
	}

	name, _ := arguments["name"].(string)
	name = strings.ToLower(name)
	if !validName.MatchString(name) {
		return Definition{}, errors.New(InvalidName)
	}

	interval, _ := arguments["interval"].(string)
	if _, supported := intervals[interval]; !supported {
		return Definition{}, fmt.Errorf(InvalidInterval, interval)
	}

	lines := Lines(name)

	output := lines[0]
	if supplied, exists := arguments["output"]; exists {
		output, _ = supplied.(string)
		if !slices.Contains(lines, output) {
			return Definition{}, fmt.Errorf(InvalidOutput, output, name, strings.Join(lines, ", "))
		}
	}

	parameters, parseError := parseParameters(arguments)
	if parseError != nil {
		return Definition{}, parseError
	}

	var calculation settings
	if interval != Day {
		if validationError := prepareStream(name, parameters); validationError != nil {
			return Definition{}, validationError
		}

		calculation, parseError = readSettings(parameters)
		if parseError != nil {
			return Definition{}, fmt.Errorf("read indicator settings: %w", parseError)
		}
	}

	return Definition{
		Key:        name + "." + interval + "." + output + "?" + parameters.Encode(),
		Name:       name,
		Interval:   interval,
		Output:     output,
		Parameters: parameters,
		settings:   calculation,
	}, nil
}
