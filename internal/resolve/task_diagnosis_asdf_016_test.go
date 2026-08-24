package resolve

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisAsdf016SourceContract(t *testing.T) {
    source, err := os.ReadFile("resolve.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if versionString == \"\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if versionString != \"\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
