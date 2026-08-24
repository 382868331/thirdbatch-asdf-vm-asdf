package info

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAsdf014SourceContract(t *testing.T) {
    source, err := os.ReadFile("info.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(warnings) > 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(warnings) >= 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
