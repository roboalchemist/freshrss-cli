package output

import (
	"strings"
	"testing"
)

func TestRunJQ_ValidExpression(t *testing.T) {
	data := map[string]interface{}{"foo": "bar", "num": 42}

	out := captureStdout(t, func() {
		if err := RunJQ(data, ".foo"); err != nil {
			t.Fatal(err)
		}
	})

	out = strings.TrimSpace(out)
	if out != `"bar"` {
		t.Errorf("expected %q, got %q", `"bar"`, out)
	}
}

func TestRunJQ_NumericField(t *testing.T) {
	data := map[string]interface{}{"count": 42}

	out := captureStdout(t, func() {
		if err := RunJQ(data, ".count"); err != nil {
			t.Fatal(err)
		}
	})

	out = strings.TrimSpace(out)
	if out != "42" {
		t.Errorf("expected 42, got %q", out)
	}
}

func TestRunJQ_ArrayIndex(t *testing.T) {
	data := []interface{}{"first", "second", "third"}

	out := captureStdout(t, func() {
		if err := RunJQ(data, ".[0]"); err != nil {
			t.Fatal(err)
		}
	})

	out = strings.TrimSpace(out)
	if out != `"first"` {
		t.Errorf("expected %q, got %q", `"first"`, out)
	}
}

func TestRunJQ_InvalidExpression(t *testing.T) {
	data := map[string]interface{}{"foo": "bar"}

	err := RunJQ(data, ".[invalid!!!")
	if err == nil {
		t.Fatal("expected error for invalid jq expression")
	}
	if !strings.Contains(err.Error(), "invalid jq expression") {
		t.Errorf("expected 'invalid jq expression' in error, got: %v", err)
	}
}

func TestRunJQ_MultipleResults(t *testing.T) {
	data := []interface{}{"a", "b", "c"}

	out := captureStdout(t, func() {
		if err := RunJQ(data, ".[]"); err != nil {
			t.Fatal(err)
		}
	})

	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 results, got %d: %q", len(lines), out)
	}
	if strings.TrimSpace(lines[0]) != `"a"` {
		t.Errorf("first result = %q, want %q", lines[0], `"a"`)
	}
	if strings.TrimSpace(lines[1]) != `"b"` {
		t.Errorf("second result = %q, want %q", lines[1], `"b"`)
	}
	if strings.TrimSpace(lines[2]) != `"c"` {
		t.Errorf("third result = %q, want %q", lines[2], `"c"`)
	}
}

func TestRunJQ_NestedAccess(t *testing.T) {
	data := map[string]interface{}{
		"outer": map[string]interface{}{
			"inner": "value",
		},
	}

	out := captureStdout(t, func() {
		if err := RunJQ(data, ".outer.inner"); err != nil {
			t.Fatal(err)
		}
	})

	out = strings.TrimSpace(out)
	if out != `"value"` {
		t.Errorf("expected %q, got %q", `"value"`, out)
	}
}

func TestRunJQ_NullResult(t *testing.T) {
	data := map[string]interface{}{"foo": "bar"}

	out := captureStdout(t, func() {
		if err := RunJQ(data, ".nonexistent"); err != nil {
			t.Fatal(err)
		}
	})

	out = strings.TrimSpace(out)
	if out != "null" {
		t.Errorf("expected null, got %q", out)
	}
}

func TestRunJQ_RuntimeError(t *testing.T) {
	data := map[string]interface{}{"foo": "bar"}

	err := RunJQ(data, `error("test runtime error")`)
	if err == nil {
		t.Fatal("expected runtime error from jq")
	}
	if !strings.Contains(err.Error(), "jq error") {
		t.Errorf("error = %q, want 'jq error'", err.Error())
	}
}
