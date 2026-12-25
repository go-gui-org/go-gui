package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type githubClient struct {
	token string
	http  *http.Client
}

type githubIssueResponse struct {
	Number  int    `json:"number"`
	HTMLURL string `json:"html_url"`
	Title   string `json:"title"`
}

type githubSearchResponse struct {
	Items []struct {
		Number int    `json:"number"`
		HTMLURL string `json:"html_url"`
		Title string `json:"title"`
	} `json:"items"`
}

func newGitHubClient(cfg config) *githubClient {
	return &githubClient{token: cfg.GitHubToken, http: &http.Client{Timeout: 30 * time.Second}}
}

func (c *githubClient) CreateIssue(repo, title, body, sonarKey string) (githubIssueResponse, error) {
	if c.token == "" {
		return githubIssueResponse{}, fmt.Errorf("GITHUB_TOKEN is required to create an issue")
	}
	if existing, found, err := c.findDuplicate(repo, sonarKey); err != nil {
		return githubIssueResponse{}, err
	} else if found {
		return githubIssueResponse{}, fmt.Errorf("finding %q is already tracked by %s", sonarKey, existing)
	}

	payload, err := json.Marshal(map[string]string{"title": title, "body": body})
	if err != nil {
		return githubIssueResponse{}, err
	}
	req, err := http.NewRequest(http.MethodPost, "https://api.github.com/repos/"+repo+"/issues", strings.NewReader(string(payload)))
	if err != nil {
		return githubIssueResponse{}, err
	}
	c.authorize(req)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return githubIssueResponse{}, fmt.Errorf("create GitHub issue: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		return githubIssueResponse{}, responseError("GitHub", resp)
	}
	var created githubIssueResponse
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		return githubIssueResponse{}, fmt.Errorf("decode GitHub response: %w", err)
	}
	return created, nil
}

func (c *githubClient) findDuplicate(repo, sonarKey string) (string, bool, error) {
	query := "repo:" + repo + " in:body \"sonar-issue-key: " + sonarKey + "\""
	u := "https://api.github.com/search/issues?q=" + url.QueryEscape(query) + "&per_page=10"
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return "", false, err
	}
	c.authorize(req)
	resp, err := c.http.Do(req)
	if err != nil {
		return "", false, fmt.Errorf("check for duplicate GitHub issue: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", false, responseError("GitHub", resp)
	}
	var result githubSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", false, fmt.Errorf("decode GitHub search response: %w", err)
	}
	if len(result.Items) == 0 {
		return "", false, nil
	}
	return result.Items[0].HTMLURL, true, nil
}

func (c *githubClient) authorize(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
}

func responseError(service string, resp *http.Response) error {
	return fmt.Errorf("%s API returned %s", service, resp.Status)
}
