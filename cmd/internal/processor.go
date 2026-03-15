package internal

import (
	"fmt"
	"os"

	"github.com/ilkaln/gitfame/cmd/internal/tools"
)

func Processing(cnf tools.Config) error {
	gitLsTree, err := GitLsTree(cnf.RepositoryPath, cnf.RevisionPointer)
	if err != nil {
		return err
	}

	if _, err = fmt.Fprintf(os.Stderr, "Successful tree loading\n"); err != nil {
		return err
	}

	targetPaths, err := ApplyFilters(cnf, gitLsTree)
	if err != nil {
		return err
	}

	if _, err = fmt.Fprintf(os.Stderr, "Successful filters applying\n"); err != nil {
		return err
	}

	targetDescriptors, err := ParsePaths(&targetPaths, cnf)
	if err != nil {
		return err
	}

	DeleteZeroDescriptorsWithNonZiroPath(&targetDescriptors)

	if _, err = fmt.Fprintf(os.Stderr, "Successful tree paths parsing\n"); err != nil {
		return err
	}

	missing := MatchingAuthorsToCommits(targetDescriptors, cnf)

	if _, err = fmt.Fprintf(os.Stderr, "Successful matching autors with %d missing\n", missing); err != nil {
		return err
	}

	userStatistics := CulcStatistics(targetDescriptors)

	if _, err = fmt.Fprintf(os.Stderr, "Successful culculating statistic\n"); err != nil {
		return err
	}

	SortUserStatistics(userStatistics, cnf.SortOrder)

	if _, err = fmt.Fprintf(os.Stderr, "Successful sorting statistic\n"); err != nil {
		return err
	}

	err = ExportStatistics(userStatistics, cnf.ExpFormat)
	if err != nil {
		return err
	}

	if _, err := fmt.Fprintf(os.Stderr, "Successful export\n"); err != nil {
		return err
	}

	return nil
}

func MatchingAuthorsToCommits(descriptors map[string]*LineDescriptor, cnf tools.Config) int {
	missing := 0

	for hash, ld := range descriptors {
		if author, err := GitShow(
			cnf.RepositoryPath, hash, cnf.UseCommitter,
		); err == nil && author != "" {
			ld.Author = author
		} else {
			fmt.Fprintf(os.Stderr, "warning: descriptor with empty author for %s. Skipped\n", ld.CommitHash)
			delete(descriptors, hash)

			missing++

			continue
		}
	}

	return missing
}

func DeleteZeroDescriptorsWithNonZiroPath(targetDescriptors *map[string]*LineDescriptor) {
	nonZeroForPath := make(map[string]struct{})

	for _, ld := range *targetDescriptors {
		if ld.CountLines > 0 {
			for path := range ld.Paths {
				nonZeroForPath[path] = struct{}{}
			}
		}
	}

	for hash, ld := range *targetDescriptors {
		if ld.CountLines == 0 {
			for path := range ld.Paths {
				if _, ok := nonZeroForPath[path]; ok {
					delete(*targetDescriptors, hash)
					break
				}
			}
		}
	}
}
