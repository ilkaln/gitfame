package tools

import "strings"

func SliceTrimSpace(input []string) []string {
	correctStrings := make([]string, 0, len(input))
	for _, str := range input {
		str = strings.TrimSpace(str)
		if len(str) > 0 {
			correctStrings = append(correctStrings, str)
		}
	}

	return correctStrings
}

func SliceHasPrefix(input []string) []string {
	correctStrings := make([]string, 0, len(input))
	for _, str := range input {
		str = strings.TrimSpace(str)
		if len(str) > 0 && strings.HasPrefix(str, ".") {
			correctStrings = append(correctStrings, str)
		}
	}

	return correctStrings
}
