package internal

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/ilkaln/gitfame/cmd/internal/tools"
)

type LineDescriptor struct {
	CommitHash string
	Author     string
	CountLines int
	Paths      map[string]struct{}
}

var commitHashPattern = regexp.MustCompile(`^[0-9a-f]{40} \d+ \d+ \d+$`)

func ParseBlame(input []byte) map[string]*LineDescriptor {
	lines := strings.Split(string(input), "\n")
	descriptors := make(map[string]*LineDescriptor)

	for _, line := range lines {
		if commitHashPattern.MatchString(line) {
			fields := strings.Fields(line)
			hash := fields[0]
			cntLines := 1

			if len(fields) > 3 {
				if n, err := strconv.Atoi(fields[3]); err == nil {
					cntLines = n
				}
			}

			_, ok := descriptors[hash]
			if !ok {
				descriptors[hash] = &LineDescriptor{
					CommitHash: hash,
					CountLines: cntLines,
				}
			} else {
				descriptors[hash].CountLines += cntLines
			}
		}
	}

	return descriptors
}

func ParseLog(input []byte) map[string]*LineDescriptor {
	lines := strings.Split(string(input), "\n")
	descriptors := make(map[string]*LineDescriptor)

	for _, line := range lines {
		if len(line) < 40 {
			continue
		}

		hash := line[:40]
		if _, ok := descriptors[hash]; !ok {
			descriptors[hash] = &LineDescriptor{
				CommitHash: hash,
				CountLines: 0,
			}
		}
	}

	return descriptors
}

func ParsePaths(targetPaths *[]string, cnf tools.Config) (map[string]*LineDescriptor, error) {
	targetDescriptors := make(map[string]*LineDescriptor)

	for _, path := range *targetPaths {
		bytes, err := GitBlame(cnf.RepositoryPath, cnf.RevisionPointer, path)
		if err != nil {
			return nil, err
		}

		var descriptors map[string]*LineDescriptor

		if len(bytes) == 0 {
			bytes, err = GitLog(cnf.RepositoryPath, cnf.RevisionPointer, path, cnf.UseCommitter)
			if err != nil {
				return nil, err
			}

			if len(bytes) == 0 {
				if _, err := fmt.Fprintf(os.Stderr, "warning: file %s has no commits in %s. Skipped\n", path, cnf.RevisionPointer); err != nil {
					return nil, err
				}

				continue
			}

			descriptors = ParseLog(bytes)
		} else {
			descriptors = ParseBlame(bytes)
		}

		for hash, descriptor := range descriptors {
			if ld, ok := targetDescriptors[hash]; !ok {
				descriptor.Paths = make(map[string]struct{})
				descriptor.Paths[path] = struct{}{}
				targetDescriptors[hash] = descriptor
			} else {
				ld.CountLines += descriptor.CountLines
				ld.Paths[path] = struct{}{}
			}
		}
	}

	return targetDescriptors, nil
}
