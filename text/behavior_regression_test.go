package text

import (
	"testing"
)

func TestRegressionBehavior(t *testing.T) {
	if got := Normalize("hello	  world"); got != "hello world" {
		t.Fatalf("Normalize=%q", got)
	}
}
