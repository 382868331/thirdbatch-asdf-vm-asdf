package toolversions

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAsdf018SourceContract(t *testing.T) {
    source, err := os.ReadFile("toolversions.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(segments) >= 1 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(segments) > 1 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
