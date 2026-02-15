package cmd

import (
	"testing"

	"github.com/roboalchemist/freshrss-cli/pkg/api"
	"github.com/roboalchemist/freshrss-cli/pkg/output"
)

func TestStripHTML(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "paragraph tags",
			input: "<p>Hello world</p>",
			want:  "Hello world",
		},
		{
			name:  "br tags",
			input: "Line 1<br>Line 2<br/>Line 3<br />Line 4",
			want:  "Line 1\nLine 2\nLine 3\nLine 4",
		},
		{
			name:  "list items",
			input: "<ul><li>First</li><li>Second</li></ul>",
			want:  "- First\n  - Second",
		},
		{
			name:  "html entities",
			input: "Tom &amp; Jerry &lt;3 &gt; love &quot;quotes&quot;",
			want:  "Tom & Jerry <3 > love \"quotes\"",
		},
		{
			name:  "nested tags",
			input: "<div><p><strong>Bold</strong> and <em>italic</em></p></div>",
			want:  "Bold and italic",
		},
		{
			name:  "div tags",
			input: "<div>Block 1</div><div>Block 2</div>",
			want:  "Block 1\nBlock 2",
		},
		{
			name:  "empty string",
			input: "",
			want:  "",
		},
		{
			name:  "plain text",
			input: "No HTML here",
			want:  "No HTML here",
		},
		{
			name:  "mixed content",
			input: "<h1>Title</h1><p>Some text with <a href='#'>link</a>.</p>",
			want:  "TitleSome text with link.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripHTML(tt.input)
			if got != tt.want {
				t.Errorf("stripHTML(%q)\ngot:  %q\nwant: %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		maxLen int
		want   string
	}{
		{
			name:   "short string unchanged",
			input:  "hello",
			maxLen: 10,
			want:   "hello",
		},
		{
			name:   "exact length unchanged",
			input:  "hello",
			maxLen: 5,
			want:   "hello",
		},
		{
			name:   "long string truncated",
			input:  "hello world this is a long string",
			maxLen: 10,
			want:   "hello w...",
		},
		{
			name:   "empty string",
			input:  "",
			maxLen: 5,
			want:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := truncate(tt.input, tt.maxLen)
			if got != tt.want {
				t.Errorf("truncate(%q, %d) = %q, want %q", tt.input, tt.maxLen, got, tt.want)
			}
		})
	}
}

func TestGetArticleURL(t *testing.T) {
	tests := []struct {
		name string
		item api.Item
		want string
	}{
		{
			name: "canonical preferred",
			item: api.Item{
				Canonical: []api.Link{{Href: "https://canonical.example.com"}},
				Alternate: []api.Link{{Href: "https://alternate.example.com"}},
			},
			want: "https://canonical.example.com",
		},
		{
			name: "falls back to alternate",
			item: api.Item{
				Canonical: nil,
				Alternate: []api.Link{{Href: "https://alternate.example.com"}},
			},
			want: "https://alternate.example.com",
		},
		{
			name: "empty when no links",
			item: api.Item{},
			want: "",
		},
		{
			name: "empty canonical array falls back",
			item: api.Item{
				Canonical: []api.Link{},
				Alternate: []api.Link{{Href: "https://alt.com"}},
			},
			want: "https://alt.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getArticleURL(tt.item)
			if got != tt.want {
				t.Errorf("getArticleURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetOutputOptions(t *testing.T) {
	// Reset flags to defaults
	flagJSON = false
	flagPlaintext = false
	flagNoColor = false
	flagDebug = false
	flagFields = ""
	flagJQ = ""

	t.Run("default is table mode", func(t *testing.T) {
		flagJSON = false
		flagPlaintext = false
		opts := GetOutputOptions()
		if opts.Mode != output.ModeTable {
			t.Errorf("Mode = %d, want ModeTable (%d)", opts.Mode, output.ModeTable)
		}
	})

	t.Run("json flag", func(t *testing.T) {
		flagJSON = true
		flagPlaintext = false
		opts := GetOutputOptions()
		if opts.Mode != output.ModeJSON {
			t.Errorf("Mode = %d, want ModeJSON (%d)", opts.Mode, output.ModeJSON)
		}
		flagJSON = false
	})

	t.Run("plaintext flag", func(t *testing.T) {
		flagJSON = false
		flagPlaintext = true
		opts := GetOutputOptions()
		if opts.Mode != output.ModePlaintext {
			t.Errorf("Mode = %d, want ModePlaintext (%d)", opts.Mode, output.ModePlaintext)
		}
		flagPlaintext = false
	})

	t.Run("no-color flag", func(t *testing.T) {
		flagNoColor = true
		opts := GetOutputOptions()
		if !opts.NoColor {
			t.Error("NoColor should be true")
		}
		flagNoColor = false
	})

	t.Run("debug flag", func(t *testing.T) {
		flagDebug = true
		opts := GetOutputOptions()
		if !opts.Debug {
			t.Error("Debug should be true")
		}
		flagDebug = false
	})

	t.Run("fields flag", func(t *testing.T) {
		flagFields = "id,title"
		opts := GetOutputOptions()
		if opts.Fields != "id,title" {
			t.Errorf("Fields = %q, want %q", opts.Fields, "id,title")
		}
		flagFields = ""
	})

	t.Run("jq flag", func(t *testing.T) {
		flagJQ = ".items[0]"
		opts := GetOutputOptions()
		if opts.JQ != ".items[0]" {
			t.Errorf("JQ = %q, want %q", opts.JQ, ".items[0]")
		}
		flagJQ = ""
	})

	t.Run("json takes precedence over plaintext", func(t *testing.T) {
		flagJSON = true
		flagPlaintext = true
		opts := GetOutputOptions()
		if opts.Mode != output.ModeJSON {
			t.Errorf("Mode = %d, want ModeJSON when both json and plaintext set", opts.Mode)
		}
		flagJSON = false
		flagPlaintext = false
	})
}
