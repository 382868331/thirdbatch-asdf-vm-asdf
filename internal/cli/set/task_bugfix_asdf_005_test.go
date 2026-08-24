package set

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAsdf005SourceContract(t *testing.T) {
    source, err := os.ReadFile("set.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
}
