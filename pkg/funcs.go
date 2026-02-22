package pkg

import (
	"strings"
)

func CleanInput(s string) []string {
	// Break the string into an arr, remove all white space around and return it
	stringSlice := strings.Fields(s)
	for i, word := range stringSlice {
		stringSlice[i] = strings.ToLower(word)
	}
	return stringSlice
}
