package doll

import (
	"doll/internal/log"
	"encoding/json"
	"os"
)

// LoadJsonFile loads data from json to Instance global variable map.
func LoadJsonFile(file string) map[string]any {
	var (
		err  error
		data []byte
	)

	data, err = os.ReadFile(file)

	if err != nil {
		log.Fatalf("Unable to load %s: %s", file, err)
	}

	err = json.Unmarshal([]byte(data), &Instance)
	if err != nil {
		log.Fatalf("Unable to marshal JSON data from %s: %s", file, err)
	}

	return Instance
}

/* vim: set ft=go noet ai ts=4 sw=4 sts=4: */
