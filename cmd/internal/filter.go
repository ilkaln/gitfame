package internal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ilkaln/gitfame/cmd/internal/tools"
)

type LangDescriptor struct {
	Name, Type string
	Extensions []string
}

func OpenLanguagesExtensionsJSON(path string) (map[string]LangDescriptor, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var langDescriptors []LangDescriptor

	err = json.Unmarshal(file, &langDescriptors)
	if err != nil {
		return nil, err
	}

	langDescriptorsDict := make(map[string]LangDescriptor)
	for _, ld := range langDescriptors {
		langDescriptorsDict[strings.ToLower(strings.TrimSpace(ld.Name))] = ld
	}

	return langDescriptorsDict, nil
}

func ConvertLanguages(languages []string, dict map[string]LangDescriptor) ([]string, error) {
	if len(languages) < 1 {
		return nil, nil
	}

	extensionsSet := make(map[string]struct{})

	for _, lang := range languages {
		if ld, ok := dict[strings.ToLower(strings.TrimSpace(lang))]; ok {
			for _, ext := range ld.Extensions {
				extensionsSet[ext] = struct{}{}
			}
		} else {
			_, err := fmt.Fprintf(os.Stderr, "warning: unknown language %s\n", lang)
			if err != nil {
				return nil, err
			}
		}
	}

	extensionsSlice := make([]string, 0, len(extensionsSet))
	for ext := range extensionsSet {
		extensionsSlice = append(extensionsSlice, ext)
	}

	return extensionsSlice, nil
}

func MergeExtensions(extensions1, extensions2 []string) []string {
	extensionsSet := make(map[string]struct{})
	for _, ext := range extensions1 {
		extensionsSet[ext] = struct{}{}
	}

	for _, ext := range extensions2 {
		extensionsSet[ext] = struct{}{}
	}

	extensionsSlice := make([]string, 0, len(extensionsSet))
	for ext := range extensionsSet {
		extensionsSlice = append(extensionsSlice, ext)
	}

	return extensionsSlice
}

func ApplyRestrictTo(paths, patterns []string) ([]string, error) {
	if len(patterns) < 1 {
		return paths, nil
	}

	correctPaths := make([]string, 0, len(paths))
	for _, path := range paths {
		for _, pattern := range patterns {
			ok, err := filepath.Match(pattern, path)
			if err != nil {
				return nil, err
			}

			if ok {
				correctPaths = append(correctPaths, path)
				break
			}
		}
	}

	return correctPaths, nil
}

func ApplyExclude(paths, patterns []string) ([]string, error) {
	if len(patterns) < 1 {
		return paths, nil
	}

	correctPaths := make([]string, 0, len(paths))
	for _, path := range paths {
		continueFlag := false

		for _, pattern := range patterns {
			ok, err := filepath.Match(pattern, path)
			if err != nil {
				return nil, err
			}

			if ok {
				continueFlag = true
				break
			}
		}

		if !continueFlag {
			correctPaths = append(correctPaths, path)
		}
	}

	return correctPaths, nil
}

func ApplyExtensions(paths, extensions []string) []string {
	if len(paths) < 1 {
		return nil
	}

	correctPaths := make([]string, 0, len(paths))
	for _, path := range paths {
		for _, ext := range extensions {
			if strings.HasSuffix(path, ext) {
				correctPaths = append(correctPaths, path)
				break
			}
		}
	}

	return correctPaths
}

func ApplyFilters(cnf tools.Config, paths []string) ([]string, error) {
	langDesccriptors, err := OpenLanguagesExtensionsJSON(tools.LanguagesExtensionsPath)
	if err != nil {
		return nil, err
	}

	langExtensions, err := ConvertLanguages(cnf.Languages, langDesccriptors)
	if err != nil {
		return nil, err
	}

	extensions := MergeExtensions(cnf.Extensions, langExtensions)

	paths, err = ApplyRestrictTo(paths, cnf.RestrictTo)
	if err != nil {
		return nil, err
	}

	paths, err = ApplyExclude(paths, cnf.Exclude)
	if err != nil {
		return nil, err
	}

	if len(extensions) < 1 {
		if len(cnf.Extensions) > 0 || len(cnf.Languages) > 0 {
			return nil, nil
		}

		return paths, nil
	}

	return ApplyExtensions(paths, extensions), nil
}
