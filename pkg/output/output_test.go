package output

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

// captureStdout runs fn and returns whatever it wrote to os.Stdout.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w

	fn()

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

// captureStderr runs fn and returns whatever it wrote to os.Stderr.
func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w

	fn()

	w.Close()
	os.Stderr = old

	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

func TestRenderTable_JSON(t *testing.T) {
	td := TableData{
		Headers: []string{"ID", "NAME"},
		Rows:    [][]string{{"1", "Alice"}, {"2", "Bob"}},
	}
	data := map[string]string{"id": "1", "name": "Alice"}
	opts := Options{Mode: ModeJSON}

	out := captureStdout(t, func() {
		if err := RenderTable(td, data, opts); err != nil {
			t.Fatal(err)
		}
	})

	// Output should be valid JSON
	var parsed map[string]string
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, out)
	}
	if parsed["id"] != "1" || parsed["name"] != "Alice" {
		t.Errorf("unexpected JSON content: %v", parsed)
	}
}

func TestRenderTable_JSON_Array(t *testing.T) {
	td := TableData{Headers: []string{"ID"}}
	data := []map[string]string{{"id": "1"}, {"id": "2"}}
	opts := Options{Mode: ModeJSON}

	out := captureStdout(t, func() {
		if err := RenderTable(td, data, opts); err != nil {
			t.Fatal(err)
		}
	})

	var parsed []map[string]string
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("output is not valid JSON array: %v\noutput: %s", err, out)
	}
	if len(parsed) != 2 {
		t.Errorf("expected 2 items, got %d", len(parsed))
	}
}

func TestRenderTable_Plaintext(t *testing.T) {
	td := TableData{
		Headers: []string{"ID", "NAME"},
		Rows:    [][]string{{"1", "Alice"}, {"2", "Bob"}},
	}
	opts := Options{Mode: ModePlaintext}

	out := captureStdout(t, func() {
		if err := RenderTable(td, nil, opts); err != nil {
			t.Fatal(err)
		}
	})

	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 { // header + 2 rows
		t.Fatalf("expected 3 lines, got %d: %q", len(lines), out)
	}

	// Header should be tab-separated
	if !strings.Contains(lines[0], "ID\tNAME") {
		t.Errorf("header not tab-separated: %q", lines[0])
	}
	// Rows should be tab-separated
	if !strings.Contains(lines[1], "1\tAlice") {
		t.Errorf("row 1 not tab-separated: %q", lines[1])
	}
	if !strings.Contains(lines[2], "2\tBob") {
		t.Errorf("row 2 not tab-separated: %q", lines[2])
	}
}

func TestRenderTable_Plaintext_NoHeaders(t *testing.T) {
	td := TableData{
		Rows: [][]string{{"x", "y"}},
	}
	opts := Options{Mode: ModePlaintext}

	out := captureStdout(t, func() {
		if err := RenderTable(td, nil, opts); err != nil {
			t.Fatal(err)
		}
	})

	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected 1 line, got %d: %q", len(lines), out)
	}
}

func TestRenderTable_Table(t *testing.T) {
	td := TableData{
		Headers: []string{"ID", "NAME"},
		Rows:    [][]string{{"1", "Alice"}, {"2", "Bob"}},
		Footer:  "2 items",
	}
	opts := Options{Mode: ModeTable, NoColor: true}

	out := captureStdout(t, func() {
		if err := RenderTable(td, nil, opts); err != nil {
			t.Fatal(err)
		}
	})

	// Should contain the header, rows, and footer
	if !strings.Contains(out, "ID") {
		t.Error("missing header 'ID'")
	}
	if !strings.Contains(out, "NAME") {
		t.Error("missing header 'NAME'")
	}
	if !strings.Contains(out, "Alice") {
		t.Error("missing 'Alice'")
	}
	if !strings.Contains(out, "Bob") {
		t.Error("missing 'Bob'")
	}
	if !strings.Contains(out, "2 items") {
		t.Error("missing footer '2 items'")
	}
}

func TestRenderTable_Table_NoFooter(t *testing.T) {
	td := TableData{
		Headers: []string{"X"},
		Rows:    [][]string{{"val"}},
	}
	opts := Options{Mode: ModeTable, NoColor: true}

	out := captureStdout(t, func() {
		if err := RenderTable(td, nil, opts); err != nil {
			t.Fatal(err)
		}
	})

	if !strings.Contains(out, "val") {
		t.Error("missing row value")
	}
}

func TestRenderJSON(t *testing.T) {
	data := map[string]interface{}{
		"foo": "bar",
		"num": float64(42),
	}
	opts := Options{Mode: ModeJSON}

	out := captureStdout(t, func() {
		if err := RenderJSON(data, opts); err != nil {
			t.Fatal(err)
		}
	})

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("not valid JSON: %v", err)
	}
	if parsed["foo"] != "bar" {
		t.Errorf("expected foo=bar, got %v", parsed["foo"])
	}
}

func TestRenderJSON_WithFields(t *testing.T) {
	data := map[string]interface{}{
		"foo": "bar",
		"baz": "qux",
	}
	opts := Options{Mode: ModeJSON, Fields: "foo"}

	out := captureStdout(t, func() {
		if err := RenderJSON(data, opts); err != nil {
			t.Fatal(err)
		}
	})

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatal(err)
	}
	if _, ok := parsed["baz"]; ok {
		t.Error("field 'baz' should have been filtered out")
	}
	if parsed["foo"] != "bar" {
		t.Errorf("expected foo=bar, got %v", parsed["foo"])
	}
}

func TestShouldColor_NoColorFlag(t *testing.T) {
	result := shouldColor(Options{NoColor: true})
	if result {
		t.Error("shouldColor should return false when NoColor is true")
	}
}

func TestShouldColor_EnvVar(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	result := shouldColor(Options{})
	if result {
		t.Error("shouldColor should return false when NO_COLOR env is set")
	}
}

func TestShouldColor_NonTTY(t *testing.T) {
	// In test environment, stdout is typically a pipe, not a TTY
	result := shouldColor(Options{})
	if result {
		t.Error("shouldColor should return false when stdout is not a TTY (pipe in tests)")
	}
}

func TestError_JSON(t *testing.T) {
	opts := Options{Mode: ModeJSON}
	out := captureStderr(t, func() {
		Error("something went wrong", opts)
	})

	var parsed map[string]string
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("not valid JSON: %v\noutput: %q", err, out)
	}
	if parsed["error"] != "something went wrong" {
		t.Errorf("expected error message, got %v", parsed["error"])
	}
}

func TestError_Table(t *testing.T) {
	opts := Options{Mode: ModeTable}
	out := captureStderr(t, func() {
		Error("test error message", opts)
	})

	if !strings.Contains(out, "Error:") {
		t.Errorf("missing 'Error:' prefix: %q", out)
	}
	if !strings.Contains(out, "test error message") {
		t.Errorf("missing error message: %q", out)
	}
}

func TestSuccess_JSON(t *testing.T) {
	opts := Options{Mode: ModeJSON}
	out := captureStderr(t, func() {
		Success("done", opts)
	})

	var parsed map[string]string
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("not valid JSON: %v\noutput: %q", err, out)
	}
	if parsed["status"] != "success" {
		t.Errorf("expected status=success, got %v", parsed["status"])
	}
	if parsed["message"] != "done" {
		t.Errorf("expected message=done, got %v", parsed["message"])
	}
}

func TestSuccess_Table(t *testing.T) {
	opts := Options{Mode: ModeTable}
	out := captureStdout(t, func() {
		Success("operation complete", opts)
	})

	if !strings.Contains(out, "OK:") {
		t.Errorf("missing 'OK:' prefix: %q", out)
	}
	if !strings.Contains(out, "operation complete") {
		t.Errorf("missing success message: %q", out)
	}
}

func TestRenderJSON_WithJQ(t *testing.T) {
	data := map[string]interface{}{
		"items": []interface{}{
			map[string]interface{}{"id": "1", "title": "First"},
			map[string]interface{}{"id": "2", "title": "Second"},
		},
	}
	opts := Options{Mode: ModeJSON, JQ: ".items[0].title"}

	out := captureStdout(t, func() {
		if err := RenderJSON(data, opts); err != nil {
			t.Fatal(err)
		}
	})

	out = strings.TrimSpace(out)
	if out != `"First"` {
		t.Errorf("expected %q, got %q", `"First"`, out)
	}
}

func TestRenderTable_JSON_WithJQ(t *testing.T) {
	td := TableData{
		Headers: []string{"ID", "TITLE"},
		Rows:    [][]string{{"1", "Hello"}},
	}
	data := map[string]interface{}{"id": "1", "title": "Hello"}
	opts := Options{Mode: ModeJSON, JQ: ".title"}

	out := captureStdout(t, func() {
		if err := RenderTable(td, data, opts); err != nil {
			t.Fatal(err)
		}
	})

	out = strings.TrimSpace(out)
	if out != `"Hello"` {
		t.Errorf("expected %q, got %q", `"Hello"`, out)
	}
}

func TestRenderJSON_WithFields_AndJQ(t *testing.T) {
	data := map[string]interface{}{
		"id":    "1",
		"title": "Test",
		"extra": "removed",
	}
	opts := Options{Mode: ModeJSON, Fields: "id,title", JQ: ".title"}

	out := captureStdout(t, func() {
		if err := RenderJSON(data, opts); err != nil {
			t.Fatal(err)
		}
	})

	out = strings.TrimSpace(out)
	if out != `"Test"` {
		t.Errorf("expected %q, got %q", `"Test"`, out)
	}
}
