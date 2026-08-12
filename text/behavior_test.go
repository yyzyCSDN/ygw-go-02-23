package text

import (
	"testing"
)

func TestNormalizePlain(t *testing.T) {
	if Normalize("hello world") != "hello world" {
		t.Fatal("plain text changed")
	}
}
