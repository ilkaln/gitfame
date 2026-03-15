//go:build !solution

package main

import (
	"errors"
	"flag"
	"os"
	"strings"

	"github.com/ilkaln/gitfame/cmd/internal/tools"
)

var (
	validCommitSortOrders = map[string]tools.CommitSortOrder{
		"lines":   tools.Lines,
		"commits": tools.Commits,
		"files":   tools.Files,
	}

	validExportFormats = map[string]tools.ExportFormat{
		"tabular":    tools.Tabular,
		"csv":        tools.CSV,
		"json":       tools.JSON,
		"json-lines": tools.JSONLines,
	}
)

func ParseArgs() (tools.Config, error) {
	flagset := flag.NewFlagSet("gitfame", flag.ContinueOnError)

	repository := flagset.String("repository", ".", "-")
	revision := flagset.String("revision", "HEAD", "-")
	orderBy := flagset.String("order-by", "lines", "-")
	useCommitter := flagset.Bool("use-committer", false, "-")
	format := flagset.String("format", "tabular", "-")
	extensions := flagset.String("extensions", "", "-")
	languages := flagset.String("languages", "", "-")
	exclude := flagset.String("exclude", "", "-")
	restrictTo := flagset.String("restrict-to", "", "-")

	err := flagset.Parse(os.Args[1:])
	if err != nil {
		return tools.Config{}, err
	}

	if _, ok := validCommitSortOrders[*orderBy]; !ok {
		return tools.Config{}, errors.New("invalid --order-by: use one of lines, commits, files")
	}

	if _, ok := validExportFormats[*format]; !ok {
		return tools.Config{}, errors.New(
			"invalid --format: use one of tabular, csv, json, json-lines",
		)
	}

	config := tools.Config{
		RepositoryPath:  *repository,
		RevisionPointer: *revision,
		SortOrder:       tools.CommitSortOrder(*orderBy),
		UseCommitter:    *useCommitter,
		ExpFormat:       tools.ExportFormat(*format),
		Extensions:      tools.SliceHasPrefix(strings.Split(*extensions, ",")),
		Languages:       tools.SliceTrimSpace(strings.Split(*languages, ",")),
		Exclude:         tools.SliceTrimSpace(strings.Split(*exclude, ",")),
		RestrictTo:      tools.SliceTrimSpace(strings.Split(*restrictTo, ",")),
	}

	return config, nil
}
