package tools

type (
	CommitSortOrder string
	ExportFormat    string

	Config struct {
		RepositoryPath  string
		RevisionPointer string
		SortOrder       CommitSortOrder
		UseCommitter    bool
		ExpFormat       ExportFormat
		Extensions      []string
		Languages       []string
		Exclude         []string
		RestrictTo      []string
	}
)

const (
	Lines   CommitSortOrder = "lines"
	Commits CommitSortOrder = "commits"
	Files   CommitSortOrder = "files"

	Tabular   ExportFormat = "tabular"
	CSV       ExportFormat = "csv"
	JSON      ExportFormat = "json"
	JSONLines ExportFormat = "json-lines"

	LanguagesExtensionsPath string = "configs/language_extensions.json"
)
