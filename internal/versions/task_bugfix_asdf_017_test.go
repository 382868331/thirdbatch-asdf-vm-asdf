package versions

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAsdf017SourceContract(t *testing.T) {
    source, err := os.ReadFile("versions.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if keep || keepDownload {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if keep && keepDownload {") {
        t.Fatalf("mutated source contract is still present")
    }
}
