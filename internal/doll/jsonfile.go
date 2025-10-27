package doll

import (
	"encoding/json"
	"fmt"
	"os"
)

// LoadJsonFile loads data from json to Instance global variable map.
func LoadJsonFile(file string) (map[string]any, error) {
	var (
		err   error
		data  []byte
		myMap map[string]any
	)

	data, err = os.ReadFile(file)

	if err != nil {
		return myMap, fmt.Errorf("Unable to load %s: %w", file, err)
	}

	if err = json.Unmarshal([]byte(data), &myMap); err != nil {
		return myMap, fmt.Errorf("Unable to unmarshal JSON data from %s: %w", file, err)
	}

	return myMap, err
}

/* vim: set ft=go noet ai ts=4 sw=4 sts=4: */
