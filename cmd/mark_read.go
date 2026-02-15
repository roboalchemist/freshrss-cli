package cmd

import (
	"fmt"
	"net/url"

	"github.com/roboalchemist/freshrss-cli/pkg/output"
	"github.com/spf13/cobra"
)

var (
	markReadFeed     string
	markReadCategory string
	markReadAll      bool
	markReadBefore   string
)

var markReadCmd = &cobra.Command{
	Use:   "mark-read",
	Short: "Bulk mark articles as read",
	Long: `Mark multiple articles as read at once.

You must specify at least one of: --feed, --category, or --all.

Examples:
  freshrss mark-read --feed feed/123
  freshrss mark-read --category Technology
  freshrss mark-read --all
  freshrss mark-read --feed feed/123 --before 1700000000`,
	RunE: runMarkRead,
}

func runMarkRead(cmd *cobra.Command, args []string) error {
	opts := GetOutputOptions()

	if markReadFeed == "" && markReadCategory == "" && !markReadAll {
		return fmt.Errorf("specify --feed, --category, or --all")
	}

	client, err := newClient()
	if err != nil {
		return err
	}

	data := url.Values{}

	var target string
	switch {
	case markReadFeed != "":
		data.Set("s", markReadFeed)
		target = markReadFeed
	case markReadCategory != "":
		data.Set("s", "user/-/label/"+markReadCategory)
		target = markReadCategory
	case markReadAll:
		data.Set("s", "user/-/state/com.google/reading-list")
		target = "all"
	}

	if markReadBefore != "" {
		data.Set("ts", markReadBefore)
	}

	_, err = client.DoPOST(cmdContext(), "/reader/api/0/mark-all-as-read", data)
	if err != nil {
		return fmt.Errorf("mark read: %w", err)
	}

	output.Success(fmt.Sprintf("Marked %s as read", target), opts)
	return nil
}

func init() {
	f := markReadCmd.Flags()
	f.StringVar(&markReadFeed, "feed", "", "Mark entire feed as read")
	f.StringVar(&markReadCategory, "category", "", "Mark entire category as read")
	f.BoolVar(&markReadAll, "all", false, "Mark everything as read")
	f.StringVar(&markReadBefore, "before", "", "Only mark items before this timestamp")
	rootCmd.AddCommand(markReadCmd)
}
