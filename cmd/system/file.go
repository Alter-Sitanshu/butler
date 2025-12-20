package system

import (
	"os"
	"path/filepath"

	"github.com/Alter-Sitanshu/butler/internal/sysctl"
	"github.com/spf13/cobra"
)

var fileCmd = &cobra.Command{
	Use:   "file [filepath]",
	Short: "Outputs a file's meta data",
	Long: `
		Fetches the specified file's meta data
		and displays it.
		Ex:- "butler sys file example.txt"
	`,
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: fileCompletionFn,
	RunE:              sysctl.GetFile,
}

func fileCompletionFn(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	matches, _ := filepath.Glob(toComplete + "*")

	// Filter only files — not directories
	result := []string{}
	for _, m := range matches {
		stat, err := os.Stat(m)
		if err == nil && !stat.IsDir() {
			result = append(result, m)
		}
	}

	return result, cobra.ShellCompDirectiveNoFileComp
}
