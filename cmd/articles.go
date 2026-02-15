package cmd

import (
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/roboalchemist/freshrss-cli/pkg/api"
	"github.com/roboalchemist/freshrss-cli/pkg/output"
	"github.com/spf13/cobra"
)

var articlesCmd = &cobra.Command{
	Use:   "articles",
	Short: "Manage articles",
	Long: `List, search, read, star, and view articles.

Examples:
  freshrss articles list
  freshrss articles list --starred
  freshrss articles list --feed feed/123 --limit 10
  freshrss articles search "golang"
  freshrss articles view <item-id>
  freshrss articles read <item-id>
  freshrss articles star <item-id>`,
	RunE: runArticlesList, // Default to list
}

// articles list
var (
	articlesListFeed         string
	articlesListCategory     string
	articlesListStarred      bool
	articlesListRead         bool
	articlesListAll          bool
	articlesListLimit        int
	articlesListContinuation string
)

var articlesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List articles (default: unread)",
	Long: `List articles with optional filters.

By default shows unread articles. Use --read, --starred, or --all to change.

Examples:
  freshrss articles list
  freshrss articles list --starred
  freshrss articles list --feed feed/123 -n 10
  freshrss articles list --category Technology
  freshrss articles list --all --limit 50
  freshrss articles list --continuation <token>`,
	RunE: runArticlesList,
}

func runArticlesList(cmd *cobra.Command, args []string) error {
	opts := GetOutputOptions()
	client, err := newClient()
	if err != nil {
		return err
	}

	// Determine stream ID
	streamID := "user/-/state/com.google/reading-list"
	if articlesListFeed != "" {
		streamID = articlesListFeed
	} else if articlesListCategory != "" {
		streamID = "user/-/label/" + articlesListCategory
	} else if articlesListStarred {
		streamID = "user/-/state/com.google/starred"
	}

	params := url.Values{
		"output": {"json"},
		"n":      {fmt.Sprintf("%d", articlesListLimit)},
	}

	// Exclude read articles unless --read or --all
	if !articlesListRead && !articlesListAll && !articlesListStarred {
		params.Set("xt", "user/-/state/com.google/read")
	}

	if articlesListContinuation != "" {
		params.Set("c", articlesListContinuation)
	}

	path := "/reader/api/0/stream/contents/" + url.PathEscape(streamID)
	body, err := client.DoGET(cmdContext(), path, params)
	if err != nil {
		return fmt.Errorf("list articles: %w", err)
	}

	var result api.StreamContents
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("parse response: %w", err)
	}

	td := output.TableData{
		Headers: []string{"ID", "TITLE", "FEED", "DATE"},
	}
	for _, item := range result.Items {
		feed := ""
		if item.Origin != nil {
			feed = item.Origin.Title
		}
		date := time.Unix(item.Published, 0).Format("2006-01-02 15:04")
		title := truncate(item.Title, 60)
		td.Rows = append(td.Rows, []string{item.ID, title, feed, date})
	}

	footer := fmt.Sprintf("%d articles", len(result.Items))
	if result.Continuation != "" {
		footer += fmt.Sprintf(" | Next page: --continuation %s", result.Continuation)
	}
	td.Footer = footer

	return output.RenderTable(td, result, opts)
}

// articles search
var articlesSearchLimit int

var articlesSearchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search articles",
	Long: `Search articles by keyword.

Examples:
  freshrss articles search "golang"
  freshrss articles search "machine learning" -n 20`,
	Args: cobra.ExactArgs(1),
	RunE: runArticlesSearch,
}

func runArticlesSearch(cmd *cobra.Command, args []string) error {
	opts := GetOutputOptions()
	client, err := newClient()
	if err != nil {
		return err
	}

	// FreshRSS search uses stream/contents on the reading-list with s= query parameter
	streamID := "user/-/state/com.google/reading-list"
	params := url.Values{
		"output": {"json"},
		"s":      {args[0]},
		"n":      {fmt.Sprintf("%d", articlesSearchLimit)},
	}

	path := "/reader/api/0/stream/contents/" + url.PathEscape(streamID)
	body, err := client.DoGET(cmdContext(), path, params)
	if err != nil {
		return fmt.Errorf("search articles: %w", err)
	}

	var result api.StreamContents
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("parse search response: %w", err)
	}

	if len(result.Items) == 0 {
		fmt.Println("No results found.")
		return nil
	}

	return renderArticleList(result, opts)
}

func renderArticleList(result api.StreamContents, opts output.Options) error {
	td := output.TableData{
		Headers: []string{"ID", "TITLE", "FEED", "DATE"},
	}
	for _, item := range result.Items {
		feed := ""
		if item.Origin != nil {
			feed = item.Origin.Title
		}
		date := time.Unix(item.Published, 0).Format("2006-01-02 15:04")
		title := truncate(item.Title, 60)
		td.Rows = append(td.Rows, []string{item.ID, title, feed, date})
	}
	td.Footer = fmt.Sprintf("%d results", len(result.Items))

	return output.RenderTable(td, result, opts)
}

// articles read (mark as read)
var articlesReadCmd = &cobra.Command{
	Use:   "read <item-id>",
	Short: "Mark article as read",
	Args:  cobra.ExactArgs(1),
	RunE:  runArticlesRead,
}

func runArticlesRead(cmd *cobra.Command, args []string) error {
	opts := GetOutputOptions()
	client, err := newClient()
	if err != nil {
		return err
	}

	data := url.Values{
		"i": {args[0]},
		"a": {"user/-/state/com.google/read"},
	}

	_, err = client.DoPOST(cmdContext(), "/reader/api/0/edit-tag", data)
	if err != nil {
		return fmt.Errorf("mark read: %w", err)
	}

	output.Success("Marked as read", opts)
	return nil
}

// articles unread (mark as unread)
var articlesUnreadCmd = &cobra.Command{
	Use:   "unread <item-id>",
	Short: "Mark article as unread",
	Args:  cobra.ExactArgs(1),
	RunE:  runArticlesUnread,
}

func runArticlesUnread(cmd *cobra.Command, args []string) error {
	opts := GetOutputOptions()
	client, err := newClient()
	if err != nil {
		return err
	}

	data := url.Values{
		"i": {args[0]},
		"r": {"user/-/state/com.google/read"},
	}

	_, err = client.DoPOST(cmdContext(), "/reader/api/0/edit-tag", data)
	if err != nil {
		return fmt.Errorf("mark unread: %w", err)
	}

	output.Success("Marked as unread", opts)
	return nil
}

// articles star
var articlesStarCmd = &cobra.Command{
	Use:   "star <item-id>",
	Short: "Star/save an article",
	Args:  cobra.ExactArgs(1),
	RunE:  runArticlesStar,
}

func runArticlesStar(cmd *cobra.Command, args []string) error {
	opts := GetOutputOptions()
	client, err := newClient()
	if err != nil {
		return err
	}

	data := url.Values{
		"i": {args[0]},
		"a": {"user/-/state/com.google/starred"},
	}

	_, err = client.DoPOST(cmdContext(), "/reader/api/0/edit-tag", data)
	if err != nil {
		return fmt.Errorf("star article: %w", err)
	}

	output.Success("Starred", opts)
	return nil
}

// articles unstar
var articlesUnstarCmd = &cobra.Command{
	Use:   "unstar <item-id>",
	Short: "Remove star from article",
	Args:  cobra.ExactArgs(1),
	RunE:  runArticlesUnstar,
}

func runArticlesUnstar(cmd *cobra.Command, args []string) error {
	opts := GetOutputOptions()
	client, err := newClient()
	if err != nil {
		return err
	}

	data := url.Values{
		"i": {args[0]},
		"r": {"user/-/state/com.google/starred"},
	}

	_, err = client.DoPOST(cmdContext(), "/reader/api/0/edit-tag", data)
	if err != nil {
		return fmt.Errorf("unstar article: %w", err)
	}

	output.Success("Unstarred", opts)
	return nil
}

// articles view
var articlesViewRaw bool

var articlesViewCmd = &cobra.Command{
	Use:   "view <item-id>",
	Short: "Display article content",
	Long: `Display the full content of an article.

Examples:
  freshrss articles view <item-id>
  freshrss articles view <item-id> --raw    # Show raw HTML`,
	Args: cobra.ExactArgs(1),
	RunE: runArticlesView,
}

func runArticlesView(cmd *cobra.Command, args []string) error {
	opts := GetOutputOptions()
	client, err := newClient()
	if err != nil {
		return err
	}

	data := url.Values{
		"output": {"json"},
		"i":      {args[0]},
	}

	body, err := client.DoPOST(cmdContext(), "/reader/api/0/stream/items/contents", data)
	if err != nil {
		return fmt.Errorf("view article: %w", err)
	}

	var result api.StreamContents
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("parse response: %w", err)
	}

	if len(result.Items) == 0 {
		return fmt.Errorf("article not found: %s", args[0])
	}

	item := result.Items[0]

	// JSON mode: output the item directly
	if opts.Mode == output.ModeJSON {
		return output.RenderJSON(item, opts)
	}

	// Display article
	fmt.Printf("Title:  %s\n", item.Title)
	if item.Author != "" {
		fmt.Printf("Author: %s\n", item.Author)
	}
	fmt.Printf("Date:   %s\n", time.Unix(item.Published, 0).Format("2006-01-02 15:04:05"))
	if item.Origin != nil {
		fmt.Printf("Feed:   %s\n", item.Origin.Title)
	}
	articleURL := getArticleURL(item)
	if articleURL != "" {
		fmt.Printf("URL:    %s\n", articleURL)
	}
	fmt.Println(strings.Repeat("-", 60))

	if item.Summary != nil && item.Summary.Content != "" {
		if articlesViewRaw {
			fmt.Println(item.Summary.Content)
		} else {
			fmt.Println(stripHTML(item.Summary.Content))
		}
	} else {
		fmt.Println("(no content)")
	}

	return nil
}

// stripHTML removes HTML tags and unescapes entities for terminal display.
var htmlTagRegex = regexp.MustCompile(`<[^>]*>`)

func stripHTML(s string) string {
	// Replace common block elements with newlines
	s = strings.ReplaceAll(s, "<br>", "\n")
	s = strings.ReplaceAll(s, "<br/>", "\n")
	s = strings.ReplaceAll(s, "<br />", "\n")
	s = strings.ReplaceAll(s, "</p>", "\n\n")
	s = strings.ReplaceAll(s, "</div>", "\n")
	s = strings.ReplaceAll(s, "</li>", "\n")
	s = strings.ReplaceAll(s, "<li>", "  - ")

	// Strip remaining HTML tags
	s = htmlTagRegex.ReplaceAllString(s, "")

	// Unescape HTML entities
	s = html.UnescapeString(s)

	// Clean up excessive whitespace
	s = strings.TrimSpace(s)

	return s
}

func getArticleURL(item api.Item) string {
	if len(item.Canonical) > 0 {
		return item.Canonical[0].Href
	}
	if len(item.Alternate) > 0 {
		return item.Alternate[0].Href
	}
	return ""
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func init() {
	// articles list flags
	f := articlesListCmd.Flags()
	f.StringVarP(&articlesListFeed, "feed", "f", "", "Filter by feed ID")
	f.StringVarP(&articlesListCategory, "category", "c", "", "Filter by category")
	f.BoolVar(&articlesListStarred, "starred", false, "Only starred articles")
	f.BoolVar(&articlesListRead, "read", false, "Include read articles")
	f.BoolVar(&articlesListAll, "all", false, "All articles (read and unread)")
	f.IntVarP(&articlesListLimit, "limit", "n", 20, "Max results")
	f.StringVar(&articlesListContinuation, "continuation", "", "Pagination token")

	// articles search flags
	articlesSearchCmd.Flags().IntVarP(&articlesSearchLimit, "limit", "n", 20, "Max results")

	// articles view flags
	articlesViewCmd.Flags().BoolVar(&articlesViewRaw, "raw", false, "Show raw HTML")

	articlesCmd.AddCommand(articlesListCmd)
	articlesCmd.AddCommand(articlesSearchCmd)
	articlesCmd.AddCommand(articlesReadCmd)
	articlesCmd.AddCommand(articlesUnreadCmd)
	articlesCmd.AddCommand(articlesStarCmd)
	articlesCmd.AddCommand(articlesUnstarCmd)
	articlesCmd.AddCommand(articlesViewCmd)
	rootCmd.AddCommand(articlesCmd)
}
