package internal

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/ilkaln/gitfame/cmd/internal/tools"
)

func ExportStatistics(input []UserStatistic, format tools.ExportFormat) error {
	switch format {
	case tools.Tabular:
		return TabularExport(input)
	case tools.CSV:
		return CSVExport(input)
	case tools.JSON:
		return JSONExport(input)
	case tools.JSONLines:
		return JSONLinesExport(input)
	default:
		return nil
	}
}

func TabularExport(input []UserStatistic) error {
	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', 0)
	if _, err := fmt.Fprintf(writer, "Name\tLines\tCommits\tFiles\n"); err != nil {
		return err
	}

	for _, us := range input {
		if _, err := fmt.Fprintf(writer, "%s\t%d\t%d\t%d\n", us.Name, us.Lines, us.Commits, us.Files); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func CSVExport(input []UserStatistic) error {
	writer := csv.NewWriter(os.Stdout)
	if err := writer.Write([]string{"Name", "Lines", "Commits", "Files"}); err != nil {
		writer.Flush()
		return err
	}

	for _, us := range input {
		if err := writer.Write([]string{
			us.Name,
			fmt.Sprintf("%d", us.Lines),
			fmt.Sprintf("%d", us.Commits),
			fmt.Sprintf("%d", us.Files),
		}); err != nil {
			writer.Flush()
			return err
		}
	}

	writer.Flush()

	return writer.Error()
}

func JSONExport(input []UserStatistic) error {
	output := make([]map[string]interface{}, 0, len(input))
	for _, us := range input {
		output = append(output, map[string]interface{}{
			"name":    us.Name,
			"lines":   us.Lines,
			"commits": us.Commits,
			"files":   us.Files,
		})
	}

	bytes, err := json.Marshal(output)
	if err != nil {
		return err
	}

	if _, err := fmt.Fprintln(os.Stdout, string(bytes)); err != nil {
		return err
	}

	return nil
}

func JSONLinesExport(input []UserStatistic) error {
	for _, us := range input {
		output := map[string]interface{}{
			"name":    us.Name,
			"lines":   us.Lines,
			"commits": us.Commits,
			"files":   us.Files,
		}

		bytes, err := json.Marshal(output)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(os.Stdout, string(bytes)); err != nil {
			return err
		}
	}

	return nil
}
