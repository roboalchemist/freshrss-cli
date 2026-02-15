package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

var binaryPath string

func TestMain(m *testing.M) {
	// Build the test binary once for all integration tests
	cmd := exec.Command("go", "build", "-o", "freshrss-test-binary", ".")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to build test binary: %v\n", err)
		os.Exit(1)
	}
	binaryPath = "./freshrss-test-binary"

	code := m.Run()

	os.Remove("freshrss-test-binary")
	os.Exit(code)
}

func TestIntegration(t *testing.T) {
	if os.Getenv("FRESHRSS_URL") == "" {
		t.Skip("FRESHRSS_URL not set, skipping integration tests")
	}

	binary := binaryPath
	readonly := os.Getenv("READONLY") == "1"

	// ══════════════════════════════════════════
	// Read operations — feeds
	// ══════════════════════════════════════════

	t.Run("feeds/list", func(t *testing.T) {
		out := runCmd(t, binary, "feeds", "list")
		if !strings.Contains(out, "feed/") {
			t.Errorf("output missing 'feed/':\n%s", out)
		}
	})

	t.Run("feeds/list --json", func(t *testing.T) {
		out := runCmd(t, binary, "feeds", "list", "--json")
		if !strings.Contains(out, "subscriptions") {
			t.Errorf("output missing 'subscriptions':\n%s", out)
		}
		var parsed interface{}
		if err := json.Unmarshal([]byte(out), &parsed); err != nil {
			t.Errorf("not valid JSON: %v", err)
		}
	})

	t.Run("feeds/list --plaintext", func(t *testing.T) {
		out := runCmd(t, binary, "feeds", "list", "--plaintext")
		if !strings.Contains(out, "\t") {
			t.Errorf("plaintext output missing tabs:\n%s", out)
		}
	})

	t.Run("feeds/list --no-color", func(t *testing.T) {
		out := runCmd(t, binary, "feeds", "list", "--no-color")
		if strings.Contains(out, "\033[") {
			t.Errorf("--no-color output contains ANSI escapes:\n%s", out)
		}
	})

	t.Run("feeds/list --json --fields title,url", func(t *testing.T) {
		out := runCmd(t, binary, "feeds", "list", "--json", "--fields", "title,url")
		var parsed interface{}
		if err := json.Unmarshal([]byte(out), &parsed); err != nil {
			t.Errorf("not valid JSON: %v", err)
		}
		if strings.Contains(out, `"id"`) {
			t.Errorf("fields filter should have removed 'id':\n%s", out)
		}
	})

	t.Run("feeds/list --json --jq", func(t *testing.T) {
		out := runCmd(t, binary, "feeds", "list", "--json", "--jq", ".subscriptions[0].title")
		out = strings.TrimSpace(out)
		if out == "" || out == "null" {
			t.Errorf("jq expression returned empty/null:\n%s", out)
		}
	})

	// ══════════════════════════════════════════
	// Read operations — articles
	// ══════════════════════════════════════════

	t.Run("articles/list --limit 3", func(t *testing.T) {
		out := runCmd(t, binary, "articles", "list", "--limit", "3")
		if strings.Contains(out, "Error:") {
			t.Errorf("unexpected error:\n%s", out)
		}
	})

	t.Run("articles/list --starred --limit 3", func(t *testing.T) {
		out := runCmd(t, binary, "articles", "list", "--starred", "--limit", "3")
		if strings.Contains(out, "Error:") {
			t.Errorf("unexpected error:\n%s", out)
		}
	})

	t.Run("articles/list --read --limit 3", func(t *testing.T) {
		out := runCmd(t, binary, "articles", "list", "--read", "--limit", "3")
		if strings.Contains(out, "Error:") {
			t.Errorf("unexpected error:\n%s", out)
		}
	})

	t.Run("articles/list --all --limit 3", func(t *testing.T) {
		out := runCmd(t, binary, "articles", "list", "--all", "--limit", "3")
		if strings.Contains(out, "Error:") {
			t.Errorf("unexpected error:\n%s", out)
		}
	})

	t.Run("articles/list --json --limit 3", func(t *testing.T) {
		out := runCmd(t, binary, "articles", "list", "--json", "--limit", "3")
		var parsed interface{}
		if err := json.Unmarshal([]byte(out), &parsed); err != nil {
			t.Errorf("not valid JSON: %v\noutput: %s", err, out)
		}
	})

	t.Run("articles/list --plaintext --limit 3", func(t *testing.T) {
		out := runCmd(t, binary, "articles", "list", "--plaintext", "--limit", "3")
		if strings.Contains(out, "Error:") {
			t.Errorf("unexpected error:\n%s", out)
		}
	})

	t.Run("articles/list --no-color --limit 3", func(t *testing.T) {
		out := runCmd(t, binary, "articles", "list", "--no-color", "--limit", "3")
		if strings.Contains(out, "\033[") {
			t.Errorf("--no-color output contains ANSI escapes:\n%s", out)
		}
	})

	t.Run("articles/list --json --fields id,title --limit 3", func(t *testing.T) {
		out := runCmd(t, binary, "articles", "list", "--json", "--fields", "id,title", "--limit", "3")
		var parsed interface{}
		if err := json.Unmarshal([]byte(out), &parsed); err != nil {
			t.Errorf("not valid JSON: %v", err)
		}
	})

	t.Run("articles/list --json --jq --limit 3", func(t *testing.T) {
		out := runCmd(t, binary, "articles", "list", "--json", "--jq", ".items[0].title", "--limit", "3")
		// May return null if no articles, but should not error
		out = strings.TrimSpace(out)
		if out == "" {
			t.Errorf("jq expression returned empty")
		}
	})

	t.Run("articles/list --feed --limit 3", func(t *testing.T) {
		feedsJSON := runCmd(t, binary, "feeds", "list", "--json")
		feedID := findFirstFeedID(t, feedsJSON)
		if feedID == "" {
			t.Skip("no feeds available")
		}
		out := runCmd(t, binary, "articles", "list", "--feed", feedID, "--limit", "3")
		if strings.Contains(out, "Error:") {
			t.Errorf("unexpected error:\n%s", out)
		}
	})

	t.Run("articles/list --category --limit 3", func(t *testing.T) {
		catsJSON := runCmd(t, binary, "categories", "list", "--json")
		cat := findFirstCategory(t, catsJSON)
		if cat == "" {
			t.Skip("no categories available")
		}
		out := runCmd(t, binary, "articles", "list", "--category", cat, "--limit", "3")
		if strings.Contains(out, "Error:") {
			t.Errorf("unexpected error:\n%s", out)
		}
	})

	// ══════════════════════════════════════════
	// Read operations — articles search
	// ══════════════════════════════════════════

	t.Run("articles/search --limit 3", func(t *testing.T) {
		out := runCmd(t, binary, "articles", "search", "test", "--limit", "3")
		if strings.Contains(out, "Error:") {
			t.Errorf("unexpected error:\n%s", out)
		}
	})

	t.Run("articles/search --json --limit 3", func(t *testing.T) {
		out := runCmd(t, binary, "articles", "search", "test", "--json", "--limit", "3")
		// May return "No results found." or JSON
		if strings.Contains(out, "Error:") {
			t.Errorf("unexpected error:\n%s", out)
		}
	})

	t.Run("articles/search --plaintext --limit 3", func(t *testing.T) {
		out := runCmd(t, binary, "articles", "search", "test", "--plaintext", "--limit", "3")
		if strings.Contains(out, "Error:") {
			t.Errorf("unexpected error:\n%s", out)
		}
	})

	t.Run("articles/search --no-color --limit 3", func(t *testing.T) {
		out := runCmd(t, binary, "articles", "search", "test", "--no-color", "--limit", "3")
		if strings.Contains(out, "\033[") {
			t.Errorf("--no-color output contains ANSI escapes:\n%s", out)
		}
	})

	t.Run("articles/search --json --fields id,title --limit 3", func(t *testing.T) {
		out := runCmd(t, binary, "articles", "search", "test", "--json", "--fields", "id,title", "--limit", "3")
		if strings.Contains(out, "Error:") {
			t.Errorf("unexpected error:\n%s", out)
		}
	})

	t.Run("articles/search --json --jq --limit 3", func(t *testing.T) {
		out := runCmd(t, binary, "articles", "search", "test", "--json", "--jq", ".items[0].title", "--limit", "3")
		out = strings.TrimSpace(out)
		if out == "" {
			t.Errorf("jq expression returned empty")
		}
	})

	// ══════════════════════════════════════════
	// Read operations — articles list --continuation
	// ══════════════════════════════════════════

	t.Run("articles/list --continuation", func(t *testing.T) {
		// Get a continuation token by requesting 1 article
		out := runCmd(t, binary, "articles", "list", "--all", "--limit", "1", "--json")
		var result struct {
			Continuation string `json:"continuation"`
		}
		if err := json.Unmarshal([]byte(out), &result); err != nil || result.Continuation == "" {
			t.Skip("no continuation token available (need >1 article)")
		}

		// Use the token to fetch the next page
		out = runCmd(t, binary, "articles", "list", "--all", "--limit", "1", "--json", "--continuation", result.Continuation)
		var parsed interface{}
		if err := json.Unmarshal([]byte(out), &parsed); err != nil {
			t.Errorf("not valid JSON: %v\noutput: %s", err, out)
		}
	})

	// ══════════════════════════════════════════
	// Read operations — articles view (needs article ID)
	// ══════════════════════════════════════════

	t.Run("articles/view", func(t *testing.T) {
		articlesJSON := runCmd(t, binary, "articles", "list", "--all", "--limit", "1", "--json")
		itemID := findArticleID(t, articlesJSON)
		if itemID == "" {
			t.Skip("no articles available for view test")
		}

		out := runCmd(t, binary, "articles", "view", itemID)
		if !strings.Contains(out, "Title:") {
			t.Errorf("view missing 'Title:':\n%s", out)
		}
	})

	t.Run("articles/view --raw", func(t *testing.T) {
		articlesJSON := runCmd(t, binary, "articles", "list", "--all", "--limit", "1", "--json")
		itemID := findArticleID(t, articlesJSON)
		if itemID == "" {
			t.Skip("no articles available")
		}

		out := runCmd(t, binary, "articles", "view", itemID, "--raw")
		if !strings.Contains(out, "Title:") {
			t.Errorf("view --raw missing 'Title:':\n%s", out)
		}
	})

	t.Run("articles/view --json", func(t *testing.T) {
		articlesJSON := runCmd(t, binary, "articles", "list", "--all", "--limit", "1", "--json")
		itemID := findArticleID(t, articlesJSON)
		if itemID == "" {
			t.Skip("no articles available")
		}

		out := runCmd(t, binary, "articles", "view", itemID, "--json")
		var parsed interface{}
		if err := json.Unmarshal([]byte(out), &parsed); err != nil {
			t.Errorf("not valid JSON: %v\noutput: %s", err, out)
		}
	})

	t.Run("articles/view --no-color", func(t *testing.T) {
		articlesJSON := runCmd(t, binary, "articles", "list", "--all", "--limit", "1", "--json")
		itemID := findArticleID(t, articlesJSON)
		if itemID == "" {
			t.Skip("no articles available")
		}

		out := runCmd(t, binary, "articles", "view", itemID, "--no-color")
		if strings.Contains(out, "\033[") {
			t.Errorf("--no-color output contains ANSI escapes:\n%s", out)
		}
	})

	t.Run("articles/view --json --fields title,author", func(t *testing.T) {
		articlesJSON := runCmd(t, binary, "articles", "list", "--all", "--limit", "1", "--json")
		itemID := findArticleID(t, articlesJSON)
		if itemID == "" {
			t.Skip("no articles available")
		}

		out := runCmd(t, binary, "articles", "view", itemID, "--json", "--fields", "title,author")
		var parsed interface{}
		if err := json.Unmarshal([]byte(out), &parsed); err != nil {
			t.Errorf("not valid JSON: %v\noutput: %s", err, out)
		}
	})

	t.Run("articles/view --json --jq", func(t *testing.T) {
		articlesJSON := runCmd(t, binary, "articles", "list", "--all", "--limit", "1", "--json")
		itemID := findArticleID(t, articlesJSON)
		if itemID == "" {
			t.Skip("no articles available")
		}

		out := runCmd(t, binary, "articles", "view", itemID, "--json", "--jq", ".title")
		out = strings.TrimSpace(out)
		if out == "" || out == "null" {
			t.Errorf("jq expression returned empty/null")
		}
	})

	// ══════════════════════════════════════════
	// Read operations — categories
	// ══════════════════════════════════════════

	t.Run("categories/list", func(t *testing.T) {
		_ = runCmd(t, binary, "categories", "list")
	})

	t.Run("categories/list --json", func(t *testing.T) {
		out := runCmd(t, binary, "categories", "list", "--json")
		var parsed interface{}
		if err := json.Unmarshal([]byte(out), &parsed); err != nil {
			t.Errorf("not valid JSON: %v", err)
		}
	})

	t.Run("categories/list --plaintext", func(t *testing.T) {
		out := runCmd(t, binary, "categories", "list", "--plaintext")
		if strings.Contains(out, "Error:") {
			t.Errorf("unexpected error:\n%s", out)
		}
	})

	t.Run("categories/list --no-color", func(t *testing.T) {
		out := runCmd(t, binary, "categories", "list", "--no-color")
		if strings.Contains(out, "\033[") {
			t.Errorf("--no-color output contains ANSI escapes:\n%s", out)
		}
	})

	t.Run("categories/list --json --fields id", func(t *testing.T) {
		out := runCmd(t, binary, "categories", "list", "--json", "--fields", "id")
		var parsed interface{}
		if err := json.Unmarshal([]byte(out), &parsed); err != nil {
			t.Errorf("not valid JSON: %v", err)
		}
	})

	t.Run("categories/list --json --jq", func(t *testing.T) {
		out := runCmd(t, binary, "categories", "list", "--json", "--jq", ".tags[0].id")
		out = strings.TrimSpace(out)
		if out == "" {
			t.Errorf("jq expression returned empty")
		}
	})

	// ══════════════════════════════════════════
	// Read operations — status
	// ══════════════════════════════════════════

	t.Run("status", func(t *testing.T) {
		out := runCmd(t, binary, "status")
		if !strings.Contains(out, "unread") {
			t.Errorf("output missing 'unread':\n%s", out)
		}
	})

	t.Run("status --json", func(t *testing.T) {
		out := runCmd(t, binary, "status", "--json")
		var parsed interface{}
		if err := json.Unmarshal([]byte(out), &parsed); err != nil {
			t.Errorf("not valid JSON: %v", err)
		}
	})

	t.Run("status --plaintext", func(t *testing.T) {
		out := runCmd(t, binary, "status", "--plaintext")
		if !strings.Contains(out, "\t") || strings.Contains(out, "Error:") {
			t.Errorf("unexpected plaintext output:\n%s", out)
		}
	})

	t.Run("status --no-color", func(t *testing.T) {
		out := runCmd(t, binary, "status", "--no-color")
		if strings.Contains(out, "\033[") {
			t.Errorf("--no-color output contains ANSI escapes:\n%s", out)
		}
	})

	t.Run("status --json --fields", func(t *testing.T) {
		out := runCmd(t, binary, "status", "--json", "--fields", "unreadcounts")
		var parsed interface{}
		if err := json.Unmarshal([]byte(out), &parsed); err != nil {
			t.Errorf("not valid JSON: %v", err)
		}
	})

	t.Run("status --json --jq", func(t *testing.T) {
		out := runCmd(t, binary, "status", "--json", "--jq", ".max")
		out = strings.TrimSpace(out)
		if out == "" {
			t.Errorf("jq expression returned empty")
		}
	})

	// ══════════════════════════════════════════
	// Debug flag — cross-product (all data commands)
	// ══════════════════════════════════════════

	debugCommands := []struct {
		name string
		args []string
	}{
		{"feeds list", []string{"feeds", "list", "--debug"}},
		{"articles list", []string{"articles", "list", "--all", "--limit", "3", "--debug"}},
		{"articles search", []string{"articles", "search", "test", "--limit", "3", "--debug"}},
		{"categories list", []string{"categories", "list", "--debug"}},
		{"status", []string{"status", "--debug"}},
	}
	for _, dc := range debugCommands {
		t.Run("debug/"+dc.name, func(t *testing.T) {
			cmd := exec.Command(binary, dc.args...)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("command failed: %v\noutput: %s", err, string(out))
			}
			combined := string(out)
			if !strings.Contains(combined, "[debug]") {
				t.Errorf("--debug output missing '[debug]' prefix:\n%s", combined)
			}
		})
	}

	t.Run("debug/articles view", func(t *testing.T) {
		articlesJSON := runCmd(t, binary, "articles", "list", "--all", "--limit", "1", "--json")
		itemID := findArticleID(t, articlesJSON)
		if itemID == "" {
			t.Skip("no articles available")
		}
		cmd := exec.Command(binary, "articles", "view", itemID, "--debug")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("command failed: %v\noutput: %s", err, string(out))
		}
		if !strings.Contains(string(out), "[debug]") {
			t.Errorf("--debug output missing '[debug]' prefix:\n%s", string(out))
		}
	})

	// ══════════════════════════════════════════
	// Error cases (arg validation, no auth needed)
	// ══════════════════════════════════════════

	t.Run("errors/mark-read no flags", func(t *testing.T) {
		cmd := exec.Command(binary, "mark-read")
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Error("expected error when no flags provided")
		}
		if !strings.Contains(string(out), "specify") {
			t.Errorf("expected 'specify' in error output:\n%s", string(out))
		}
	})

	t.Run("errors/feeds add no args", func(t *testing.T) {
		cmd := exec.Command(binary, "feeds", "add")
		_, err := cmd.CombinedOutput()
		if err == nil {
			t.Error("expected error when no URL provided")
		}
	})

	t.Run("errors/feeds remove no args", func(t *testing.T) {
		cmd := exec.Command(binary, "feeds", "remove")
		_, err := cmd.CombinedOutput()
		if err == nil {
			t.Error("expected error when no feed ID provided")
		}
	})

	t.Run("errors/feeds update no args", func(t *testing.T) {
		cmd := exec.Command(binary, "feeds", "update")
		_, err := cmd.CombinedOutput()
		if err == nil {
			t.Error("expected error when no feed ID provided")
		}
	})

	t.Run("errors/articles read no args", func(t *testing.T) {
		cmd := exec.Command(binary, "articles", "read")
		_, err := cmd.CombinedOutput()
		if err == nil {
			t.Error("expected error when no item ID provided")
		}
	})

	t.Run("errors/articles unread no args", func(t *testing.T) {
		cmd := exec.Command(binary, "articles", "unread")
		_, err := cmd.CombinedOutput()
		if err == nil {
			t.Error("expected error when no item ID provided")
		}
	})

	t.Run("errors/articles star no args", func(t *testing.T) {
		cmd := exec.Command(binary, "articles", "star")
		_, err := cmd.CombinedOutput()
		if err == nil {
			t.Error("expected error when no item ID provided")
		}
	})

	t.Run("errors/articles unstar no args", func(t *testing.T) {
		cmd := exec.Command(binary, "articles", "unstar")
		_, err := cmd.CombinedOutput()
		if err == nil {
			t.Error("expected error when no item ID provided")
		}
	})

	t.Run("errors/articles view no args", func(t *testing.T) {
		cmd := exec.Command(binary, "articles", "view")
		_, err := cmd.CombinedOutput()
		if err == nil {
			t.Error("expected error when no item ID provided")
		}
	})

	t.Run("errors/articles search no args", func(t *testing.T) {
		cmd := exec.Command(binary, "articles", "search")
		_, err := cmd.CombinedOutput()
		if err == nil {
			t.Error("expected error when no query provided")
		}
	})

	t.Run("errors/auth non-interactive no flags", func(t *testing.T) {
		// auth without --url in non-interactive mode should error
		cmd := exec.Command(binary, "auth")
		cmd.Stdin = strings.NewReader("") // empty stdin = non-interactive
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Error("expected error when auth called non-interactively without flags")
		}
		combined := string(out)
		if !strings.Contains(combined, "url") && !strings.Contains(combined, "URL") {
			t.Errorf("expected error mentioning url/URL:\n%s", combined)
		}
	})

	// ══════════════════════════════════════════
	// Write operations (skipped when READONLY=1)
	// ══════════════════════════════════════════

	if readonly {
		t.Log("READONLY=1, skipping write operations")
		return
	}

	// ──────────────────────────────────────────
	// Feed CRUDL lifecycle (idempotent):
	//   create → get → update → get → list → delete → list → get
	// ──────────────────────────────────────────

	t.Run("write/feed CRUDL lifecycle", func(t *testing.T) {
		testFeedURL := "https://www.reddit.com/r/golang/.rss"

		// 1. CREATE — add feed
		out := runCmd(t, binary, "feeds", "add", testFeedURL, "-t", "Integration Test Feed", "-c", "IntegrationTest")
		if !strings.Contains(out, "OK:") && !strings.Contains(out, "Subscribed") {
			t.Fatalf("create feed failed:\n%s", out)
		}

		// 2. GET — verify feed exists with correct title/category
		feedsJSON := runCmd(t, binary, "feeds", "list", "--json")
		feedID := findFeedID(t, feedsJSON, testFeedURL)
		if feedID == "" {
			t.Fatal("GET after CREATE: feed not found in list")
		}
		feed := findFeedDetails(t, feedsJSON, feedID)
		if feed.Title != "Integration Test Feed" {
			t.Errorf("GET after CREATE: title = %q, want %q", feed.Title, "Integration Test Feed")
		}
		if feed.Category != "IntegrationTest" {
			t.Errorf("GET after CREATE: category = %q, want %q", feed.Category, "IntegrationTest")
		}

		// 3. UPDATE — change title
		out = runCmd(t, binary, "feeds", "update", feedID, "-t", "Updated Test Feed")
		if !strings.Contains(out, "OK:") && !strings.Contains(out, "Updated") {
			t.Errorf("update feed title failed:\n%s", out)
		}

		// 4. GET — verify title updated
		feedsJSON = runCmd(t, binary, "feeds", "list", "--json")
		feed = findFeedDetails(t, feedsJSON, feedID)
		if feed.Title != "Updated Test Feed" {
			t.Errorf("GET after UPDATE title: title = %q, want %q", feed.Title, "Updated Test Feed")
		}

		// UPDATE — change category
		out = runCmd(t, binary, "feeds", "update", feedID, "-c", "UpdatedCategory")
		if !strings.Contains(out, "OK:") && !strings.Contains(out, "Updated") {
			t.Errorf("update feed category failed:\n%s", out)
		}

		// GET — verify category updated
		feedsJSON = runCmd(t, binary, "feeds", "list", "--json")
		feed = findFeedDetails(t, feedsJSON, feedID)
		if feed.Category != "UpdatedCategory" {
			t.Errorf("GET after UPDATE category: category = %q, want %q", feed.Category, "UpdatedCategory")
		}

		// 5. LIST — verify feed appears in listing
		if !strings.Contains(feedsJSON, feedID) {
			t.Errorf("LIST: feed %s not found in list output", feedID)
		}

		// 5b. MARK-READ variations (scoped to test feed for idempotency)
		out = runCmd(t, binary, "mark-read", "--feed", feedID)
		if !strings.Contains(out, "OK:") && !strings.Contains(out, "Marked") {
			t.Errorf("mark-read --feed failed:\n%s", out)
		}

		out = runCmd(t, binary, "mark-read", "--feed", feedID, "--before", "1700000000")
		if !strings.Contains(out, "OK:") && !strings.Contains(out, "Marked") {
			t.Errorf("mark-read --feed --before failed:\n%s", out)
		}

		out = runCmd(t, binary, "mark-read", "--category", "UpdatedCategory")
		if !strings.Contains(out, "OK:") && !strings.Contains(out, "Marked") {
			t.Errorf("mark-read --category failed:\n%s", out)
		}

		// 6. DELETE — remove feed
		out = runCmd(t, binary, "feeds", "remove", feedID)
		if !strings.Contains(out, "OK:") && !strings.Contains(out, "Unsubscribed") {
			t.Errorf("delete feed failed:\n%s", out)
		}

		// 7. LIST — verify feed gone
		feedsJSON = runCmd(t, binary, "feeds", "list", "--json")
		if strings.Contains(feedsJSON, feedID) {
			t.Errorf("LIST after DELETE: feed %s still present in list", feedID)
		}

		// 8. GET — verify feed not found
		gone := findFeedID(t, feedsJSON, testFeedURL)
		if gone != "" {
			t.Errorf("GET after DELETE: feed still found with ID %s", gone)
		}
	})

	// ──────────────────────────────────────────
	// Article star/unstar CRUDL lifecycle (idempotent):
	//   star → verify starred → unstar → verify unstarred
	// ──────────────────────────────────────────

	t.Run("write/article star lifecycle", func(t *testing.T) {
		articlesJSON := runCmd(t, binary, "articles", "list", "--all", "--limit", "1", "--json")
		itemID := findArticleID(t, articlesJSON)
		if itemID == "" {
			t.Skip("no articles available for star lifecycle test")
		}

		// 1. Star the article
		out := runCmd(t, binary, "articles", "star", itemID)
		if !strings.Contains(out, "OK:") && !strings.Contains(out, "Starred") {
			t.Errorf("star failed:\n%s", out)
		}

		// 2. Verify it appears in starred list
		starredJSON := runCmd(t, binary, "articles", "list", "--starred", "--json", "--limit", "50")
		if !strings.Contains(starredJSON, itemID) {
			t.Errorf("GET after STAR: article %s not found in starred list", itemID)
		}

		// 3. Unstar the article
		out = runCmd(t, binary, "articles", "unstar", itemID)
		if !strings.Contains(out, "OK:") && !strings.Contains(out, "Unstarred") {
			t.Errorf("unstar failed:\n%s", out)
		}

		// 4. Verify it's gone from starred list
		starredJSON = runCmd(t, binary, "articles", "list", "--starred", "--json", "--limit", "50")
		if strings.Contains(starredJSON, itemID) {
			t.Errorf("GET after UNSTAR: article %s still in starred list", itemID)
		}
	})

	// ──────────────────────────────────────────
	// Article read/unread CRUDL lifecycle (idempotent):
	//   read → verify read → unread → verify unread
	// ──────────────────────────────────────────

	t.Run("write/article read lifecycle", func(t *testing.T) {
		// Start with an unread article
		articlesJSON := runCmd(t, binary, "articles", "list", "--limit", "1", "--json")
		itemID := findArticleID(t, articlesJSON)
		if itemID == "" {
			// Fall back to --all if no unread available
			articlesJSON = runCmd(t, binary, "articles", "list", "--all", "--limit", "1", "--json")
			itemID = findArticleID(t, articlesJSON)
		}
		if itemID == "" {
			t.Skip("no articles available for read lifecycle test")
		}

		// 1. Mark as read
		out := runCmd(t, binary, "articles", "read", itemID)
		if !strings.Contains(out, "OK:") && !strings.Contains(out, "read") {
			t.Errorf("read failed:\n%s", out)
		}

		// 2. Verify it appears in read list
		readJSON := runCmd(t, binary, "articles", "list", "--read", "--json", "--limit", "50")
		if !strings.Contains(readJSON, itemID) {
			t.Errorf("GET after READ: article %s not found in read list", itemID)
		}

		// 3. Mark as unread
		out = runCmd(t, binary, "articles", "unread", itemID)
		if !strings.Contains(out, "OK:") && !strings.Contains(out, "unread") {
			t.Errorf("unread failed:\n%s", out)
		}

		// 4. Verify it appears back in unread (default) list
		unreadJSON := runCmd(t, binary, "articles", "list", "--json", "--limit", "50")
		if !strings.Contains(unreadJSON, itemID) {
			t.Errorf("GET after UNREAD: article %s not found in unread list", itemID)
		}
	})

	// NOTE: mark-read --feed, --feed --before, and --category are tested
	// inside the feed CRUDL lifecycle above (scoped to the test feed).
	// mark-read --all is inherently destructive with no undo, so it is
	// only covered by the error case (no flags) above.
}

// runCmd runs the binary with args and returns stdout, failing on error.
func runCmd(t *testing.T, binary string, args ...string) string {
	t.Helper()
	cmd := exec.Command(binary, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("command %v failed: %v\noutput: %s", args, err, string(out))
	}
	return string(out)
}

// findFeedID searches JSON feed list output for a feed matching the URL.
func findFeedID(t *testing.T, feedsJSON, feedURL string) string {
	t.Helper()
	var result struct {
		Subscriptions []struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		} `json:"subscriptions"`
	}
	if err := json.Unmarshal([]byte(feedsJSON), &result); err != nil {
		t.Fatalf("parse feeds JSON: %v", err)
	}
	for _, sub := range result.Subscriptions {
		if strings.Contains(sub.URL, feedURL) || strings.Contains(sub.ID, feedURL) {
			return sub.ID
		}
	}
	return ""
}

// feedInfo holds feed details for CRUDL verification.
type feedInfo struct {
	ID       string
	Title    string
	Category string
	URL      string
}

// findFeedDetails returns details about a feed by ID from the JSON feed list.
func findFeedDetails(t *testing.T, feedsJSON, feedID string) feedInfo {
	t.Helper()
	var result struct {
		Subscriptions []struct {
			ID         string `json:"id"`
			Title      string `json:"title"`
			URL        string `json:"url"`
			Categories []struct {
				Label string `json:"label"`
			} `json:"categories"`
		} `json:"subscriptions"`
	}
	if err := json.Unmarshal([]byte(feedsJSON), &result); err != nil {
		t.Fatalf("parse feeds JSON: %v", err)
	}
	for _, sub := range result.Subscriptions {
		if sub.ID == feedID {
			cat := ""
			if len(sub.Categories) > 0 {
				cat = sub.Categories[0].Label
			}
			return feedInfo{ID: sub.ID, Title: sub.Title, Category: cat, URL: sub.URL}
		}
	}
	t.Fatalf("feed %s not found in feed list", feedID)
	return feedInfo{}
}

// findFirstFeedID returns the first feed ID from JSON feed list.
func findFirstFeedID(t *testing.T, feedsJSON string) string {
	t.Helper()
	var result struct {
		Subscriptions []struct {
			ID string `json:"id"`
		} `json:"subscriptions"`
	}
	if err := json.Unmarshal([]byte(feedsJSON), &result); err != nil {
		t.Fatalf("parse feeds JSON: %v", err)
	}
	if len(result.Subscriptions) > 0 {
		return result.Subscriptions[0].ID
	}
	return ""
}

// findFirstCategory returns the first category label from JSON categories output.
func findFirstCategory(t *testing.T, catsJSON string) string {
	t.Helper()
	var result struct {
		Tags []struct {
			ID string `json:"id"`
		} `json:"tags"`
	}
	if err := json.Unmarshal([]byte(catsJSON), &result); err != nil {
		t.Fatalf("parse categories JSON: %v", err)
	}
	for _, tag := range result.Tags {
		if strings.Contains(tag.ID, "/label/") {
			parts := strings.SplitN(tag.ID, "/label/", 2)
			if len(parts) > 1 {
				return parts[1]
			}
		}
	}
	return ""
}

// findArticleID returns the first article ID from JSON articles output.
func findArticleID(t *testing.T, articlesJSON string) string {
	t.Helper()
	var result struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(articlesJSON), &result); err != nil {
		// Might be empty or different format
		fmt.Fprintf(os.Stderr, "parse articles JSON: %v\n", err)
		return ""
	}
	if len(result.Items) > 0 {
		return result.Items[0].ID
	}
	return ""
}
