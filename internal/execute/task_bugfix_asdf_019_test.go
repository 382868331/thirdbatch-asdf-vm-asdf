package execute

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixAsdf019SourceContract(t *testing.T) {
    source, err := os.ReadFile("execute.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "envMap[varValue[0]] = varValue[1]") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "envMap[varValue[0]] = varValue[0]") {
        t.Fatalf("mutated source contract is still present")
    }
}
