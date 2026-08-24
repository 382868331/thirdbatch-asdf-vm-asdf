package config

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAsdf009SourceContract(t *testing.T) {
    source, err := os.ReadFile("config.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if versionFilename != \"\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if versionFilename == \"\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
