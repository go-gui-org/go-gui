package main

import (
	"strings"
	"testing"
)

func TestIssueLinePrefersTextRange(t *testing.T) {
	issue := sonarIssue{Line: 12}
	issue.TextRange.StartLine = 18
	if got := issueLine(issue); got != 18 {
		t.Fatalf("issueLine() = %d, want 18", got)
	}
}

func TestFilePathRemovesProjectPrefix(t *testing.T) {
	if got := filePath("project-key:internal/example.go", "project-key"); got != "internal/example.go" {
		t.Fatalf("filePath() = %q", got)
	}
}

func TestFilterIssues(t *testing.T) {
	issues := []sonarIssue{{Severity: "MAJOR"}, {Severity: "CRITICAL"}, {Severity: "MAJOR"}}
	got := filterIssues(issues, "major")
	if len(got) != 2 {
		t.Fatalf("got %d findings, want 2", len(got))
	}
}

func TestGitHubIssueIncludesMarkerAndSource(t *testing.T) {
	issue := sonarIssue{Key: "abc123", Rule: "go:S100", Severity: "MAJOR", Type: "CODE_SMELL", Message: "Use a clearer name", Component: "project-key:internal/example.go", Status: "OPEN"}
	title, body := githubIssue(issue, "project-key")
	if !strings.Contains(title, "[SonarQube]") {
		t.Fatalf("title missing prefix: %q", title)
	}
	for _, want := range []string{"sonar-issue-key: abc123", "https://sonarcloud.io/project/issues", "internal/example.go"} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}
}
