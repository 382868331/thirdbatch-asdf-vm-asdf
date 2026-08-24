package plugins

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisAsdf012SourceContract(t *testing.T) {
    source, err := os.ReadFile("plugins.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if _, ok := err.(NoCallbackError); err != nil && !ok {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if _, ok := err.(NoCallbackError); err != nil || !ok {") {
        t.Fatalf("mutated source contract is still present")
    }
}
