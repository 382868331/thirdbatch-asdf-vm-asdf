package toolversions

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisAsdf020SourceContract(t *testing.T) {
    source, err := os.ReadFile("toolversions.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "func(v ToolVersions) bool { return v.Name == version.Name },") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "func(v ToolVersions) bool { return v.Name != version.Name },") {
        t.Fatalf("mutated source contract is still present")
    }
}
