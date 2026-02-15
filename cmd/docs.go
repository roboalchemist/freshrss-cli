package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var readmeContents string

// SetReadmeContents sets the README content from main package.
func SetReadmeContents(content string) {
	readmeContents = content
}

var docsCmd = &cobra.Command{
	Use:   "docs",
	Short: "Display the full documentation",
	Long: `Display the complete documentation from README.md.

Examples:
  freshrss docs                    # Display documentation
  freshrss docs | less             # View with pager
  freshrss docs > docs.md          # Save to file`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Print(readmeContents)
	},
}

func init() {
	rootCmd.AddCommand(docsCmd)
}
