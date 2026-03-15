package internal

import (
	"sort"
	"strings"

	"github.com/ilkaln/gitfame/cmd/internal/tools"
)

type (
	UserStatistic struct {
		Name                  string
		Lines, Commits, Files int
	}

	UserStatisticSets struct {
		Name           string
		Lines          int
		Commits, Files map[string]struct{}
	}
)

func CulcStatistics(input map[string]*LineDescriptor) []UserStatistic {
	statisticsDict := make(map[string]*UserStatisticSets)
	for _, ld := range input {
		if _, ok := statisticsDict[ld.Author]; !ok {
			statisticsDict[ld.Author] = &UserStatisticSets{
				Name:    ld.Author,
				Commits: make(map[string]struct{}),
				Files:   make(map[string]struct{}),
			}
		}

		uss := statisticsDict[ld.Author]
		uss.Lines += ld.CountLines

		uss.Commits[ld.CommitHash] = struct{}{}
		for path := range ld.Paths {
			uss.Files[path] = struct{}{}
		}
	}

	userStatistics := make([]UserStatistic, 0, len(statisticsDict))
	for _, ussPtr := range statisticsDict {
		us := UserStatistic{
			Name:    ussPtr.Name,
			Lines:   ussPtr.Lines,
			Commits: len(ussPtr.Commits),
			Files:   len(ussPtr.Files),
		}
		userStatistics = append(userStatistics, us)
	}

	return userStatistics
}

func SortUserStatistics(input []UserStatistic, order tools.CommitSortOrder) {
	sort.SliceStable(input, func(i, j int) bool {
		switch order {
		case tools.Lines:
			return LinesOrder(input[i], input[j], order)
		case tools.Commits:
			return CommitsOrder(input[i], input[j], order)
		case tools.Files:
			return FilesOrder(input[i], input[j], order)
		}

		return strings.ToLower(input[i].Name) < strings.ToLower(input[j].Name)
	})
}

func LinesOrder(a, b UserStatistic, order tools.CommitSortOrder) bool {
	if a.Lines != b.Lines {
		return a.Lines > b.Lines
	}

	if order == tools.Commits {
		return FilesOrder(a, b, order)
	}

	return CommitsOrder(a, b, order)
}

func CommitsOrder(a, b UserStatistic, order tools.CommitSortOrder) bool {
	if a.Commits != b.Commits {
		return a.Commits > b.Commits
	}

	if order == tools.Commits {
		return LinesOrder(a, b, order)
	}

	if order == tools.Files {
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	}

	return FilesOrder(a, b, order)
}

func FilesOrder(a, b UserStatistic, order tools.CommitSortOrder) bool {
	if a.Files != b.Files {
		return a.Files > b.Files
	}

	if order == tools.Files {
		return LinesOrder(a, b, order)
	}

	return strings.ToLower(a.Name) < strings.ToLower(b.Name)
}
