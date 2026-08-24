package shims

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAsdf010SourceContract(t *testing.T) {
    source, err := os.ReadFile("shims.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if plugin.Exists() == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if plugin.Exists() != nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
