package main

import (
	"fmt"
	"path"
	"strings"
)

func issueLine(issue sonarIssue) int {
	if issue.TextRange.StartLine > 0 {
		return issue.TextRange.StartLine
	}
	return issue.Line
}

func filePath(component, project string) string {
	prefix := project + ":"
	if strings.HasPrefix(component, prefix) {
		return strings.TrimPrefix(component, prefix)
	}
	return component
}

func sonarURL(project, key string) string {
	return "https://sonarcloud.io/project/issues?id=" + project + "&open=" + key
}

func githubIssue(issue sonarIssue, project string) (string, string) {
	file := filePath(issue.Component, project)
	line := issueLine(issue)
	titleText := strings.TrimSpace(issue.Message)
	if titleText == "" {
		titleText = issue.Rule
	}
	titleText = strings.Join(strings.Fields(titleText), " ")
	if len(titleText) > 100 {
		titleText = titleText[:97] + "..."
	}
	title := "[SonarQube] " + titleText

	location := "`" + file + "`"
	if line > 0 {
		location += fmt.Sprintf(":%d", line)
	}
	body := fmt.Sprintf(`## SonarQube finding

%s

| Field | Value |
|---|---|
| Severity | %s |
| Type | %s |
| Rule | ` + "`%s`" + ` |
| Location | %s |
| Status | %s |
| Effort | %s |

### Source

[Open finding in SonarQube Cloud](%s)

<!-- sonar-issue-key: %s -->
`, issue.Message, valueOr(issue.Severity, "Unknown"), valueOr(issue.Type, "Unknown"),
		issue.Rule, location, valueOr(issue.Status, "Unknown"), valueOr(issue.Effort, "Not estimated"),
		sonarURL(project, issue.Key), issue.Key)
	return title, body
}

func formatIssue(issue sonarIssue, project string) string {
	file := filePath(issue.Component, project)
	if file != "" {
		file = path.Clean(file)
	}
	line := issueLine(issue)
	return fmt.Sprintf(`Key:      %s
Severity: %s
Type:     %s
Rule:     %s
Status:   %s
File:     %s
Line:     %d
Message:  %s
Effort:   %s
URL:      %s
`, issue.Key, valueOr(issue.Severity, "Unknown"), valueOr(issue.Type, "Unknown"),
		issue.Rule, valueOr(issue.Status, "Unknown"), file, line, issue.Message,
		valueOr(issue.Effort, "Not estimated"), sonarURL(project, issue.Key))
}

func printIssues(issues []sonarIssue) {
	if len(issues) == 0 {
		fmt.Println("No unresolved findings.")
		return
	}
	fmt.Printf("%-10s %-9s %-14s %-45s %s\n", "SEVERITY", "TYPE", "RULE", "FILE", "MESSAGE")
	for _, issue := range issues {
		file := filePath(issue.Component, issue.Project)
		if len(file) > 45 {
			file = "..." + file[len(file)-42:]
		}
		message := strings.Join(strings.Fields(issue.Message), " ")
		if len(message) > 70 {
			message = message[:67] + "..."
		}
		fmt.Printf("%-10s %-9s %-14s %-45s %s\n", issue.Severity, issue.Type, issue.Rule, file, message)
	}
}

func valueOr(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
