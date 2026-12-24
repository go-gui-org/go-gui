package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type sonarClient struct {
	baseURL string
	token   string
	http    *http.Client
}

type sonarSearchResponse struct {
	Issues  []sonarIssue `json:"issues"`
	Paging  struct {
		PageIndex int `json:"pageIndex"`
		PageSize  int `json:"pageSize"`
		Total     int `json:"total"`
	} `json:"paging"`
}

type sonarIssue struct {
	Key          string `json:"key"`
	Rule         string `json:"rule"`
	Severity     string `json:"severity"`
	Component    string `json:"component"`
	Project      string `json:"project"`
	Line         int    `json:"line"`
	Message      string `json:"message"`
	Effort       string `json:"effort"`
	Type         string `json:"type"`
	Status       string `json:"status"`
	CreationDate string `json:"creationDate"`
	UpdateDate   string `json:"updateDate"`
	TextRange    struct {
		StartLine int `json:"startLine"`
		EndLine   int `json:"endLine"`
	} `json:"textRange"`
}

func newSonarClient(cfg config) *sonarClient {
	return &sonarClient{
		baseURL: cfg.SonarBaseURL,
		token:   cfg.SonarToken,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *sonarClient) ListIssues(project string) ([]sonarIssue, error) {
	const pageSize = 500
	var all []sonarIssue
	for page := 1; ; page++ {
		u, err := url.Parse(c.baseURL + "/api/issues/search")
		if err != nil {
			return nil, err
		}
		q := u.Query()
		q.Set("componentKeys", project)
		q.Set("resolved", "false")
		q.Set("ps", strconv.Itoa(pageSize))
		q.Set("p", strconv.Itoa(page))
		u.RawQuery = q.Encode()

		req, err := http.NewRequest(http.MethodGet, u.String(), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("Accept", "application/json")

		resp, err := c.http.Do(req)
		if err != nil {
			return nil, fmt.Errorf("query SonarQube: %w", err)
		}
		if resp.StatusCode != http.StatusOK {
			err := responseError("SonarQube", resp)
			resp.Body.Close()
			return nil, err
		}
		var result sonarSearchResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("decode SonarQube response: %w", err)
		}
		all = append(all, result.Issues...)
		if len(result.Issues) == 0 || len(all) >= result.Paging.Total {
			break
		}
	}
	return all, nil
}

func findIssue(client *sonarClient, project, key string) (sonarIssue, error) {
	issues, err := client.ListIssues(project)
	if err != nil {
		return sonarIssue{}, err
	}
	for _, issue := range issues {
		if issue.Key == key {
			return issue, nil
		}
	}
	return sonarIssue{}, fmt.Errorf("finding %q was not found among unresolved findings for project %q", key, project)
}

func filterIssues(issues []sonarIssue, severity string) []sonarIssue {
	if severity == "" {
		return issues
	}
	severity = strings.ToUpper(severity)
	filtered := make([]sonarIssue, 0, len(issues))
	for _, issue := range issues {
		if strings.EqualFold(issue.Severity, severity) {
			filtered = append(filtered, issue)
		}
	}
	return filtered
}
