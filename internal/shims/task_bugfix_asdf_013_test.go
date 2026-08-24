package shims

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAsdf013SourceContract(t *testing.T) {
    source, err := os.ReadFile("shims.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err == nil {") {
        t.Fatalf("expected source contract is missing")
    }
}
