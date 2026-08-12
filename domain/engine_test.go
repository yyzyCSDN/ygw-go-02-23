package domain

import (
	"encoding/json"
	"testing"
)

func TestParagraphBookLifecycle(t *testing.T) {
	engine := NewParagraphBook()
	if err := engine.OpenDocument(); err != nil {
		t.Fatal(err)
	}
	if err := engine.RegisterParagraph(ParagraphBookRecord{ID: "primary", Quantity: 4, Labels: map[string]string{"zone": "a"}}); err != nil {
		t.Fatal(err)
	}
	if err := engine.NormalizeParagraph("primary", 3); err != nil {
		t.Fatal(err)
	}
	if err := engine.RestoreParagraph("primary", 2); err != nil {
		t.Fatal(err)
	}
	if got := engine.CountNormalized(); got != 5 {
		t.Fatalf("count = %d; want 5", got)
	}
	if err := engine.CloseDocument(); err != nil {
		t.Fatal(err)
	}
}

func TestParagraphBookPrioritiesAndExport(t *testing.T) {
	engine := NewParagraphBook()
	_ = engine.RegisterParagraph(ParagraphBookRecord{ID: "low", Quantity: 1})
	_ = engine.RegisterParagraph(ParagraphBookRecord{ID: "high", Quantity: 2})
	if err := engine.PrioritizeParagraph("high", 9); err != nil {
		t.Fatal(err)
	}
	values := engine.List()
	if len(values) != 2 || values[0].ID != "high" {
		t.Fatalf("unexpected order: %#v", values)
	}
	values[0].Labels = map[string]string{"changed": "yes"}
	data, err := engine.ExportDocument()
	if err != nil || !json.Valid(data) {
		t.Fatalf("invalid export: %s, %v", data, err)
	}
}

func TestParagraphBookRejectsInvalidOperations(t *testing.T) {
	engine := NewParagraphBook()
	if err := engine.RegisterParagraph(ParagraphBookRecord{}); err == nil {
		t.Fatal("expected blank id error")
	}
	if err := engine.RegisterParagraph(ParagraphBookRecord{ID: "one", Quantity: 1}); err != nil {
		t.Fatal(err)
	}
	if err := engine.RegisterParagraph(ParagraphBookRecord{ID: "one"}); err == nil {
		t.Fatal("expected duplicate error")
	}
	if err := engine.RestoreParagraph("one", 2); err == nil {
		t.Fatal("expected insufficient quantity error")
	}
	if err := engine.PrioritizeParagraph("missing", 1); err == nil {
		t.Fatal("expected missing record error")
	}
}
