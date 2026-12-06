package difflib

import (
	"reflect"
	"testing"
)

// Reference values from CPython 3.12; the full comparison is cmd/decision-io-compare.
func TestSplitLines(t *testing.T) {
	got := SplitLines("a\r\nb\rc\u0085d e", true)
	want := []string{"a\r\n", "b\r", "c\u0085", "d ", "e"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%q", got)
	}
}

func TestUnifiedDiff(t *testing.T) {
	got := UnifiedDiff([]string{"a\n", "b\n"}, []string{"a\n", "c\n"}, "f", "f")
	if got != "--- f\n+++ f\n@@ -1,2 +1,2 @@\n a\n-b\n+c\n" {
		t.Fatalf("%q", got)
	}
	if UnifiedDiff([]string{"a\n"}, []string{"a\n"}, "f", "f") != "" {
		t.Fatal("identical inputs have no diff")
	}
}
