package output

import (
	"encoding/json"
	"testing"
)

func TestFilterFields_Empty(t *testing.T) {
	data := map[string]interface{}{"a": 1, "b": 2}
	result := FilterFields(data, "")

	// Should return data unchanged
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map, got %T", result)
	}
	if len(m) != 2 {
		t.Errorf("expected 2 fields, got %d", len(m))
	}
}

func TestFilterFields_Array(t *testing.T) {
	data := []map[string]interface{}{
		{"id": "1", "title": "Hello", "url": "http://example.com"},
		{"id": "2", "title": "World", "url": "http://other.com"},
	}

	result := FilterFields(data, "id,title")

	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}

	var parsed []map[string]interface{}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}

	if len(parsed) != 2 {
		t.Fatalf("expected 2 items, got %d", len(parsed))
	}

	for i, item := range parsed {
		if _, ok := item["id"]; !ok {
			t.Errorf("item %d: missing 'id'", i)
		}
		if _, ok := item["title"]; !ok {
			t.Errorf("item %d: missing 'title'", i)
		}
		if _, ok := item["url"]; ok {
			t.Errorf("item %d: 'url' should be filtered out", i)
		}
	}
}

func TestFilterFields_ObjectWithItems(t *testing.T) {
	data := map[string]interface{}{
		"items": []interface{}{
			map[string]interface{}{"id": "1", "title": "A", "content": "long text"},
			map[string]interface{}{"id": "2", "title": "B", "content": "more text"},
		},
	}

	result := FilterFields(data, "id,title")

	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}

	var parsed []map[string]interface{}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("expected array result for items: %v\nraw: %s", err, raw)
	}

	if len(parsed) != 2 {
		t.Fatalf("expected 2 items, got %d", len(parsed))
	}
	for i, item := range parsed {
		if _, ok := item["content"]; ok {
			t.Errorf("item %d: 'content' should be filtered out", i)
		}
		if _, ok := item["id"]; !ok {
			t.Errorf("item %d: missing 'id'", i)
		}
	}
}

func TestFilterFields_SingleObject(t *testing.T) {
	data := map[string]interface{}{
		"id":    "1",
		"title": "Test",
		"extra": "should be removed",
	}

	result := FilterFields(data, "id, title")

	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}

	if _, ok := parsed["extra"]; ok {
		t.Error("'extra' should be filtered out")
	}
	if parsed["id"] != "1" {
		t.Errorf("expected id=1, got %v", parsed["id"])
	}
	if parsed["title"] != "Test" {
		t.Errorf("expected title=Test, got %v", parsed["title"])
	}
}

func TestFilterMap(t *testing.T) {
	m := map[string]interface{}{
		"a": 1,
		"b": 2,
		"c": 3,
	}
	fields := map[string]bool{"a": true, "c": true}

	result := filterMap(m, fields)

	if len(result) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(result))
	}
	if result["a"] != 1 {
		t.Errorf("expected a=1, got %v", result["a"])
	}
	if result["c"] != 3 {
		t.Errorf("expected c=3, got %v", result["c"])
	}
	if _, ok := result["b"]; ok {
		t.Error("'b' should be filtered out")
	}
}

func TestFilterFields_NonMarshallable(t *testing.T) {
	// A channel can't be marshaled to JSON
	ch := make(chan int)
	result := FilterFields(ch, "something")
	// Should return data unchanged on marshal failure
	if result != ch {
		t.Error("expected unchanged data on marshal failure")
	}
}
